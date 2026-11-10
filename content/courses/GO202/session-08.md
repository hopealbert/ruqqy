## Chapter 8 — Password storage: bcrypt, argon2id, and the threat model

**Objectives.** Explain why fast hashes fail for passwords; implement and tune bcrypt and argon2id storage. **Time budget:** 2 hours — theory ≈45 minutes, worked example and lab ≈75 minutes.

### Theory

#### The threat model is a stolen database

Password storage is not designed for the online attacker — rate limiting and backoff (Chapters 21–22) handle them. It is designed for the day the database is stolen, which history says is a "when", and the attacker takes the hashes home to crack **offline**, at whatever speed their hardware allows, with no lockout, no logging, and no hurry. Every design decision in this chapter is priced against that attacker.

Against offline cracking, a general-purpose hash is a gift. SHA-256 is engineered to be **fast** and parallelisable: a single modern GPU computes billions of candidates per second, so a database of SHA-256 password hashes is, for human-chosen passwords, close to a database of passwords. Salting alone does not fix speed; it defeats **precomputation** (rainbow tables) and forces per-user work, but each user's fast hash still falls quickly. The defence must make each guess **expensive**: adaptive, deliberately slow, and for modern algorithms, memory-hard.

#### Salt, pepper, and the vocabulary

A **salt** is a unique random value stored with each password and fed into the hash. It is not secret — it sits next to the hash — and its job is uniqueness: the same password in two accounts produces unrelated hashes, and one cracking run cannot serve two users. A **pepper** is a system-wide secret kept **outside** the database (in a KMS or environment secret): it adds a layer if the database alone leaks, at the price of key-management complexity. Salt is mandatory; pepper is an option to argue about, not a default.

#### bcrypt and argon2id

**bcrypt** (1999) salts automatically and takes a cost factor: the work is $2^"cost"$ iterations, so cost rises exponentially and can be raised as hardware improves. Two practical facts: the output string is self-describing (algorithm, cost, salt, hash in one field), and bcrypt has a 72-byte input limit. Current `golang.org/x/crypto/bcrypt` **returns an error** for longer inputs — you will see exactly that in the worked example output — while older implementations silently truncated, meaning distinct passwords sharing a 72-byte prefix collided. Know which behaviour your library has.

**argon2id** (the Password Hashing Competition winner; the **id** variant) is the current default recommendation (OWASP, RFC 9106). It is memory-hard: each attempt needs a configurable amount of RAM (tens of MiB) as well as time, which is precisely what GPUs are short of. Its parameters — memory, iterations, parallelism — are stored alongside the hash in the encoded format, so parameters can be raised for new passwords while old hashes still verify: **parameter migration without a flag day**.

