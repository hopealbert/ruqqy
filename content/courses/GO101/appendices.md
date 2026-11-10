## Appendix A — Exercise Solutions


Solutions are grouped by chapter; numbering matches the exercises in each chapter (core exercises first, the stretch exercise last). Every program below was compiled and run with Go 1.27.3 when this pack was produced; the output shown is the output it produced. Where an output is inherently variable (a memory address, a map's print order), the solution says so in its comments.

### Chapter 1 solutions

#### Solution 1.1

```go
// Solution 1.1
package main

import "fmt"

func main() {
	program := "taskman"
	learner := "Go developer in training"
	session := 1
	fmt.Println("program:", program)
	fmt.Println("learner:", learner)
	fmt.Println("session:", session)
}
```

Output:

```text
program: taskman
learner: Go developer in training
session: 1
```

#### Solution 1.2

```go
// Solution 1.2
package main

import "fmt"

func main() {
	fmt.Println("hello, backend")
	fmt.Println("toolchain ready")
	fmt.Println("hello, backend\ntoolchain ready") // one call, same output
}
```

Output:

```text
hello, backend
toolchain ready
hello, backend
toolchain ready
```

#### Solution 1.3

```go
// Solution 1.3
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Printf("platform: %s/%s, CPUs: %d\n", runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
}
```

Output:

```text
platform: linux/amd64, CPUs: 4
```

#### Solution 1.4

```go
// Solution 1.4 (stretch)
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("version:", runtime.Version())
	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0))
}
```

Output:

```text
version: go1.27.3
GOMAXPROCS: 4
```

### Chapter 2 solutions

#### Solution 2.1

```go
// Solution 2.1 — two files, one package: main.go
package main

import "fmt"

func main() {
	fmt.Println(Line())
}
```

Output:

```text
taskman — session 2
```

#### Solution 2.2

```go
// Solution 2.2 — the same program with names rewritten the Go way:
// MixedCaps, no underscores, acronyms in full capitals.
package main

import "fmt"

func main() {
	taskCount := 3
	maxHTTPConnections := 10
	userID := 7
	fmt.Println("tasks:", taskCount, "max HTTP conns:", maxHTTPConnections, "user ID:", userID)
}
```

Output:

```text
tasks: 3 max HTTP conns: 10 user ID: 7
```

#### Solution 2.3

```go
// Solution 2.3 — every exported identifier carries a doc comment
// that starts with its own name. Read this file with: go doc
package main

import "fmt"

// DefaultLimit is the page size used when a caller asks for none.
const DefaultLimit = 20

// DescribeLimit explains the limit in one line.
func DescribeLimit() string {
	return fmt.Sprintf("default limit: %d items", DefaultLimit)
}

func main() {
	fmt.Println(DescribeLimit())
}
```

Output:

```text
default limit: 20 items
```

#### Solution 2.4

```go
// Solution 2.4 (stretch) — an unexported function is visible to every
// file in the same package. Visibility is per package, not per file.
package main

import "fmt"

func main() {
	fmt.Println(secret()) // defined in helper.go, same package: legal
}
```

Output:

```text
unexported, but shared inside the package
```

### Chapter 3 solutions

#### Solution 3.1

`calc/calc.go` (same module):

```go
// Package calc is the first arithmetic package.
package calc

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}
```

`greet/greet.go` (same module):

```go
// Package greet builds greetings in two registers.
package greet

// Formal returns a formal greeting.
func Formal(name string) string {
	return "Good day, " + name + "."
}

// Casual returns an informal greeting.
func Casual(name string) string {
	return "Hey " + name + "!"
}
```

`mathx/mathx.go` (same module):

```go
// Package mathx is a second arithmetic package, distinct from calc.
package mathx

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}
```

`report/report.go` (same module):

```go
// Package report formats measurement summaries, using units.
package report

import (
	"fmt"

	"solch03/units"
)

// MarathonLine describes a marathon in both unit systems.
func MarathonLine() string {
	return fmt.Sprintf("marathon: 26.2 mi = %.2f km", units.MilesToKm(26.2))
}
```

`units/units.go` (same module):

```go
// Package units converts between common measurement units.
package units

// FeetToMeters converts feet to metres.
func FeetToMeters(feet float64) float64 {
	return feet * 0.3048
}

// MilesToKm converts miles to kilometres.
func MilesToKm(miles float64) float64 {
	return miles * 1.60934
}
```

```go
// Solution 3.1 — main uses the units package from the same module.
package main

import (
	"fmt"

	"solch03/units"
)

func main() {
	fmt.Printf("6 ft = %.3f m\n", units.FeetToMeters(6))
	fmt.Printf("26.2 mi = %.2f km\n", units.MilesToKm(26.2))
}
```

Output:

```text
6 ft = 1.829 m
26.2 mi = 42.16 km
```

#### Solution 3.2

`calc/calc.go` (same module):

```go
// Package calc is the first arithmetic package.
package calc

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}
```

`greet/greet.go` (same module):

```go
// Package greet builds greetings in two registers.
package greet

// Formal returns a formal greeting.
func Formal(name string) string {
	return "Good day, " + name + "."
}

// Casual returns an informal greeting.
func Casual(name string) string {
	return "Hey " + name + "!"
}
```

`mathx/mathx.go` (same module):

```go
// Package mathx is a second arithmetic package, distinct from calc.
package mathx

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}
```

`report/report.go` (same module):

```go
// Package report formats measurement summaries, using units.
package report

import (
	"fmt"

	"solch03/units"
)

// MarathonLine describes a marathon in both unit systems.
func MarathonLine() string {
	return fmt.Sprintf("marathon: 26.2 mi = %.2f km", units.MilesToKm(26.2))
}
```

`units/units.go` (same module):

```go
// Package units converts between common measurement units.
package units

// FeetToMeters converts feet to metres.
func FeetToMeters(feet float64) float64 {
	return feet * 0.3048
}

// MilesToKm converts miles to kilometres.
func MilesToKm(miles float64) float64 {
	return miles * 1.60934
}
```

```go
// Solution 3.2 — packages using packages: main -> report -> units.
package main

import (
	"fmt"

	"solch03/report"
)

func main() {
	fmt.Println(report.MarathonLine())
}
```

Output:

```text
marathon: 26.2 mi = 42.16 km
```

#### Solution 3.3

`calc/calc.go` (same module):

```go
// Package calc is the first arithmetic package.
package calc

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}
```

`greet/greet.go` (same module):

```go
// Package greet builds greetings in two registers.
package greet

// Formal returns a formal greeting.
func Formal(name string) string {
	return "Good day, " + name + "."
}

// Casual returns an informal greeting.
func Casual(name string) string {
	return "Hey " + name + "!"
}
```

`mathx/mathx.go` (same module):

```go
// Package mathx is a second arithmetic package, distinct from calc.
package mathx

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}
```

`report/report.go` (same module):

```go
// Package report formats measurement summaries, using units.
package report

import (
	"fmt"

	"solch03/units"
)

// MarathonLine describes a marathon in both unit systems.
func MarathonLine() string {
	return fmt.Sprintf("marathon: 26.2 mi = %.2f km", units.MilesToKm(26.2))
}
```

`units/units.go` (same module):

```go
// Package units converts between common measurement units.
package units

// FeetToMeters converts feet to metres.
func FeetToMeters(feet float64) float64 {
	return feet * 0.3048
}

// MilesToKm converts miles to kilometres.
func MilesToKm(miles float64) float64 {
	return miles * 1.60934
}
```

```go
// Solution 3.3 — one package, both greeting styles, chosen by main.
package main

import (
	"fmt"

	"solch03/greet"
)

func main() {
	fmt.Println(greet.Formal("Dr. Hopper"))
	fmt.Println(greet.Casual("Grace"))
}
```

Output:

```text
Good day, Dr. Hopper.
Hey Grace!
```

#### Solution 3.4

`calc/calc.go` (same module):

```go
// Package calc is the first arithmetic package.
package calc

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}
```

`greet/greet.go` (same module):

```go
// Package greet builds greetings in two registers.
package greet

// Formal returns a formal greeting.
func Formal(name string) string {
	return "Good day, " + name + "."
}

// Casual returns an informal greeting.
func Casual(name string) string {
	return "Hey " + name + "!"
}
```

`mathx/mathx.go` (same module):

```go
// Package mathx is a second arithmetic package, distinct from calc.
package mathx

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}
```

`report/report.go` (same module):

```go
// Package report formats measurement summaries, using units.
package report

import (
	"fmt"

	"solch03/units"
)

// MarathonLine describes a marathon in both unit systems.
func MarathonLine() string {
	return fmt.Sprintf("marathon: 26.2 mi = %.2f km", units.MilesToKm(26.2))
}
```

`units/units.go` (same module):

```go
// Package units converts between common measurement units.
package units

// FeetToMeters converts feet to metres.
func FeetToMeters(feet float64) float64 {
	return feet * 0.3048
}

// MilesToKm converts miles to kilometres.
func MilesToKm(miles float64) float64 {
	return miles * 1.60934
}
```

```go
// Solution 3.4 (stretch) — two packages may both export Add.
// Import aliases keep the call sites unambiguous.
package main

import (
	"fmt"

	c "solch03/calc"
	m "solch03/mathx"
)

func main() {
	fmt.Println("calc.Add(1, 2) =", c.Add(1, 2))
	fmt.Println("mathx.Add(1, 2) =", m.Add(1, 2))
}
```

Output:

```text
calc.Add(1, 2) = 3
mathx.Add(1, 2) = 3
```

### Chapter 4 solutions

#### Solution 4.1

```go
// Solution 4.1 — predict, then verify: zero values again.
package main

import "fmt"

func main() {
	var retries int
	var ratio float64
	var label string
	var enabled bool
	fmt.Printf("retries=%d ratio=%v label=%q enabled=%v\n", retries, ratio, label, enabled)
}
```

Output:

```text
retries=0 ratio=0 label="" enabled=false
```

#### Solution 4.2

```go
// Solution 4.2 — var for deliberate zero values and package-style
// declarations; := for computed locals. %T proves the types.
package main

import "fmt"

var serviceName string // deliberately the zero value for now

func main() {
	var attempts int
	port := 8080
	secure := true
	fmt.Printf("service=%q attempts=%d port=%d(%T) secure=%v\n", serviceName, attempts, port, port, secure)
}
```

Output:

```text
service="" attempts=0 port=8080(int) secure=true
```

#### Solution 4.3

```go
// Solution 4.3 — byte and rune are aliases with meaning:
// byte = uint8, rune = int32. %T shows the underlying names.
package main

import "fmt"

func main() {
	var b byte = 'A'
	var r rune = 'A'
	fmt.Printf("byte: %d %c %T\n", b, b, b)
	fmt.Printf("rune: %d %c %T\n", r, r, r)
}
```

Output:

```text
byte: 65 A uint8
rune: 65 A int32
```

#### Solution 4.4

```go
// Solution 4.4 (stretch) — never store money in float64.
// Note the two-step lesson: as CONSTANTS, 0.1+0.2 == 0.3 is true, because
// untyped constants keep arbitrary precision at compile time. As VARIABLES
// (runtime float64), the same sum is not exactly 0.3. Money belongs in
// integer cents, where arithmetic is exact.
package main

import "fmt"

func main() {
	a, b, c := 0.1, 0.2, 0.3
	fmt.Println("variables: 0.1 + 0.2 == 0.3 ?", a+b == c)
	fmt.Println("variables: 0.1 + 0.2 =", a+b)

	cents := 10 + 20 // the same sum in integer cents: exact
	fmt.Printf("in cents: %d == 30 ? %v\n", cents, cents == 30)
}
```

Output:

```text
variables: 0.1 + 0.2 == 0.3 ? false
variables: 0.1 + 0.2 = 0.30000000000000004
in cents: 30 == 30 ? true
```

### Chapter 5 solutions

#### Solution 5.1

```go
// Solution 5.1 — an iota weekday enum with a Describe function.
package main

import "fmt"

type Weekday int

const (
	Monday Weekday = iota
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

func Describe(d Weekday) string {
	switch d {
	case Monday, Tuesday, Wednesday, Thursday, Friday:
		return "weekday"
	case Saturday, Sunday:
		return "weekend"
	}
	return "unknown"
}

func main() {
	fmt.Println("Wednesday is a", Describe(Wednesday))
	fmt.Println("Sunday is a", Describe(Sunday))
	fmt.Println("values:", int(Monday), int(Friday), int(Sunday))
}
```

Output:

```text
Wednesday is a weekday
Sunday is a weekend
values: 0 4 6
```

#### Solution 5.2

```go
// Solution 5.2 — temperature conversion forces explicit conversions:
// the formula mixes ints and floats, so every step converts on purpose.
package main

import "fmt"

func celsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

func main() {
	for _, c := range []int{0, 20, 37, 100} {
		f := celsiusToFahrenheit(float64(c)) // int -> float64, explicitly
		fmt.Printf("%d°C = %.1f°F\n", c, f)
	}
}
```

Output:

```text
0°C = 32.0°F
20°C = 68.0°F
37°C = 98.6°F
100°C = 212.0°F
```

#### Solution 5.3

```go
// Solution 5.3 — overflow wraps at runtime (variables), but a constant
// that overflows is a compile error. Uncomment the const line to see it:
//
//	const tooBig int8 = 200  // error: constant 200 overflows int8
package main

import "fmt"

func main() {
	var n int8 = 127
	n = n + 1
	fmt.Println("int8 127 + 1 =", n) // wraps to -128: no panic, no warning

	var u uint8 = 0
	u = u - 1
	fmt.Println("uint8 0 - 1 =", u) // wraps to 255
}
```

Output:

```text
int8 127 + 1 = -128
uint8 0 - 1 = 255
```

#### Solution 5.4

```go
// Solution 5.4 (stretch) — an untyped constant takes the type each
// context demands; a typed constant refuses to mix.
package main

import "fmt"

func main() {
	const x = 3 // untyped: becomes int, float64, ... as needed

	var i int = x
	var f float64 = x
	var c complex128 = x
	fmt.Println(i, f, c)

	const y int = 3             // typed: now it is an int forever
	var f2 float64 = float64(y) // conversion must be written out
	fmt.Println(y, f2)
}
```

Output:

```text
3 3 (3+0i)
3 3
```

### Chapter 6 solutions

#### Solution 6.1

```go
// Solution 6.1 — count runes with range, never with len.
package main

import "fmt"

func runeCount(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

func main() {
	s := "naïve café"
	fmt.Printf("%q: %d bytes, %d runes\n", s, len(s), runeCount(s))
}
```

Output:

```text
"naïve café": 12 bytes, 10 runes
```

#### Solution 6.2

```go
// Solution 6.2 — s[0] is a byte; the first rune needs range (or a
// conversion). For multilingual text they are different things.
package main

import "fmt"

func main() {
	s := "élan"
	fmt.Printf("first byte: %d (0x%02X)\n", s[0], s[0])
	for _, r := range s {
		fmt.Printf("first rune: %q (%d)\n", r, r)
		break
	}
}
```

Output:

```text
first byte: 195 (0xC3)
first rune: 'é' (233)
```

#### Solution 6.3

```go
// Solution 6.3 — a price list aligned with width and precision verbs.
package main

import "fmt"

func main() {
	fmt.Printf("%-12s %8s\n", "ITEM", "PRICE")
	fmt.Printf("%-12s %8.2f\n", "coffee", 3.5)
	fmt.Printf("%-12s %8.2f\n", "sandwich", 7.25)
	fmt.Printf("%-12s %8.2f\n", "cheesecake", 5.0)
}
```

Output:

```text
ITEM            PRICE
coffee           3.50
sandwich         7.25
cheesecake       5.00
```

#### Solution 6.4

```go
// Solution 6.4 (stretch) — raw string literals keep backslashes literal
// (ideal for paths and banners); Sprintf builds a string without printing.
package main

import "fmt"

func main() {
	path := `C:\Users\ada\tasks.txt`
	fmt.Println("path as written:", path)

	banner := fmt.Sprintf("== %s ==", "taskman")
	fmt.Printf("%s (%d bytes)\n", banner, len(banner))
}
```

Output:

```text
path as written: C:\Users\ada\tasks.txt
== taskman == (13 bytes)
```

### Chapter 7 solutions

#### Solution 7.1

```go
// Solution 7.1 — FizzBuzz with a tagless switch: cases are conditions.
package main

import "fmt"

func fizzbuzz(n int) string {
	switch {
	case n%15 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return fmt.Sprintf("%d", n)
	}
}

func main() {
	for i := 1; i <= 15; i++ {
		fmt.Println(i, fizzbuzz(i))
	}
}
```

Output:

```text
1 1
2 2
3 Fizz
4 4
5 Buzz
6 Fizz
7 7
8 8
9 Fizz
10 Buzz
11 11
12 Fizz
13 13
14 14
15 FizzBuzz
```

#### Solution 7.2

```go
// Solution 7.2 — guard clauses: each invalid case leaves immediately,
// so the valid path reads top to bottom with no nesting.
package main

import (
	"errors"
	"fmt"
)

func validateAge(age int) error {
	if age < 0 {
		return errors.New("age must not be negative")
	}
	if age > 150 {
		return errors.New("age is implausible")
	}
	return nil
}

func main() {
	for _, age := range []int{-1, 30, 200} {
		fmt.Println(age, "->", validateAge(age))
	}
}
```

Output:

```text
-1 -> age must not be negative
30 -> <nil>
200 -> age is implausible
```

#### Solution 7.3

```go
// Solution 7.3 — a labelled break exits both loops at once when the
// first pair (i, j), i < j, with i*j == 36 is found.
package main

import "fmt"

func main() {
found:
	for i := 1; i <= 9; i++ {
		for j := i + 1; j <= 9; j++ {
			if i*j == 36 {
				fmt.Printf("first pair: %d * %d = 36\n", i, j)
				break found
			}
		}
	}
}
```

Output:

```text
first pair: 4 * 9 = 36
```

#### Solution 7.4

```go
// Solution 7.4 (stretch) — an infinite for with an explicit break:
// count the digits of a number by repeated division.
package main

import "fmt"

func digits(n int) int {
	if n == 0 {
		return 1
	}
	count := 0
	for {
		count++
		n /= 10
		if n == 0 {
			break
		}
	}
	return count
}

func main() {
	fmt.Println("digits of 7:", digits(7))
	fmt.Println("digits of 2026:", digits(2026))
	fmt.Println("digits of 0:", digits(0))
}
```

Output:

```text
digits of 7: 1
digits of 2026: 4
digits of 0: 1
```

### Chapter 8 solutions

#### Solution 8.1

```go
// Solution 8.1 — divide returns (value, error); the caller checks.
package main

import (
	"errors"
	"fmt"
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide: divisor is zero")
	}
	return a / b, nil
}

func main() {
	q, err := divide(10, 3)
	fmt.Println(q, err)
	_, err = divide(10, 0)
	fmt.Println("error:", err)
}
```

Output:

```text
3 <nil>
error: divide: divisor is zero
```

#### Solution 8.2

```go
// Solution 8.2 — parsing with a contract: positive counts only.
package main

import (
	"fmt"
	"strconv"
)

func parsePositive(text string) (int, error) {
	n, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("not a number: %q", text)
	}
	if n <= 0 {
		return 0, fmt.Errorf("must be positive: %d", n)
	}
	return n, nil
}

func main() {
	for _, text := range []string{"5", "0", "-2", "five"} {
		n, err := parsePositive(text)
		fmt.Printf("%q -> %d, %v\n", text, n, err)
	}
}
```

Output:

```text
"5" -> 5, <nil>
"0" -> 0, must be positive: 0
"-2" -> 0, must be positive: -2
"five" -> 0, not a number: "five"
```

#### Solution 8.3

```go
// Solution 8.3 — named results in a short function, where the naked
// return is clear. Beyond a few lines, name results but return explicitly.
package main

import "fmt"

// area returns the area of a rectangle w by h.
func area(w, h int) (a int) {
	a = w * h
	return // naked return: acceptable only because the function is tiny
}

func main() {
	fmt.Println("area 3x4:", area(3, 4))
}
```

Output:

```text
area 3x4: 12
```

#### Solution 8.4

```go
// Solution 8.4 (stretch) — three return values: split "host:port"
// by hand, reporting every malformed shape as an error.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func splitHostPort(addr string) (string, int, error) {
	host, portText, ok := strings.Cut(addr, ":")
	if !ok {
		return "", 0, fmt.Errorf("missing ':' in %q", addr)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return "", 0, fmt.Errorf("bad port in %q: %v", addr, err)
	}
	return host, port, nil
}

func main() {
	host, port, err := splitHostPort("localhost:8080")
	fmt.Println(host, port, err)
	_, _, err = splitHostPort("localhost")
	fmt.Println("error:", err)
}
```

Output:

```text
localhost 8080 <nil>
error: missing ':' in "localhost"
```

### Chapter 9 solutions

#### Solution 9.1

```go
// Solution 9.1 — variadic Max with the empty case reported, not hidden.
package main

import (
	"errors"
	"fmt"
)

func Max(nums ...int) (int, error) {
	if len(nums) == 0 {
		return 0, errors.New("max: no values")
	}
	m := nums[0]
	for _, n := range nums[1:] {
		if n > m {
			m = n
		}
	}
	return m, nil
}

func main() {
	m, err := Max(3, 9, 4)
	fmt.Println(m, err)
	_, err = Max()
	fmt.Println("error:", err)
}
```

Output:

```text
9 <nil>
error: max: no values
```

#### Solution 9.2

```go
// Solution 9.2 — a closure factory: each returned function captures
// its own factor, independent of the others.
package main

import "fmt"

func makeMultiplier(factor int) func(int) int {
	return func(n int) int {
		return n * factor
	}
}

func main() {
	double := makeMultiplier(2)
	triple := makeMultiplier(3)
	fmt.Println("double(5):", double(5))
	fmt.Println("triple(5):", triple(5))
	fmt.Println("double(7):", double(7)) // unaffected by triple
}
```

Output:

```text
double(5): 10
triple(5): 15
double(7): 14
```

#### Solution 9.3

```go
// Solution 9.3 — defer inside a loop registers every call, and they
// all run at FUNCTION return, newest first. Three, two, one — at the end.
package main

import "fmt"

func countDown() {
	for i := 1; i <= 3; i++ {
		defer fmt.Println("deferred", i)
	}
	fmt.Println("loop finished")
}

func main() {
	countDown()
	fmt.Println("main continues")
}
```

Output:

```text
loop finished
deferred 3
deferred 2
deferred 1
main continues
```

#### Solution 9.4

```go
// Solution 9.4 (stretch) — a dispatcher without maps (Session 12's tool):
// a function that returns function values, selected by a switch.
package main

import "fmt"

func choose(op string) func(int, int) int {
	switch op {
	case "add":
		return func(a, b int) int { return a + b }
	case "mul":
		return func(a, b int) int { return a * b }
	default:
		return func(a, b int) int { return 0 }
	}
}

func main() {
	fmt.Println("add:", choose("add")(3, 4))
	fmt.Println("mul:", choose("mul")(3, 4))
}
```

Output:

```text
add: 7
mul: 12
```

### Chapter 10 solutions

#### Solution 10.1

```go
// Solution 10.1 — make with capacity, then append: no reallocation needed.
package main

import "fmt"

func main() {
	names := make([]string, 0, 3)
	names = append(names, "ada", "grace", "edsger")
	fmt.Printf("len=%d cap=%d %v\n", len(names), cap(names), names)
}
```

Output:

```text
len=3 cap=3 [ada grace edsger]
```

#### Solution 10.2

```go
// Solution 10.2 — predict len/cap of each expression, then run and check.
// Rule: len = high-low; cap = cap(s)-low.
package main

import "fmt"

func main() {
	s := make([]int, 4, 8) // len 4, cap 8
	fmt.Printf("s:      len=%d cap=%d\n", len(s), cap(s))
	fmt.Printf("s[1:3]: len=%d cap=%d\n", len(s[1:3]), cap(s[1:3])) // 2, 7
	fmt.Printf("s[:2]:  len=%d cap=%d\n", len(s[:2]), cap(s[:2]))   // 2, 8
	fmt.Printf("s[3:]:  len=%d cap=%d\n", len(s[3:]), cap(s[3:]))   // 1, 5
}
```

Output:

```text
s:      len=4 cap=8
s[1:3]: len=2 cap=7
s[:2]:  len=2 cap=8
s[3:]:  len=1 cap=5
```

#### Solution 10.3

```go
// Solution 10.3 — mutation needs index access. The range variable is a
// copy: doubling it changes nothing. Index access writes the real element.
package main

import "fmt"

func main() {
	s := []int{1, 2, 3}
	for _, v := range s {
		v *= 2 // the copy only
	}
	fmt.Println("after range attempt:", s)

	for i := range s {
		s[i] *= 2
	}
	fmt.Println("after index access: ", s)
}
```

Output:

```text
after range attempt: [1 2 3]
after index access:  [2 4 6]
```

#### Solution 10.4

```go
// Solution 10.4 (stretch) — watch capacity grow: append doubles small
// slices, then grows by a shrinking fraction. Never rely on exact numbers;
// rely on the shape: growth is geometric, so append stays cheap on average.
package main

import "fmt"

func main() {
	var s []int
	lastCap := 0
	for i := 0; i < 10; i++ {
		s = append(s, i)
		if cap(s) != lastCap {
			fmt.Printf("len=%d new cap=%d\n", len(s), cap(s))
			lastCap = cap(s)
		}
	}
}
```

Output:

```text
len=1 new cap=4
len=5 new cap=8
len=9 new cap=16
```

### Chapter 11 solutions

#### Solution 11.1

```go
// Solution 11.1 — the aliasing bug, fixed: the full slice expression
// caps the subslice, so append reallocates instead of overwriting s.
package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4}
	first := s[:2:2] // len 2, cap 2: no room to grow into s
	grown := append(first, 99)
	fmt.Println("s unchanged:", s)
	fmt.Println("grown:", grown)
}
```

Output:

```text
s unchanged: [1 2 3 4]
grown: [1 2 99]
```

#### Solution 11.2

```go
// Solution 11.2 — the slices package: clone before you mutate someone
// else's slice; sort and search the clone.
package main

import (
	"fmt"
	"slices"
)

func main() {
	original := []int{9, 3, 7, 3}
	work := slices.Clone(original)
	slices.Sort(work)
	fmt.Println("sorted clone:", work)
	fmt.Println("original untouched:", original)
	fmt.Println("has 7:", slices.Contains(work, 7), "has 4:", slices.Contains(work, 4))
}
```

Output:

```text
sorted clone: [3 3 7 9]
original untouched: [9 3 7 3]
has 7: true has 4: false
```

#### Solution 11.3

```go
// Solution 11.3 — copy into an exactly-sized destination: the copy is
// independent of the source from this moment on.
package main

import "fmt"

func main() {
	src := []int{10, 20, 30, 40, 50}
	first3 := make([]int, 3)
	n := copy(first3, src)
	src[0] = -1
	fmt.Println("copied:", n, "first3:", first3, "src now:", src)
}
```

Output:

```text
copied: 3 first3: [10 20 30] src now: [-1 20 30 40 50]
```

#### Solution 11.4

```go
// Solution 11.4 (stretch) — retention: returning big[:3] would keep the
// whole 10,000-element array alive for three values. Clone the small
// piece and let the big array be collected.
package main

import (
	"fmt"
	"slices"
)

func keepFirst(big []int) []int {
	return slices.Clone(big[:3])
}

func main() {
	big := make([]int, 10000)
	big[0], big[1], big[2] = 7, 8, 9
	small := keepFirst(big)
	fmt.Println("kept:", small, "len:", len(small), "cap:", cap(small))
}
```

Output:

```text
kept: [7 8 9] len: 3 cap: 3
```

### Chapter 12 solutions

#### Solution 12.1

```go
// Solution 12.1 — letter frequency in a single word.
package main

import "fmt"

func main() {
	counts := make(map[rune]int)
	for _, r := range "mississippi" {
		counts[r]++
	}
	fmt.Println("'s' appears", counts['s'], "times")
	fmt.Println("'i' appears", counts['i'], "times")
	fmt.Println("distinct letters:", len(counts))
}
```

Output:

```text
's' appears 4 times
'i' appears 4 times
distinct letters: 4
```

#### Solution 12.2

```go
// Solution 12.2 — map iteration order is random, so any report built
// from a map must sort its keys first. Deterministic output, every run.
package main

import (
	"fmt"
	"slices"
)

func main() {
	counts := map[string]int{"deploy": 2, "add": 5, "list": 9}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Printf("%s: %d\n", k, counts[k])
	}
}
```

Output:

```text
add: 5
deploy: 2
list: 9
```

#### Solution 12.3

```go
// Solution 12.3 — comma-ok distinguishes "absent" from "present with a
// zero value", and a default can be installed without clobbering.
package main

import "fmt"

func setDefault(m map[string]int, key string, def int) {
	if _, ok := m[key]; !ok {
		m[key] = def
	}
}

func main() {
	settings := map[string]int{"retries": 0} // present, deliberately zero
	setDefault(settings, "retries", 3)       // must NOT overwrite
	setDefault(settings, "timeout", 30)      // absent: installed
	fmt.Println("retries:", settings["retries"], "timeout:", settings["timeout"])
}
```

Output:

```text
retries: 0 timeout: 30
```

#### Solution 12.4

```go
// Solution 12.4 (stretch) — delete removes one key; clear empties the
// map in place (the map itself stays usable).
package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	delete(m, "b")
	fmt.Println("after delete b:", len(m))
	clear(m)
	fmt.Println("after clear:", len(m))
	m["d"] = 4
	fmt.Println("still usable:", m)
}
```

Output:

```text
after delete b: 2
after clear: 0
still usable: map[d:4]
```

### Chapter 13 solutions

#### Solution 13.1

```go
// Solution 13.1 — a Book modelled with a struct and keyed literals.
package main

import "fmt"

type Book struct {
	Title  string
	Author string
	Pages  int
}

func main() {
	b := Book{Title: "The Go Programming Language", Author: "Donovan & Kernighan", Pages: 380}
	fmt.Printf("%+v\n", b)
	fmt.Printf("%q by %s, %d pages\n", b.Title, b.Author, b.Pages)
}
```

Output:

```text
{Title:The Go Programming Language Author:Donovan & Kernighan Pages:380}
"The Go Programming Language" by Donovan & Kernighan, 380 pages
```

#### Solution 13.2

```go
// Solution 13.2 — design for the zero value: a Config that is valid
// before anything is set, because its fields' zero values ARE the defaults.
package main

import "fmt"

type Config struct {
	Host    string // "" means: the caller fills it or fails loudly
	Port    int    // 0 is the sentinel for "not chosen yet"
	Retries int    // 0 retries is a legitimate choice
}

func main() {
	var cfg Config
	fmt.Printf("zero config: %+v\n", cfg)
	fmt.Println("usable immediately:", cfg.Port == 0 && cfg.Retries == 0)
}
```

Output:

```text
zero config: {Host: Port:0 Retries:0}
usable immediately: true
```

#### Solution 13.3

```go
// Solution 13.3 — structs compose by naming fields of other struct types.
package main

import "fmt"

type LineItem struct {
	Name  string
	Price int // cents
}

type Order struct {
	ID   int
	Item LineItem
}

func main() {
	o := Order{ID: 1, Item: LineItem{Name: "coffee", Price: 350}}
	fmt.Printf("order #%d: %s, %d cents\n", o.ID, o.Item.Name, o.Item.Price)
}
```

Output:

```text
order #1: coffee, 350 cents
```

#### Solution 13.4

```go
// Solution 13.4 (stretch) — a struct with only comparable fields is
// itself comparable, so it can be a map key.
package main

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	visits := make(map[Point]int)
	visits[Point{1, 2}]++
	visits[Point{1, 2}]++
	visits[Point{3, 4}]++
	fmt.Println("visits to (1,2):", visits[Point{1, 2}])
	fmt.Println("distinct points:", len(visits))
}
```

Output:

```text
visits to (1,2): 2
distinct points: 2
```

### Chapter 14 solutions

#### Solution 14.1

```go
// Solution 14.1 — methods on a named non-struct type; both read-only,
// so value receivers are right.
package main

import "fmt"

type Temperature float64

func (t Temperature) Celsius() float64 {
	return float64(t)
}

func (t Temperature) Fahrenheit() float64 {
	return float64(t)*9/5 + 32
}

func main() {
	boiling := Temperature(100)
	fmt.Printf("%.0f°C = %.0f°F\n", boiling.Celsius(), boiling.Fahrenheit())
}
```

Output:

```text
100°C = 212°F
```

#### Solution 14.2

```go
// Solution 14.2 — mutating methods take pointer receivers; the
// read-only one takes a value receiver. (Once any method needs a
// pointer, many teams make all of them pointer receivers for
// consistency — here the mix is deliberate to show the rule.)
package main

import "fmt"

type Account struct {
	Cents int
}

func (a *Account) Deposit(cents int) {
	a.Cents += cents
}

func (a *Account) Withdraw(cents int) bool {
	if cents > a.Cents {
		return false
	}
	a.Cents -= cents
	return true
}

func (a Account) Balance() int {
	return a.Cents
}

func main() {
	acc := Account{}
	acc.Deposit(1000)
	fmt.Println("withdraw 250 ok:", acc.Withdraw(250))
	fmt.Println("withdraw 900 ok:", acc.Withdraw(900))
	fmt.Println("balance:", acc.Balance())
}
```

Output:

```text
withdraw 250 ok: true
withdraw 900 ok: false
balance: 750
```

#### Solution 14.3

```go
// Solution 14.3 — the bug from the exercise: Complete() used a value
// receiver, so the task looked done inside the method and pending
// outside it. The fix is one character: *Task.
package main

import "fmt"

type Task struct {
	Title string
	Done  bool
}

func (t *Task) Complete() {
	t.Done = true
}

func main() {
	t := Task{Title: "deploy"}
	t.Complete()
	fmt.Println("done:", t.Done)
}
```

Output:

```text
done: true
```

#### Solution 14.4

```go
// Solution 14.4 (stretch) — behaviour on an enum type: methods hold
// the rules, so call sites read as questions.
package main

import "fmt"

type Priority int

const (
	Low Priority = iota
	Normal
	High
)

func (p Priority) Describe() string {
	switch p {
	case Low:
		return "low"
	case Normal:
		return "normal"
	case High:
		return "high"
	}
	return "unknown"
}

// BlocksRelease reports whether work at this priority gates a release.
func (p Priority) BlocksRelease() bool {
	return p == High
}

func main() {
	fmt.Println(High.Describe(), "blocks release:", High.BlocksRelease())
	fmt.Println(Low.Describe(), "blocks release:", Low.BlocksRelease())
}
```

Output:

```text
high blocks release: true
low blocks release: false
```

### Chapter 15 solutions

#### Solution 15.1

```go
// Solution 15.1 — swap through pointers: the only way a function can
// exchange its caller's variables.
package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func main() {
	x, y := 1, 2
	swap(&x, &y)
	fmt.Println("x:", x, "y:", y)
}
```

Output:

```text
x: 2 y: 1
```

#### Solution 15.2

```go
// Solution 15.2 — applying a pointer-taking function to every element
// of a slice: &s[i] is the address of the real element.
package main

import "fmt"

func increment(p *int) {
	*p++
}

func main() {
	s := []int{1, 2, 3}
	for i := range s {
		increment(&s[i])
	}
	fmt.Println(s)
}
```

Output:

```text
[2 3 4]
```

#### Solution 15.3

```go
// Solution 15.3 — find returns *string, with nil as the "absent" signal.
package main

import "fmt"

func findName(names []string, want string) *string {
	for i := range names {
		if names[i] == want {
			return &names[i]
		}
	}
	return nil
}

func main() {
	names := []string{"ada", "grace", "edsger"}
	if p := findName(names, "grace"); p != nil {
		fmt.Println("found:", *p)
	}
	fmt.Println("missing is nil:", findName(names, "alan") == nil)
}
```

Output:

```text
found: grace
missing is nil: true
```

#### Solution 15.4

```go
// Solution 15.4 (stretch) — a pointer field lets several values share
// one Manager; updating through any of them is visible in all.
package main

import "fmt"

type Manager struct {
	Name string
}

type Team struct {
	Name    string
	Manager *Manager
}

func main() {
	ada := &Manager{Name: "Ada"}
	backend := Team{Name: "backend", Manager: ada}
	platform := Team{Name: "platform", Manager: ada}

	backend.Manager.Name = "Ada Lovelace"
	fmt.Println("platform sees:", platform.Manager.Name)
}
```

Output:

```text
platform sees: Ada Lovelace
```

### Chapter 16 solutions

#### Solution 16.1

```go
// Solution 16.1 — escape analysis, verified with:
//
//	go build -gcflags='-m' .
//
// Real compiler verdicts on this file (Go 1.27.3) include:
//
//	./main.go:22:2: moved to heap: n
//
// valueOut's n stays on the stack because only its copy leaves;
// pointerOut's n must outlive the call, so it escapes.
package main

import "fmt"

func valueOut() int {
	n := 10
	return n
}

func pointerOut() *int {
	n := 20
	return &n
}

func main() {
	fmt.Println(valueOut(), *pointerOut())
}
```

Output:

```text
10 20
```

#### Solution 16.2

```go
// Solution 16.2 — the decision guide: copy small values (Point),
// share large or mutable ones by pointer (Grid).
package main

import "fmt"

type Point struct {
	X, Y int
}

func move(p Point, dx int) Point { // small: copy in, copy out
	p.X += dx
	return p
}

type Grid struct {
	Cells [100]int
	Name  string
}

func rename(g *Grid, name string) { // large: pointer, no 800-byte copies
	g.Name = name
}

func main() {
	p := move(Point{1, 2}, 10)
	fmt.Println("moved point:", p)

	g := &Grid{Name: "old"}
	rename(g, "new")
	fmt.Println("grid:", g.Name)
}
```

Output:

```text
moved point: {11 2}
grid: new
```

#### Solution 16.3

```go
// Solution 16.3 — a map passed to a function is shared: the function
// receives a copy of the map descriptor, and the table behind it is the
// caller's table. Mutations land. This is aliasing, the common root of
// most beginner data bugs — powerful when intended, nasty when not.
package main

import "fmt"

func register(m map[string]int, key string) {
	m[key]++
}

func main() {
	counts := make(map[string]int)
	register(counts, "deploys")
	register(counts, "deploys")
	fmt.Println("deploys:", counts["deploys"])
}
```

Output:

```text
deploys: 2
```

#### Solution 16.4

```go
// Solution 16.4 (stretch) — allocation pressure in miniature: += on a
// string allocates a new string every step; strings.Builder grows one
// buffer. Both produce the same result; only the cost differs.
package main

import (
	"fmt"
	"strings"
)

func main() {
	var slow string
	for i := 0; i < 5; i++ {
		slow += "x"
	}

	var b strings.Builder
	for i := 0; i < 5; i++ {
		b.WriteString("x")
	}
	fmt.Println(slow, b.String(), slow == b.String())
}
```

Output:

```text
xxxxx xxxxx true
```

### Chapter 17 solutions

#### Solution 17.1

```go
// Solution 17.1 — filtering a slice of structs with a plain loop.
package main

import "fmt"

type Task struct {
	ID   int
	Name string
	Done bool
}

func openTasks(tasks []Task) []Task {
	var out []Task
	for _, t := range tasks {
		if !t.Done {
			out = append(out, t)
		}
	}
	return out
}

func main() {
	tasks := []Task{{1, "write", true}, {2, "deploy", false}, {3, "review", false}}
	fmt.Println("open:", openTasks(tasks))
}
```

Output:

```text
open: [{2 deploy false} {3 review false}]
```

#### Solution 17.2

```go
// Solution 17.2 — updating a struct in a map: copy out, modify, store
// back. m[id].Done = true does not compile — map elements are not
// addressable, and this pattern is the fix.
package main

import "fmt"

type Task struct {
	ID   int
	Name string
	Done bool
}

func main() {
	m := map[int]Task{1: {ID: 1, Name: "write"}, 2: {ID: 2, Name: "deploy"}}
	t := m[2]
	t.Done = true
	m[2] = t
	fmt.Println("task 2:", m[2])
}
```

Output:

```text
task 2: {2 deploy true}
```

#### Solution 17.3

```go
// Solution 17.3 — order-preserving delete from a slice.
package main

import "fmt"

func removeAt(s []string, i int) []string {
	return append(s[:i], s[i+1:]...)
}

func main() {
	s := []string{"a", "b", "c", "d"}
	s = removeAt(s, 1)
	fmt.Println(s)
}
```

Output:

```text
[a c d]
```

#### Solution 17.4

```go
// Solution 17.4 (stretch) — storing pointers in a map flips the rule:
// elements ARE mutable in place, because the map holds addresses.
// The cost: aliasing — every holder of the pointer sees every change.
package main

import "fmt"

type Task struct {
	ID   int
	Name string
	Done bool
}

func main() {
	m := map[int]*Task{1: {ID: 1, Name: "write"}, 2: {ID: 2, Name: "deploy"}}
	m[2].Done = true // compiles: m[2] is a pointer; follow it and mutate
	fmt.Println("task 2:", *m[2])
}
```

Output:

```text
task 2: {2 deploy true}
```

### Chapter 18 solutions

#### Solution 18.1

```go
// Solution 18.1 — save a slice of strings as lines, load it back.
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "names.txt"
	names := []string{"ada", "grace", "edsger"}
	content := strings.Join(names, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		fmt.Println("save:", err)
		os.Exit(1)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("load:", err)
		os.Exit(1)
	}
	loaded := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	fmt.Println("round trip:", loaded)
	_ = os.Remove(path)
}
```

Output:

```text
round trip: [ada grace edsger]
```

#### Solution 18.2

```go
// Solution 18.2 — two flags: -name and -n (repeat count).
// Run: go run . -name Ada -n 2
package main

import (
	"flag"
	"fmt"
)

func main() {
	name := flag.String("name", "world", "who to greet")
	n := flag.Int("n", 1, "how many times")
	flag.Parse()
	for i := 0; i < *n; i++ {
		fmt.Println("hello,", *name)
	}
}
```

Output:

```text
hello, world
```

#### Solution 18.3

```go
// Solution 18.3 — a missing file at first run is a fresh start, not a
// failure. Any OTHER error is real and must surface.
package main

import (
	"fmt"
	"os"
)

func loadNames(path string) ([]string, error) {
	_, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // fresh start
		}
		return nil, err
	}
	return nil, nil // parsing is Chapter 18's project work; shape only here
}

func main() {
	names, err := loadNames("definitely-missing.txt")
	fmt.Println("names:", names, "err:", err)
}
```

Output:

```text
names: [] err: <nil>
```

#### Solution 18.4

```go
// Solution 18.4 (stretch) — portable paths with path/filepath, and
// MkdirAll so the program creates what it needs.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir := filepath.Join("data", "tasks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Println("mkdir:", err)
		os.Exit(1)
	}
	path := filepath.Join(dir, "list.txt")
	if err := os.WriteFile(path, []byte("write report\n"), 0o644); err != nil {
		fmt.Println("write:", err)
		os.Exit(1)
	}
	fmt.Println("wrote:", path)
	_ = os.RemoveAll("data")
}
```

Output:

```text
wrote: data/tasks/list.txt
```

### Chapter 19 solutions

#### Solution 19.1

`internal/rules/rules.go` (same module):

```go
// Package internal rules: only code inside the parent of internal/
// may import this package. The compiler enforces it.
package rules

// MaxTitleLen is the longest task title the CLI accepts.
const MaxTitleLen = 80
```

`textx/textx.go` (same module):

```go
// Package textx holds the small text helpers of the demo program.
// Its name is short, lowercase, and says what it provides.
package textx

import "strings"

// Shout returns s upper-cased with an exclamation mark.
func Shout(s string) string {
	return strings.ToUpper(s) + "!"
}

// CountWords counts whitespace-separated words in s.
func CountWords(s string) int {
	return len(strings.Fields(s))
}
```

```go
// Solution 19.1 — what began as one file is now main + a package:
// the logic lives in textx; main only prints.
package main

import (
	"fmt"

	"solch19/textx"
)

func main() {
	fmt.Println(textx.Shout("write the report"))
	fmt.Println("words:", textx.CountWords("write the report today"))
}
```

Output:

```text
WRITE THE REPORT!
words: 4
```

#### Solution 19.2

`internal/rules/rules.go` (same module):

```go
// Package internal rules: only code inside the parent of internal/
// may import this package. The compiler enforces it.
package rules

// MaxTitleLen is the longest task title the CLI accepts.
const MaxTitleLen = 80
```

`textx/textx.go` (same module):

```go
// Package textx holds the small text helpers of the demo program.
// Its name is short, lowercase, and says what it provides.
package textx

import "strings"

// Shout returns s upper-cased with an exclamation mark.
func Shout(s string) string {
	return strings.ToUpper(s) + "!"
}

// CountWords counts whitespace-separated words in s.
func CountWords(s string) int {
	return len(strings.Fields(s))
}
```

```go
// Solution 19.2 — documentation is part of the deliverable.
// Verify with: go doc solch19/ex2.Limit
package main

import "fmt"

// Limit is the maximum number of tasks shown by one list command.
const Limit = 50

// WithinLimit reports whether n fits in one listing.
func WithinLimit(n int) bool {
	return n <= Limit
}

func main() {
	fmt.Println("30 within limit:", WithinLimit(30))
	fmt.Println("80 within limit:", WithinLimit(80))
}
```

Output:

```text
30 within limit: true
80 within limit: false
```

#### Solution 19.3

`internal/rules/rules.go` (same module):

```go
// Package internal rules: only code inside the parent of internal/
// may import this package. The compiler enforces it.
package rules

// MaxTitleLen is the longest task title the CLI accepts.
const MaxTitleLen = 80
```

`textx/textx.go` (same module):

```go
// Package textx holds the small text helpers of the demo program.
// Its name is short, lowercase, and says what it provides.
package textx

import "strings"

// Shout returns s upper-cased with an exclamation mark.
func Shout(s string) string {
	return strings.ToUpper(s) + "!"
}

// CountWords counts whitespace-separated words in s.
func CountWords(s string) int {
	return len(strings.Fields(s))
}
```

```go
// Solution 19.3 — a package named for what it provides: validate.
package main

import "fmt"

// LooksLikeEmail is a deliberately small check: one '@', a dot after
// it, no spaces. Real validation is a later course's problem; the
// package boundary is this session's point.
func LooksLikeEmail(s string) bool {
	at := -1
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			return false
		}
		if s[i] == '@' {
			at = i
		}
	}
	if at < 1 {
		return false
	}
	for i := at + 1; i < len(s); i++ {
		if s[i] == '.' {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println("ada@example.com:", LooksLikeEmail("ada@example.com"))
	fmt.Println("ada.example.com:", LooksLikeEmail("ada.example.com"))
	fmt.Println("a b@c.d:       ", LooksLikeEmail("a b@c.d"))
}
```

Output:

```text
ada@example.com: true
ada.example.com: false
a b@c.d:        false
```

#### Solution 19.4

`internal/rules/rules.go` (same module):

```go
// Package internal rules: only code inside the parent of internal/
// may import this package. The compiler enforces it.
package rules

// MaxTitleLen is the longest task title the CLI accepts.
const MaxTitleLen = 80
```

`textx/textx.go` (same module):

```go
// Package textx holds the small text helpers of the demo program.
// Its name is short, lowercase, and says what it provides.
package textx

import "strings"

// Shout returns s upper-cased with an exclamation mark.
func Shout(s string) string {
	return strings.ToUpper(s) + "!"
}

// CountWords counts whitespace-separated words in s.
func CountWords(s string) int {
	return len(strings.Fields(s))
}
```

```go
// Solution 19.4 (stretch) — an internal package, importable here
// because this program lives in the same module, under internal/'s
// parent directory. A program in another module could not import it.
package main

import (
	"fmt"

	"solch19/internal/rules"
)

func main() {
	fmt.Println("max title length:", rules.MaxTitleLen)
}
```

Output:

```text
max title length: 80
```

### Chapter 20 solutions

#### Solution 20.1

```go
// Solution 20.1 — a two-command dispatcher over a function-value table
// (the Session 9 pattern, doing Session 20's job).
package main

import (
	"fmt"
	"strings"
)

func main() {
	commands := map[string]func([]string){
		"echo":  func(args []string) { fmt.Println(strings.Join(args, " ")) },
		"count": func(args []string) { fmt.Println(len(args), "words") },
	}
	commands["echo"]([]string{"hello", "from", "dispatch"})
	commands["count"]([]string{"one", "two", "three"})
}
```

Output:

```text
hello from dispatch
3 words
```

#### Solution 20.2

```go
// Solution 20.2 — parse defensively: arity first, then content, with
// errors a user can act on.
package main

import (
	"fmt"
	"strings"
)

func parseAdd(args []string) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("usage: add <title>")
	}
	title := strings.Join(args, " ")
	if len(title) > 80 {
		return "", fmt.Errorf("title too long: %d chars (max 80)", len(title))
	}
	return title, nil
}

func main() {
	title, err := parseAdd([]string{"write", "the", "report"})
	fmt.Println(title, "| err:", err)
	_, err = parseAdd(nil)
	fmt.Println("err:", err)
}
```

Output:

```text
write the report | err: <nil>
err: usage: add <title>
```

#### Solution 20.3

```go
// Solution 20.3 — ID allocation by monotonic counter. max+1 was the
// alternative; it reuses the ID of a just-deleted newest task, which
// corrupts anything that remembered the old ID. A counter never reuses.
package main

import "fmt"

type Allocator struct {
	next int
}

func (a *Allocator) NextID() int {
	a.next++
	return a.next
}

func main() {
	var a Allocator
	fmt.Println(a.NextID(), a.NextID(), a.NextID())
}
```

Output:

```text
1 2 3
```

#### Solution 20.4

```go
// Solution 20.4 (stretch) — unknown commands fail with the usage text
// attached, so the user learns the interface from the error itself.
package main

import "fmt"

func usage() string {
	return "commands: add, list, done, rename, remove, shorten, resolve, stats"
}

func run(cmd string) error {
	switch cmd {
	case "add", "list", "done", "rename", "remove", "shorten", "resolve", "stats":
		return nil
	}
	return fmt.Errorf("unknown command %q\n%s", cmd, usage())
}

func main() {
	fmt.Println("add ->", run("add"))
	fmt.Println("ad ->", run("ad"))
}
```

Output:

```text
add -> <nil>
ad -> unknown command "ad"
commands: add, list, done, rename, remove, shorten, resolve, stats
```

### Chapter 21 solutions

#### Solution 21.1

```go
// Solution 21.1 — hand-trace, then verify: base-62 Encode at the
// boundaries where a new digit appears (62, 62^2).
package main

import "fmt"

const digits = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func Encode(n int) string {
	if n == 0 {
		return "0"
	}
	var out []byte
	for n > 0 {
		out = append([]byte{digits[n%62]}, out...)
		n /= 62
	}
	return string(out)
}

func main() {
	for _, n := range []int{1, 9, 10, 35, 36, 61, 62, 63, 3844} {
		fmt.Printf("%d -> %q\n", n, Encode(n))
	}
}
```

Output:

```text
1 -> "1"
9 -> "9"
10 -> "a"
35 -> "z"
36 -> "A"
61 -> "Z"
62 -> "10"
63 -> "11"
3844 -> "100"
```

#### Solution 21.2

```go
// Solution 21.2 — Decode is Encode's inverse; prove it for 1..1000.
package main

import (
	"fmt"
	"strings"
)

const digits = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func Encode(n int) string {
	if n == 0 {
		return "0"
	}
	var out []byte
	for n > 0 {
		out = append([]byte{digits[n%62]}, out...)
		n /= 62
	}
	return string(out)
}

func Decode(code string) int {
	n := 0
	for i := 0; i < len(code); i++ {
		n = n*62 + strings.IndexByte(digits, code[i])
	}
	return n
}

func main() {
	ok := true
	for n := 1; n <= 1000; n++ {
		if Decode(Encode(n)) != n {
			fmt.Println("mismatch at", n)
			ok = false
		}
	}
	fmt.Println("round trip 1..1000:", ok)
}
```

Output:

```text
round trip 1..1000: true
```

#### Solution 21.3

```go
// Solution 21.3 — a minimal shortener with deduplication: the reverse
// map (URL -> code) is what makes "same URL, same code" cheap.
package main

import "fmt"

type Shortener struct {
	byCode  map[string]string
	byURL   map[string]string
	counter int
}

func New() *Shortener {
	return &Shortener{byCode: make(map[string]string), byURL: make(map[string]string)}
}

func (s *Shortener) Shorten(url string) string {
	if code, ok := s.byURL[url]; ok {
		return code
	}
	s.counter++
	code := fmt.Sprintf("%d", s.counter) // base-62 lives in the project; digits serve here
	s.byCode[code] = url
	s.byURL[url] = code
	return code
}

func main() {
	s := New()
	fmt.Println(s.Shorten("https://go.dev"))
	fmt.Println(s.Shorten("https://pkg.go.dev"))
	fmt.Println(s.Shorten("https://go.dev")) // deduplicated: 1 again
}
```

Output:

```text
1
2
1
```

#### Solution 21.4

```go
// Solution 21.4 (stretch) — the most-visited link: a linear scan over
// the map, keeping the best. (Map order is random, but the maximum is
// unique here, so the answer is stable.)
package main

import "fmt"

type Link struct {
	Code   string
	Visits int
}

func topLink(links map[string]Link) Link {
	var best Link
	for _, l := range links {
		if l.Visits > best.Visits {
			best = l
		}
	}
	return best
}

func main() {
	links := map[string]Link{
		"1": {Code: "1", Visits: 3},
		"2": {Code: "2", Visits: 9},
		"3": {Code: "3", Visits: 5},
	}
	fmt.Println("top:", topLink(links))
}
```

Output:

```text
top: {2 9}
```

### Chapter 22 solutions

#### Solution 22.1

```go
// Solution 22.1 — B1 fixed: the unused import is gone, and count is
// used. Diagnosis first: two separate compiler complaints, one cause
// (leftover code from an edit).
package main

import "fmt"

func main() {
	count := 3
	fmt.Println("starting with", count, "tasks")
}
```

Output:

```text
starting with 3 tasks
```

#### Solution 22.2

```go
// Solution 22.2 — B2 fixed: converting a number to text is a function
// call (strconv.Itoa), never a conversion. int -> string conversion
// would give a one-rune string, which is why Go forbids it here.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	var label string = strconv.Itoa(42)
	fmt.Println(label)
}
```

Output:

```text
42
```

#### Solution 22.3

```go
// Solution 22.3 — B3 fixed: the index is checked against the length
// before use. The panic's stack trace named this exact line.
package main

import "fmt"

func main() {
	scores := []int{10, 20, 30}
	i := 5
	if i < len(scores) {
		fmt.Println("score:", scores[i])
	} else {
		fmt.Printf("no score at index %d (length %d)\n", i, len(scores))
	}
}
```

Output:

```text
no score at index 5 (length 3)
```

#### Solution 22.4

```go
// Solution 22.4 — B4 fixed: both panics. The divisor is guarded, and
// the pointer is initialised before use (and would be nil-checked at
// every boundary where it could legitimately be absent).
package main

import "fmt"

type Task struct {
	Title string
}

func main() {
	total, count := 10, 0
	if count == 0 {
		fmt.Println("average: undefined (no items)")
	} else {
		fmt.Println("average:", total/count)
	}

	t := &Task{Title: "deploy"}
	fmt.Println(t.Title)
}
```

Output:

```text
average: undefined (no items)
deploy
```

### Chapter 23 solutions

#### Solution 23.1

```go
// Solution 23.1 — the messy original, refactored: gofmt-clean layout,
// names that say what things are, guard clause instead of nesting,
// no dead code. Run gofmt -l and go vet over this file: silence.
package main

import "fmt"

// summarise renders one line per task count.
func summarise(pending, done int) string {
	if pending == 0 && done == 0 {
		return "no tasks yet"
	}
	return fmt.Sprintf("%d pending, %d done", pending, done)
}

func main() {
	fmt.Println(summarise(3, 2))
	fmt.Println(summarise(0, 0))
}
```

Output:

```text
3 pending, 2 done
no tasks yet
```

#### Solution 23.2

```go
// Solution 23.2 — documentation pass: every exported identifier is
// documented, each comment starting with the name it documents.
package main

import "fmt"

// StatusName maps a stored status number to its display name.
// Numbers outside 0–2 return "unknown" rather than panicking:
// stored data outlives code, and old files must stay readable.
func StatusName(n int) string {
	switch n {
	case 0:
		return "pending"
	case 1:
		return "active"
	case 2:
		return "done"
	}
	return "unknown"
}

func main() {
	fmt.Println(StatusName(1), StatusName(9))
}
```

Output:

```text
active unknown
```

#### Solution 23.3

```go
// Solution 23.3 (stretch) — a demo script is a deliverable too:
// five commands that show the whole CLI in under a minute.
package main

import "fmt"

func main() {
	script := []string{
		"taskman add write the report",
		"taskman add deploy the service",
		"taskman list",
		"taskman done 1",
		"taskman shorten https://go.dev",
		"taskman list",
	}
	for i, line := range script {
		fmt.Printf("%d. %s\n", i+1, line)
	}
}
```

Output:

```text
1. taskman add write the report
2. taskman add deploy the service
3. taskman list
4. taskman done 1
5. taskman shorten https://go.dev
6. taskman list
```

### Chapter 24 solutions

#### Solution 24.1

```go
// Solution 24.1 — the mixed circuit: strings, loops, a function with
// a clear contract. Words longer than four letters are counted.
package main

import (
	"fmt"
	"strings"
)

func countLongWords(s string) int {
	n := 0
	for _, w := range strings.Fields(s) {
		if len(w) > 4 {
			n++
		}
	}
	return n
}

func main() {
	fmt.Println(countLongWords("the quick brown fox jumps over"))
}
```

Output:

```text
3
```

#### Solution 24.2

```go
// Solution 24.2 — a status report over structs, built with a map for
// counting and a fixed order slice for printing (maps are unordered;
// reports must not be).
package main

import "fmt"

type Status int

const (
	StatusPending Status = iota
	StatusActive
	StatusDone
)

type Task struct {
	ID     int
	Title  string
	Status Status
}

func main() {
	tasks := []Task{
		{1, "write", StatusDone},
		{2, "deploy", StatusPending},
		{3, "review", StatusPending},
		{4, "test", StatusActive},
	}
	counts := make(map[Status]int)
	for _, t := range tasks {
		counts[t.Status]++
	}
	names := []string{"pending", "active", "done"}
	for st := StatusPending; st <= StatusDone; st++ {
		fmt.Printf("%s: %d\n", names[st], counts[st])
	}
}
```

Output:

```text
pending: 2
active: 1
done: 1
```

#### Solution 24.3

```go
// Solution 24.3 (stretch) — mock-practical shape: a tiny inventory
// with prices in integer cents, a total computed by a function, and
// every value checked. Built in exam style: simple, correct, formatted.
package main

import "fmt"

func totalCents(prices map[string]int, items []string) (int, error) {
	total := 0
	for _, item := range items {
		price, ok := prices[item]
		if !ok {
			return 0, fmt.Errorf("unknown item %q", item)
		}
		total += price
	}
	return total, nil
}

func main() {
	prices := map[string]int{"coffee": 350, "sandwich": 725}
	total, err := totalCents(prices, []string{"coffee", "sandwich", "coffee"})
	fmt.Printf("total: %d cents, err: %v\n", total, err)
	_, err = totalCents(prices, []string{"tea"})
	fmt.Println("err:", err)
}
```

Output:

```text
total: 1425 cents, err: <nil>
err: unknown item "tea"
```


## Appendix B — Glossary

- **Backing array** — the array a slice descriptor points into; several slices may share one (S10).
- **Comma-ok idiom** — `v, ok := m[k]`: the only map read that distinguishes "absent" from "present with a zero value" (S12).
- **Conversion** — an explicit change of a value's type, written as a call: `int(f)`, `float64(n)` (S5).
- **Defer** — a call scheduled to run when the surrounding function returns; arguments evaluated at the defer statement; calls run LIFO (S9).
- **Descriptor (slice header)** — the (pointer, length, capacity) triple that **is** a slice value (S10).
- **Escape analysis** — the compiler's proof procedure deciding stack versus heap placement; read it with `go build -gcflags='-m'` (S16).
- **Exported** — capitalised first letter; visible outside the package (S2).
- **Full slice expression** — `xs[lo:hi:max]`: slices and caps capacity in one move (S11).
- **Guard clause** — an early check-and-return that keeps the happy path unindented (S7).
- **iota** — the position counter inside a `const` block, from 0 (S5).
- **Method set** — the methods callable on a value of a type; depends on the receiver choices and on whether the value is held as `T` or `*T` (S14).
- **Module** — a directory tree rooted at a `go.mod`; the unit of versioning (S3).
- **Nil slice / nil map** — the zero value of each: length 0, rangeable; slices accept append, maps panic on write (S10, S12).
- **Receiver** — the special first parameter of a method; value receivers copy, pointer receivers share (S14).
- **Rune** — an `int32` holding one Unicode code point; strings are bytes, ranging decodes runes (S6).
- **Variadic** — a trailing `...T` parameter collecting any number of arguments into a slice (S9).
- **Zero value** — the defined initial value of every type; the language's "no garbage" guarantee (S4).

## Appendix C — Cheat Sheet

**Declarations.** `x := v` (function scope, inferred) · `var x T` (zero value) · `var x T = v` · `const` for compile-time values · `iota` in const blocks for enums.

**Control.** `if init; cond { } else { }` · tagged `switch v { case a, b: }` (no fallthrough) · tagless `switch { case cond: }` · `for i := 0; i < n; i++` · `for cond` · `for i, v := range xs` · `for i := range n` (integers).

**Functions.** `func f(a int) (int, error)` — result first, error last · named results document short functions · `defer` for cleanup (args now, LIFO at return) · closures capture variables · `...T` variadic; spread with `xs...`.

**Slices.** len = elements · cap = room · `make([]T, len)` vs `make([]T, 0, cap)` · `append` ALWAYS reassigned · `xs[a:b]` shares · `xs[a:b:c]` caps · `copy`/`slices.Clone` for independence · range values are copies — mutate by index.

**Maps.** literal or `make` before writing · read missing = zero value · `v, ok := m[k]` for presence · `delete` safe on absent keys · iteration order random — sort keys for output · nil map: reads fine, writes panic.

**Structs & methods.** Keyed literals only · `==` iff all fields comparable · methods: mutators on `*T`, queries may be on `T`, consistent per type · `String() string` is picked up by `fmt` · constructors are plain `New` functions when zero values need help.

**Pointers.** `&x` address · `*p` dereference · nil checked, never dereferenced · find functions return `*T` or nil · `&slice[i]`, never `&` of the range variable.

**Formatting verbs.** `%v` value · `%+v` with field names · `%T` type · `%q` quoted · `%s %d %t` · `%.2f` float precision · `%%` literal percent. `go vet` checks verbs against arguments.

**Errors.** Check immediately · zero value beside a non-nil error · messages name the offending input · errors to stderr, results to stdout · exit codes 0 ok / 1 failed / 2 malformed.

## Appendix D — Command Reference

- `go run .` — compile the current package in a temp location and run it.
- `go build ./...` — compile everything in the module; `go build -o name .` keeps a binary.
- `go version` — print the toolchain version (first check on any machine).
- `gofmt -l .` — list files not in canonical format (gate: empty output). `gofmt -w file` rewrites in place; `go fmt ./...` formats a module.
- `go vet ./...` — run the standard static checks (gate: silence).
- `go mod init <path>` — create a module. `go mod tidy` — reconcile `go.mod` with actual imports.
- `go doc <pkg>` / `go doc <pkg>.<Name>` — read an API as its consumers see it.
- `go build -gcflags='-m' .` — print escape-analysis and inlining verdicts.
- `go list -f "{{.Imports}}" ./...` — show each package's imports (draw your dependency graph).
- `go env` — print toolchain environment (GOPATH, GOMODCACHE, GOOS/GOARCH).

## Appendix E — Troubleshooting Guide

Work the five-step method (Session 22): reproduce minimally; read the first message literally; localise (compiler position, or your topmost panic frame); fix one thing; re-run — including the neighbourhood.

- `"strings" imported and not used` / `declared and not used: x` — leftovers from an edit. Delete the import/variable or finish using it (S2).
- `cannot use 42 (untyped int constant) as string value` — no implicit conversions exist. For digits-as-text use `strconv.Itoa` (S5, S22-B2).
- `assignment mismatch: 2 variables but f returns 3 values` — receive every result; blank the unwanted ones with `_`, one per position (S8).
- `panic: assignment to entry in nil map` — the map was never made. Initialise with `make` or a literal, ideally inside a constructor (S12).
- `panic: runtime error: index out of range [5] with length 3` — the message hands you index and length; validate where the index is produced (S22-B3).
- `panic: runtime error: integer divide by zero` — guard the divisor; then re-run: a second panic may be queued behind it (S22-B4).
- `panic: runtime error: invalid memory address or nil pointer dereference` — a nil pointer was dereferenced. Which pointer can be nil here: a find result, an optional field? Check before use (S15).
- `import cycle not allowed` — two packages import each other. Move the shared concept into the lower-level package (S19).
- `package taskman/greet is not in std` / "no required module provides package" — the import path is wrong, or you are outside the module. Check `go.mod`'s module line and your directory (S3).
- Program prints `%!d(string=...)` — a `Printf` verb met the wrong argument type. `go vet` already knew (S6).
- Output order changes between runs — a map is being ranged into output. Sort the keys (S12, S17).
- "It compiled yesterday" — run the gates (S23) and read the first error; then check `go version` and your directory before suspecting the code.

**Sample README (shape).** Session 23's README for the reference project reads, in outline: purpose paragraph (task manager + link shortener in one CLI); build (`go build -o taskman .`); one example per command with its exact output; the file format (two record kinds, tab-separated fields, status as enum number, links in counter order); the counter rule stated in one sentence; known limits (single plain-text file, no concurrency, deterministic sequential codes by design). Write yours to the same shape; assessors follow it literally.

## Appendix F — What to Review If You Are Stuck

Keyed to the programme's evaluation outcomes. EO1 (language command) is GO101's home outcome; EO9 (professional workflow) is grounded here and developed in GO102.

- **EO1 — types and zero values feel shaky** → Sessions 4–5; redo Lab 4.1 (predict-then-run) and Exercises 5.2–5.3.
- **EO1 — strings surprise you (lengths, truncation)** → Session 6; redo Example 6.1 by hand, then Exercise 6.1.
- **EO1 — error handling feels like boilerplate you endure** → Sessions 7–8; rewrite one nested function with guard clauses (Lab 7.2) and re-read the `(value, error)` convention until the zero-value rule is automatic.
- **EO1 — slices behave "spookily"** → Sessions 10–11; draw descriptors for Lab 10.1 and replay Example 11.1, predicting each line before running.
- **EO1 — maps: presence, nil, ordering** → Session 12; redo the nil-map drill (Lab 12.2) and the deterministic-output drill (Lab 12.3).
- **EO1 — methods "do nothing"** → Session 14, Example 14.2; check the receiver before anything else. Then Session 15 for the pointer model and Session 16 for where values live.
- **EO1 — the project feels like disconnected pieces** → Sessions 17–21 in order; the store shapes (17) feed persistence (18) feed the layout (19) feed the two builds (20–21). Redo the guided labs as one continuous build.
- **EO9 — failures stop you cold** → Session 22; rebuild your error census and run B1–B4 cold, writing diagnoses before fixing.
- **EO9 — "finished" code that is not submittable** → Session 23; run all five gates on your project and do the literal-follow README test.
- **Exam anxiety, general** → Session 24: the timed circuit and mock practical, scored honestly, then this appendix again from the top with your three weakest rows.