Calibration is an operations task, not a constant: choose parameters so one verification takes roughly 250–500 ms on **your production hardware**, and re-check when the hardware changes. The benchmark in the worked example runs on a shared, throttled machine and reports larger numbers — the method (measure, don't copy constants off the internet) is the lesson, and the lab makes you calibrate on your own machine and write down what you chose and why.

#### Login is a timing surface too

Verification cost cuts both ways: if "user not found" returns instantly and "wrong password" takes 400 ms of argon2 work, the response time enumerates your user base. The fix shown in the example: always perform exactly one verification — against a dummy hash when the account does not exist — and return the same generic error either way. Add constant-time comparison of the final hashes (`subtle.ConstantTimeCompare`) so the comparison itself leaks nothing.

Password **policy** closes the chapter: current guidance (NIST SP 800-63B) favours length over composition rules, permits long passphrases and pasted passwords (password managers!), and screens new passwords against known-breached lists — because the attacker's candidate list starts with passwords humans have already chosen elsewhere.

### Worked example 8.1 — the credentials module

```go
// Chapter 8, worked example 1: password storage with argon2id in a
// self-describing encoded format, bcrypt for comparison, and a
// timing-equalised login check.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

// Parameters are stored IN the encoded hash, so they can be raised
// later without invalidating existing passwords.
type params struct {
	time, memoryKiB uint32
	threads         uint8
	keyLen          uint32
}

var current = params{time: 3, memoryKiB: 64 * 1024, threads: 2, keyLen: 32}

func hashPassword(pw string, p params) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	h := argon2.IDKey([]byte(pw), salt, p.time, p.memoryKiB, p.threads, p.keyLen)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		p.memoryKiB, p.time, p.threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(h)), nil
}

func verifyPassword(encoded, pw string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var p params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memoryKiB, &p.time, &p.threads); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, p.time, p.memoryKiB, p.threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// dummyHash lets the login path do the same work for unknown users,
// so response timing does not reveal which accounts exist.
var dummyHash, _ = hashPassword("dummy-password-for-timing", current)

func checkLogin(stored map[string]string, email, pw string) bool {
	h, ok := stored[email]
	if !ok {
		h = dummyHash
	}
	valid := verifyPassword(h, pw)
	return ok && valid
}

var errShort = errors.New("passwords over 72 bytes need pre-hashing with bcrypt")

func main() {
	const pw = "correct horse battery staple"
	enc, err := hashPassword(pw, current)
	if err != nil {
		panic(err)
	}
	fmt.Println("argon2id encoded hash:")
	fmt.Println(enc)
	fmt.Println("verify correct password:", verifyPassword(enc, pw))
	fmt.Println("verify wrong password:  ", verifyPassword(enc, "wrong"))

	start := time.Now()
	_, _ = hashPassword(pw, current)
	fmt.Printf("argon2id hash time at m=64MiB,t=3,p=2: %v (target ~250-500ms on production hardware)\n",
		time.Since(start).Round(time.Millisecond))

	// bcrypt comparison, cost 12. Note the 72-byte input limit.
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	if err != nil {
		panic(err)
	}
	fmt.Println("bcrypt encoded hash:", string(b))
	fmt.Println("bcrypt verify:", bcrypt.CompareHashAndPassword(b, []byte(pw)) == nil)
	long := strings.Repeat("a", 100)
	if _, err := bcrypt.GenerateFromPassword([]byte(long), 12); err != nil {
		fmt.Println("bcrypt with 100-byte password:", err)
	} else {
		fmt.Println("bcrypt silently TRUNCATES input at 72 bytes — distinct 100-byte passwords sharing a 72-byte prefix collide; pre-hash or reject")
	}

	users := map[string]string{"ada@example.com": enc}
	fmt.Println("login known user, right password:", checkLogin(users, "ada@example.com", pw))
	fmt.Println("login known user, wrong password:", checkLogin(users, "ada@example.com", "nope"))
	fmt.Println("login unknown user (dummy verify):", checkLogin(users, "mallory@example.com", pw))
	_ = errShort
}
```

```text
argon2id encoded hash:
$argon2id$v=19$m=65536,t=3,p=2$247tVMCS19qVfFo9I3ZiwQ$Add76mKyrbr1rlc09VrJAwX635bfdENsLj0X7DoGVrQ
verify correct password: true
verify wrong password:   false
argon2id hash time at m=64MiB,t=3,p=2: 513ms (target ~250-500ms on production hardware)
bcrypt encoded hash: $2a$12$3N12kKpzC/CWWA.Lk0YnY.lyysCSxRSX4iU/0DE3zkl8Z7GAoOVVi
bcrypt verify: true
bcrypt with 100-byte password: bcrypt: password length exceeds 72 bytes
login known user, right password: true
login known user, wrong password: false
login unknown user (dummy verify): false
```

Read the bcrypt lines closely: the 100-byte password produces an **error** from the current library, not a silent truncation — the chapter text above explains why you must know which behaviour you have. And the measured times, from a calibration benchmark run on the (shared, contended) machine that produced this pack:

```text
BenchmarkArgon2id-4          3     1076983323 ns/op
BenchmarkBcrypt12-4          3     1865820356 ns/op
```

Both are far above the 250–500 ms target, because the benchmark machine is throttled and shared. That is the calibration lesson made concrete: numbers travel badly between machines; the **procedure** — benchmark on your hardware, tune to the target window, record the parameters in the hash — is the portable part.

### Guided lab — credentials for the capstone

1. Implement the credentials package in the capstone: `HashPassword`, `VerifyPassword` (argon2id, encoded format from the example), plus the dummy-hash login equalisation. The `go202_users` table (from GO201's schema work) stores the encoded string verbatim in `password_hash`.
2. Calibrate: run the benchmark on your machine, adjust memory/iterations to land one verification in 250–500 ms, and write the chosen parameters and the measured time into the package documentation.


> ***Guided lab.***
>
> A parameter set with no measurement next to it is a guess. The lab is not complete until the doc comment carries your numbers.


3. Wire registration: validate the password policy (minimum length 12, no composition rules, screen against a small local breached-password list supplied with the lab), hash, store. Registration never logs the password or the hash.
4. Wire login through the timing-equalised path; a test asserts (loosely, with generous bounds) that unknown-user and wrong-password logins take comparable time, and exactly the same error body.
5. Keep a bcrypt verifier alongside, so a future import of legacy hashes verifies against bcrypt and upgrades to argon2id on next successful login (verify-with-old, rehash-with-new). Implement the upgrade path even if the demo data does not need it yet — Week 4's milestone reviews it.

**Deliverable:** the password storage module for the capstone, with calibration notes and tests.

### Practice exercises

1. **(core)** Your organisation's policy says "SHA-256 with a per-user salt is fine — we salt, so we're safe". Write the one-paragraph correction, quantifying with the worked example's measured rates.
2. **(core)** A login endpoint must survive a database restore from six months ago, after a parameter raise. Explain, using the encoded format, why old passwords still verify — and what happens to those accounts' security until their next login.
3. **(core)** GPU cracking rigs have lots of compute and comparatively little memory per core. Explain why argon2id's memory parameter hurts this attacker specifically, in a way bcrypt's cost factor does not.
4. **(stretch)** Design the pepper: where it lives, how login uses it, how it rotates, and what breaks when it leaks **without** the database. State the condition under which you would recommend against bothering.

### Common errors and pitfalls

- *`sha256(password + salt)` in production code.* Fast + salted is still fast. The algorithm choice is the control; the salt is a supporting detail.
- *Comparing hashes with `==`.* Use the constant-time comparison inside the verifier (or the library's compare). Timing oracles are built from exactly this kind of almost-right code.
- **Error-oracle login messages.** "No such account" and "wrong password" are the same sentence to the client: invalid credentials. Distinguish them only in your audit log (Chapter 22), never in the response.
- **Forgetting the 72-byte bcrypt boundary.** If you accept 200-character passphrases (you should) and hash with bcrypt, decide explicitly: pre-hash (with care — naive pre-hashing has its own pitfalls) or use argon2id, which has no such trap.

### Session summary


> ***Key points.***
>
> 
> - Design for the stolen-database attacker: offline, unhurried, well-equipped.
> - Password storage needs salted, adaptive, memory-hard hashing: argon2id by default, bcrypt acceptably; fast general-purpose hashes are precisely wrong.
> - Parameters are stored in the encoded hash and calibrated by measurement on your hardware to ~250–500 ms — never copied from a tutorial.
> - Login verifies exactly once even for unknown users (dummy hash), compares in constant time, and reports one generic error.
> 


### Recommended videos

- **Password Hashing: Good Websites Do Not Store Your Password** — Harban AI Labs, ≈9 min — https://www.youtube.com/watch?v=OPtMl0XdJBc — Watch for the measured cracking rates from 3:11, why salt defeats prepared tables at 4:13, and the current NIST/OWASP position at 6:06.
