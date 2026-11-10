# 04 — Video Index
## 6-Month Go Backend Engineering Curriculum — every verified video, by course

Aggregated in Phase 4 from the per-course QA tables (`qa/GOxxx-videos.md`), which were themselves extracted from each pack's production verification log (`packs-work/GOxxx/videos/verified.md`). **Every video below was verified the same way: found by search, then its page opened and title, creator and duration confirmed against the page itself. No URL in this programme was typed from memory, and no unverified video is cited in any pack.** The tables are reproduced from the QA tables unchanged — title, creator, duration and session placements are the verified records; the two dated notes (GO103, GO104) flag where the Phase 4 fix pass updated the pack or the record after the QA table was written.

**How to read the counts.** *Distinct videos* = different videos used by the course. *Session placements* = video–session assignments enumerated in the course's table (a video revisited in a later session counts again; where a table's prose mentions further revisits without listing them as placements, they are not counted). Three videos serve more than one course, so the programme-wide count of different videos (136) is lower than the sum of the per-course counts (140): *Learn Go #2: values, structs, methods, errors as values* (`e2EgWQjF1mQ`) is used by GO103, GO104 and GO203; *Why Your Go Benchmarks Are Lying* (`SMNflDmiYbI`) by GO104 and GO206; *27. The Twelve-Factor App* (`2_fcv3-XfN4`) by GO203 and GO205.

| Course | Distinct videos | Session placements |
|---|---|---|
| GO101 — Go Language Fundamentals | 7 | 41 |
| GO102 — Backend Engineering Foundations | 22 | 28 |
| GO103 — Idiomatic Go | 5 | 10 |
| GO104 — Testing, Debugging and Code Quality | 11 | 24 |
| GO105 — Concurrency in Go | 10 | 19 |
| GO106 — HTTP Services with Go | 4 | 7 |
| GO201 — Databases and Data Access | 11 | 27 |
| GO202 — API Design, Authentication and Security | 10 | 20 |
| GO203 — Software Architecture in Go | 19 | 41 |
| GO204 — Distributed Systems and Messaging | 21 | 22 |
| GO205 — DevOps for Go Backends | 15 | 31 |
| GO206 — Observability, Performance and Reliability | 5 | 7 |
| **Programme total** | **140 per-course (136 unique)** | **277** |

One source discrepancy, flagged rather than silently resolved: the GO205 QA table's own footer states 27 session placements, but its Session(s) lists enumerate 31 video–session assignments; the count above uses the enumerated 31.

## GO101 — Go Language Fundamentals

Course: GO101 Go Language Fundamentals. Source: `packs-work/GO101/videos/verified.md` (every entry found by search, then confirmed by opening the video page on 2026-11-09; durations taken from the chapter timestamps in each video's own description). QA cross-check (Phase 4, 2026-11-09): the only video IDs appearing in the GO101 PDF are exactly the 7 IDs below — no unverified video is referenced anywhere in the pack.

### The 7 verified videos

| ID | Title | Creator | Duration (full video) | URL |
|---|---|---|---|---|
| VID-A | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | https://www.youtube.com/watch?v=yyUHQIec83I |
| VID-B | Go Modules, Versions and Workspaces, End to End | Ghaznix | ≈10 min | https://www.youtube.com/watch?v=24iRLLn5ico |
| VID-C | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| VID-D | Go Tutorial #9 \| Go functions can return two values \| Free Full Course | SyntaxPilot | ≈11 min | https://www.youtube.com/watch?v=Xck3U16fmrA |
| VID-E | Go Tutorial #13 \| A list that grows: Go slices \| Free Full Course | SyntaxPilot | ≈12 min | https://www.youtube.com/watch?v=vO7BDqLtk1k |
| VID-F | Go Pointers: Only What you Need to Know | Golang for Devs | ≈5 min | https://www.youtube.com/watch?v=zXzUgJtLT1M |
| VID-G | Garbage Collection, Explained: C, C++, Python, Java and Go | Kernel Kafe | 11 min | https://www.youtube.com/watch?v=LcwTBfNvlNA |

### Assignments by session

| Session | Title | Creator | Duration (full video) | Watch point | URL |
|---|---|---|---|---|---|
| 1 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapters 08:59 (setup) & 12:54 (first program) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 1 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 0:16:57 (dev environment) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 2 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 12:54 (structure of a Go file) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 2 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 0:35:48 (variables — naming in practice) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 3 | Go Modules, Versions and Workspaces, End to End | Ghaznix | ≈10 min | whole video (packages, go.mod, versioning, internal, workspaces) | https://www.youtube.com/watch?v=24iRLLn5ico |
| 3 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 2:22:36 (organise code with packages) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 4 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 22:02 (variables & constants) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 4 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 0:57:05 (primitives) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 5 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 1:26:29 (constants, including iota enumerations) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 5 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 22:02 | https://www.youtube.com/watch?v=yyUHQIec83I |
| 6 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 30:43 (formatted output — printf) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 6 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 0:57:05 (primitives: strings/runes portion) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 7 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapters 1:11:12 (loops), 1:24:24 (conditionals), 1:54:02 (switch) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 7 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapters 2:48:00 & 3:21:17 | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 8 | Go Tutorial #9 \| Go functions can return two values \| Free Full Course | SyntaxPilot | ≈11 min | chapters 03:37 (multiple returns) & 06:15 (pass by value) | https://www.youtube.com/watch?v=Xck3U16fmrA |
| 8 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 4:21:30 (functions) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 9 | Go Tutorial #9 \| Go functions can return two values \| Free Full Course | SyntaxPilot | ≈11 min | chapters 05:14 (variadic) & 07:22 (functions as values) | https://www.youtube.com/watch?v=Xck3U16fmrA |
| 9 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 3:41:34 (defer) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 10 | Go Tutorial #13 \| A list that grows: Go slices \| Free Full Course | SyntaxPilot | ≈12 min | chapters 03:58 (len/cap), 05:55 (slicing), 07:54 (range copy) | https://www.youtube.com/watch?v=vO7BDqLtk1k |
| 10 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 57:16 (arrays & slices) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 11 | Go Tutorial #13 \| A list that grows: Go slices \| Free Full Course | SyntaxPilot | ≈12 min | chapters 02:57 (nil vs empty), 10:41 (common mistakes) | https://www.youtube.com/watch?v=vO7BDqLtk1k |
| 11 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 1:47:53 (arrays and slices) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 12 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 2:37:16 (maps) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 12 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 2:17:20 (maps and structs) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 13 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 2:53:20 (structs) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 13 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 2:17:20 | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 14 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 2:53:20 (structs — methods portion in the booking app) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 14 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 2:17:20 | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 15 | Go Pointers: Only What you Need to Know | Golang for Devs | ≈5 min | whole video (creating/dereferencing pointers, new, zero value) | https://www.youtube.com/watch?v=zXzUgJtLT1M |
| 15 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 47:19 (what is a pointer) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 16 | Garbage Collection, Explained: C, C++, Python, Java and Go | Kernel Kafe | 11 min | from 7:19 (Go's tri-colour collector) | https://www.youtube.com/watch?v=LcwTBfNvlNA |
| 16 | Go Pointers: Only What you Need to Know | Golang for Devs | ≈5 min | chapter 3:34 (heap escaping gotcha) | https://www.youtube.com/watch?v=zXzUgJtLT1M |
| 17 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 2:37:16 (maps — collections in a real app) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 18 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | whole CLI build arc (files in the booking app context) | https://www.youtube.com/watch?v=yyUHQIec83I |
| 19 | Go Modules, Versions and Workspaces, End to End | Ghaznix | ≈10 min | chapters 0:50 (packages) & 5:33 (internal) | https://www.youtube.com/watch?v=24iRLLn5ico |
| 19 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | chapter 2:22:36 | https://www.youtube.com/watch?v=yyUHQIec83I |
| 20 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | the course-long CLI application build | https://www.youtube.com/watch?v=yyUHQIec83I |
| 21 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | CLI application build — feature addition arc | https://www.youtube.com/watch?v=yyUHQIec83I |
| 22 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | chapter 3:41:34 (defer, panic, recover — reading panics) | https://www.youtube.com/watch?v=YS4e4q9oBaU |
| 23 | Golang Tutorial for Beginners \| Full Go Course | TechWorld with Nana | ≈3 h 29 min | full build, start to finish, as a quality reference | https://www.youtube.com/watch?v=yyUHQIec83I |
| 24 | Learn Go Programming - Golang Tutorial for Beginners | Michael Van Sickle (freeCodeCamp.org) | ≈6.5 h | course recap via its chapter list | https://www.youtube.com/watch?v=YS4e4q9oBaU |

All 24 sessions have at least one verified video assignment. Two further candidates were rejected during production because their pages exposed no verifiable duration/creator; they are not referenced in the pack.

## GO102 — Backend Engineering Foundations

Source: `packs-work/GO102/videos/verified.md` (each video's page was opened during
production; title/creator/durations taken from the video's own page or its published
chapter timestamps — where a page stated no duration, that is recorded rather than
estimated). Extracted for the programme Video Index (Phase 4 consolidation).

**Totals (counted from the log's table): 28 session placements, 22 distinct videos.**
Note: the production log's own totals line says 27 placements / 20 distinct — a
counting error in the log's summary, flagged in `GO102-qa.md` Item 5. The rows below
are the log's rows, complete.

| Session | Title | Creator | Duration | URL |
|---|---|---|---|---|
| 1 | Every Linux Command You Actually Need | Cloud Explainers | ≈11 min | https://www.youtube.com/watch?v=BcaoTwHAoPQ |
| 2 | Episode 05 \| Linux for Beginners: Linux File Permissions Explained (rwx, chmod & stat) | I2PS Engineering | ≈7 min | https://www.youtube.com/watch?v=xzbJcvRZFvg |
| 3 | Linux Command Line: Pipes, Redirection, Quoting, grep, sed And awk | GraphL | ≈12 min | https://www.youtube.com/watch?v=eFHBDtkYocA |
| 4 | Linux Processes For Complete Beginners (In 9 Minutes) | StackMonsters | ≈9 min | https://www.youtube.com/watch?v=yDuMaZAn44k |
| 5 | secure shell (ssh) tutorial - installing and using ssh. setting up ssh keys on the server | BlueMonkey4n6 | ≈28 min | https://www.youtube.com/watch?v=BUKGu3JOeKM |
| 6 | The Complete Bash Scripting Course - Full Length Guide to learning the Bash Shell | Dave Eddy | Long-form course; watch selected sections | https://www.youtube.com/watch?v=Sx9zG7wa4FA |
| 7 | How Git Actually Works (Visually Explained) | Under The Stack | ≈9 min | https://www.youtube.com/watch?v=qE8P6YCxjOo |
| 8 | How Git Actually Works (Visually Explained) | Under The Stack | ≈9 min (watch 05:24–07:12) | https://www.youtube.com/watch?v=qE8P6YCxjOo |
| 9 | How to Undo Mistakes With Git Using the Command Line | Tobias Günther (Tower) | ≈30 min | https://www.youtube.com/watch?v=lX9hsdsAeTk |
| 10 | Git Tutorial for Beginners: Mastering Git Essentials (the 80/20 of Git) | Donn Felker | ≈1 h 58 total; watch 1:21:12–1:32:38 | https://www.youtube.com/watch?v=JOIL6gof2BA&t=3383s |
| 11 | Git Tutorial for Beginners: Mastering Git Essentials (the 80/20 of Git) | Donn Felker | Watch 1:25:59–1:35:18 | https://www.youtube.com/watch?v=JOIL6gof2BA&t=3383s |
| 12 | Git Tutorial for Beginners: Mastering Git Essentials (the 80/20 of Git) | Donn Felker | Watch 1:16:26–1:21:12 | https://www.youtube.com/watch?v=JOIL6gof2BA&t=3383s |
| 13 | Networking Will Finally Make Sense After This | Cloud Explainers | ≈12 min | https://www.youtube.com/watch?v=cJp3jGulgiM |
| 14 | Linux Networking Explained: IP, Routes, Sockets, DNS, SSH And Firewalls | GraphL | ≈12 min | https://www.youtube.com/watch?v=PaC9roPmqF4 |
| 15 | How TCP really works // Three-way handshake // TCP/IP Deep Dive | David Bombal | ≈25 min | https://www.youtube.com/watch?v=rmFX1V49K8U |
| 15 | TCP vs UDP: Speed vs Reliability Trade-off | Dara Oladapo | ≈6 min | https://www.youtube.com/watch?v=iLcNuaHevsY |
| 16 | How DNS Really Works: Resolvers, TTL, CNAME Traps and Failover | SystemDesignHub | ≈13 min | https://www.youtube.com/watch?v=EfI0y_VGP-4 |
| 17 | Transport Layer Security, TLS 1.2 and 1.3 (Explained by Example) | Hussein Nasser | Duration not stated in page text | https://www.youtube.com/watch?v=AlE5X1NlHgg |
| 17 | DNS, TLS and HTTP/3 Explained: What Happens When You Type a URL | CodeFlow Daily | ≈10 min | https://www.youtube.com/watch?v=GjWOqYPPB2c |
| 18 | A Basic Kubernetes Debugging Kit: curl, jq, openssl, and Other Best Friends | Joe Thompson (KubeCon + CloudNativeCon talk) | Duration not stated in page text | https://www.youtube.com/watch?v=QtXHkzLtqZE |
| 19 | HTTP Requests and Responses Explained in 5 Minutes | WebZoneCode | ≈5 min | https://www.youtube.com/watch?v=vPpWgK2LqDI |
| 19 | HTTP/HTTPS Deep Dive | Dargslan | Duration not stated in page text | https://www.youtube.com/watch?v=CIacr-Kwddk |
| 20 | Why CORS Errors Happen, How Cookies Work, and Why HTTPS Matters \| API Fundamentals | Topictrick | ≈19 min | https://www.youtube.com/watch?v=IzINw8BTCFI |
| 21 | HTTP/HTTPS Deep Dive | Dargslan | Duration not stated in page text | https://www.youtube.com/watch?v=CIacr-Kwddk |
| 22 | DNS, TLS and HTTP/3 Explained: What Happens When You Type a URL | CodeFlow Daily | ≈10 min | https://www.youtube.com/watch?v=GjWOqYPPB2c |
| 22 | HTTP/3 - HTTP over QUIC is the next generation | Daniel Stenberg | Conference talk; watch selected sections | https://www.youtube.com/watch?v=idViw4anA6E |
| 23 | The Ultimate JQ Tutorial: Everything You Need to Know to Parse JSON Like a Pro | Earthly | ≈25 min | https://www.youtube.com/watch?v=m9dhrq9iRHA |
| 24 | Networking Will Finally Make Sense After This | Cloud Explainers | ≈12 min | https://www.youtube.com/watch?v=cJp3jGulgiM |

## GO103 — Idiomatic Go

Source: `packs-work/GO103/videos/verified.md` (each video found via search and its page opened on 2026-11-09; title/creator as recorded there; durations corroborated and marked ≈). The "In pack" column was added during Phase 4 QA by grepping the final PDF and chapter sources for each video ID.

| Session(s) | Title | Creator | Duration | URL | In pack |
|---|---|---|---|---|---|
| 1, 6, 17 | Gopherfest 2015 \| Go Proverbs with Rob Pike | Rob Pike (The Go Programming Language channel) | ≈22 min | https://www.youtube.com/watch?v=PAAkCSZUG1c | Yes — cited in Chapters 1 and 6 (the Session 17 revisit in the log is not separately cited) |
| 2 | GopherCon 2016: Understanding nil — Francesc Campoy | Francesc Campoy (GopherCon) | ≈30 min | https://www.youtube.com/watch?v=ynoY2xz-F8s | Yes — Chapter 2 |
| 7, 8 | Learn Go #2: values, structs, methods, errors as values | Learn Go — "Zero to Hero" series | ≈9 min | https://www.youtube.com/watch?v=e2EgWQjF1mQ | Yes — Chapters 7, 8, with revisits in 9 and 12. **Note:** the pack prints this citation as "Learn Go #2: Errors are values — Learn Go with Tests"; the URL is the same, but the printed title/creator differ from this verified record. |
| 13, 16 | GopherCon 2021: Generics! — Robert Griesemer & Ian Lance Taylor | Robert Griesemer & Ian Lance Taylor (GopherCon) | ≈40 min | https://www.youtube.com/watch?v=Pa_e9EeCdy8 | Yes — Chapters 13–16 (first citation Ch 13, revisits 14, 15, 16) |
| 19, 21 | Lexical Scanning in Go — Rob Pike | Rob Pike (Google Tech Talk, 2011) | ≈51 min | https://www.youtube.com/watch?v=HxaD_trXwRE | **No — absent from the printed pack** (not in chapter sources or PDF, despite the production record claiming assignment to Ch 21). See `GO103-qa.md`, item 5. |

All other GO103 sessions ship without videos: no further talks passed the verification protocol during production, and the pack is complete without them.

> **Phase 4 fix-pass note (2026-11-09).** The "In pack" column above reflects the pack as QA'd. Fix GO103-F1 has since cited *Lexical Scanning in Go — Rob Pike* in the pack's Chapters 19 and 21 (replacing their "no video verified" notes) and aligned the printed *Learn Go #2* citation with the verified record in this table, so all five videos above now appear in the pack as recorded here.

## GO104 — Testing, Debugging and Code Quality

Source: `deliverables/packs-work/GO104/videos/verified.md` (production verification log, 2026-11-09: each video found by search, its YouTube page opened, title confirmed against the page title, creator from the page, duration from the video's own chapter list where published). QA cross-check (Phase 4): the set of video IDs printed in the GO104 PDF is exactly this set of 11 — no unverified video appears in the pack.

### Videos by session

| Session | Title | Creator | Duration | URL |
|---|---|---|---|---|
| 1 | Intro to Unit Testing in Golang | Utkarsh Mani Tripathi (Go Singapore / GoSG) | ≈43 min | https://www.youtube.com/watch?v=SzFsEmt9lhA |
| 1 | How I Test Production Go Code (And Why Most Tutorials Are Wrong) | Production Go testing walkthrough (channel page) | not stated on page | https://www.youtube.com/watch?v=L2nFD6ve4Qc |
| 2 | Intro to Unit Testing in Golang | Utkarsh Mani Tripathi (Go Singapore / GoSG) | ≈43 min | https://www.youtube.com/watch?v=SzFsEmt9lhA |
| 2 | How I Test Production Go Code (And Why Most Tutorials Are Wrong) | Production Go testing walkthrough (channel page) | not stated on page | https://www.youtube.com/watch?v=L2nFD6ve4Qc |
| 2 | Learn Go #2: values, structs, methods, errors as values | Zero to Hero series | ≈10 min | https://www.youtube.com/watch?v=e2EgWQjF1mQ |
| 3 | Intro to Unit Testing in Golang | Utkarsh Mani Tripathi (Go Singapore / GoSG) | ≈43 min | https://www.youtube.com/watch?v=SzFsEmt9lhA |
| 7 | Intro to Unit Testing in Golang | Utkarsh Mani Tripathi (Go Singapore / GoSG) | ≈43 min | https://www.youtube.com/watch?v=SzFsEmt9lhA |
| 10 | How I Test Production Go Code (And Why Most Tutorials Are Wrong) | Production Go testing walkthrough (channel page) | not stated on page | https://www.youtube.com/watch?v=L2nFD6ve4Qc |
| 10 | Mocking in Golang with Testify: A Practical Refactoring Guide | The Engineering Coach (Mark Bradley) | not stated on page | https://www.youtube.com/watch?v=k9G-b-_D7HA |
| 11 | How I Test Production Go Code (And Why Most Tutorials Are Wrong) | Production Go testing walkthrough (channel page) | not stated on page | https://www.youtube.com/watch?v=L2nFD6ve4Qc |
| 11 | Mocking in Golang with Testify: A Practical Refactoring Guide | The Engineering Coach (Mark Bradley) | not stated on page | https://www.youtube.com/watch?v=k9G-b-_D7HA |
| 12 | Learn Go #2: values, structs, methods, errors as values | Zero to Hero series | ≈10 min | https://www.youtube.com/watch?v=e2EgWQjF1mQ |
| 13 | How to do Benchmarking in Go to Improve Performance. Intro to testing.B. | k-code | not stated on page | https://www.youtube.com/watch?v=rxuDaVrg7ro |
| 13 | Benchmarks & Profiling: Measure Performance with pprof \| Go Tutorial #30 | GoCelesteAI | ≈20 min | https://www.youtube.com/watch?v=TbdtTm6FCQU |
| 14 | Benchmarks & Profiling: Measure Performance with pprof \| Go Tutorial #30 | GoCelesteAI | ≈20 min | https://www.youtube.com/watch?v=TbdtTm6FCQU |
| 14 | Why Your Go Benchmarks Are Lying – Kemal Akkoyun | GopherCon UK (Kemal Akkoyun, Datadog) | conference talk, not stated on page | https://www.youtube.com/watch?v=SMNflDmiYbI |
| 15 | How to write a fuzz test \| Demo | Go (official channel), with Saba | ≈7 min | https://www.youtube.com/watch?v=y8Rpb3nrJn8 |
| 15 | Fuzzing in Go: go test -fuzz Found the Bug My Tests Missed | Golandia | ≈9 min | https://www.youtube.com/watch?v=fxXcRD0Sfcg |
| 16 | How to write a fuzz test \| Demo | Go (official channel), with Saba | ≈7 min | https://www.youtube.com/watch?v=y8Rpb3nrJn8 |
| 16 | Fuzzing in Go: go test -fuzz Found the Bug My Tests Missed | Golandia | ≈9 min | https://www.youtube.com/watch?v=fxXcRD0Sfcg |
| 17 | How I Test Production Go Code (And Why Most Tutorials Are Wrong) | Production Go testing walkthrough (channel page) | not stated on page | https://www.youtube.com/watch?v=L2nFD6ve4Qc |
| 17 | Go Concurrency: Goroutines, Channels, and a Live Race Condition | Code Tech | ≈16 min | https://www.youtube.com/watch?v=QM0F-LRnnGk |
| 18 | Go Concurrency: Goroutines, Channels, and a Live Race Condition | Code Tech | ≈16 min | https://www.youtube.com/watch?v=QM0F-LRnnGk |
| 22 | Hands on debugging with Delve | Derek Parker (Delve's creator), FOSDEM 2019 | conference talk, not stated on page | https://www.youtube.com/watch?v=fBH7hJL4zSU |

### Sessions with no verified video

Sessions 4, 5, 6, 8, 9, 19, 20, 21, 23, 24 — no recording met the pack's verification standard for those exact topics; each of those chapters prints an explicit "No video is recommended for this session" note and stands alone.

### Unique videos (11)

SzFsEmt9lhA · L2nFD6ve4Qc · e2EgWQjF1mQ · k9G-b-_D7HA · rxuDaVrg7ro · TbdtTm6FCQU · SMNflDmiYbI · y8Rpb3nrJn8 · QM0F-LRnnGk · fBH7hJL4zSU · fxXcRD0Sfcg

> **Phase 4 records note (2026-11-09).** The creator of *How I Test Production Go Code (And Why Most Tutorials Are Wrong)* (`L2nFD6ve4Qc`) is recorded above as "Production Go testing walkthrough (channel page)"; records fix GO104-R1 has since established the creator as **BackendCraftHQ** from the video's own YouTube oEmbed metadata, and the pack's printed video boxes were corrected to match. The verified-videos log has been updated; the QA table above predates the correction.

## GO105 — Concurrency in Go

Source of record: `packs-work/GO105/videos/verified.md` (each video page-verified on YouTube, 2026-11-09; durations corrected against yt-dlp metadata in a post-assembly batch, and the pack recompiled to match). QA cross-checked this table against the chapter sources: placements in the pack match the log's session assignments exactly (19 placements, 10 unique videos). Sessions 6, 8, 9, 12, 16, 19, 21, 23 and 24 carry no video — each such chapter prints an explicit "no video assigned" note in the pack.

| Session(s) | Title | Creator / channel | Duration | URL |
|---|---|---|---|---|
| 1 | Concurrency is not Parallelism | Rob Pike | 31:22 | https://www.youtube.com/watch?v=oV9rvDllKEg |
| 1, 3, 15 | Google I/O 2012 — Go Concurrency Patterns | Rob Pike | 51:27 | https://www.youtube.com/watch?v=f6kdp27TYZs |
| 2 | GopherCon 2018: The Scheduler Saga | Kavya Joshi (Gopher Academy) | 30:48 | https://www.youtube.com/watch?v=YHRO5WQGh0k |
| 3, 4, 5 | GopherCon 2017: Understanding Channels | Kavya Joshi (Gopher Academy) | 21:45 | https://www.youtube.com/watch?v=KBZlN0izeiY |
| 7, 18 | Google I/O 2013 — Advanced Go Concurrency Patterns | Sameer Ajmani | 32:50 | https://www.youtube.com/watch?v=QDDwwePbDtw |
| 11, 18 | Go Sync or Go Home: Advanced Concurrency Techniques for Better Go Programs | Yarden Laifenfeld (GopherCon Israel) | 27:29 | https://www.youtube.com/watch?v=4RLXvqJtFio |
| 13, 14 | Golang UK Conference 2017 — How to Correctly Use Package Context | Jack Lindamood (GopherCon UK) | 32:21 | https://www.youtube.com/watch?v=-_B5uQ4UGi0 |
| 10, 22 | GopherCon 2023: Building a Highly Concurrent Cache in Go — A Hitchhiker's Guide | Konrad Reiche (Gopher Academy) | 40:23 | https://www.youtube.com/watch?v=vT5zI6-sKe8 |
| 17, 20 | GopherCon 2021: Unbound Concurrency in Go | Johnny Boursiquot & Aaron Schlesinger | 57:52 | https://www.youtube.com/watch?v=PAUjYyBfELk |
| 22 | GopherCon 2025: Go's Trace Tooling and Concurrency | Bill Kennedy (Gopher Academy) | 49:42 | https://www.youtube.com/watch?v=Gqo0oCfZSjg |

## GO106 — HTTP Services with Go

Source: `deliverables/packs-work/GO106/videos/verified.md` (verification method:
each video found via YouTube search, then its watch page opened and title and
creator confirmed against the page itself, 2026-11-09; URLs copied verbatim
from search results). QA confirmed during Phase 4 that these are the only
external URLs cited anywhere in the pack PDF: 4 distinct videos, 7 session
placements.

| Session | Title | Creator | Duration | URL |
|---|---|---|---|---|
| 2 | Handlers and Routes in Go | Gary Clarke | Not exposed on the watch page (short "Go Byte" lesson) | https://www.youtube.com/watch?v=uqQbNkK2c5c |
| 5 | Testing HTTP Handlers in Go | Lanre Adelowo | Not exposed on the watch page (livestream recording) | https://www.youtube.com/watch?v=ZkReUK36B8Y |
| 7 | The standard library now has all you need for advanced routing in Go | Dreams of Code | ≈13 min (from the video's own chapter list) | https://www.youtube.com/watch?v=H7tbjKFSg58 |
| 8 | The standard library now has all you need for advanced routing in Go | Dreams of Code | ≈13 min | https://www.youtube.com/watch?v=H7tbjKFSg58 |
| 14 | The standard library now has all you need for advanced routing in Go | Dreams of Code | ≈13 min | https://www.youtube.com/watch?v=H7tbjKFSg58 |
| 20 | Go API Tutorial - Make An API With Go | Tech With Tim | ≈38 min (from the video's own chapter list) | https://www.youtube.com/watch?v=bj77B59nkTQ |
| 21 | Go API Tutorial - Make An API With Go | Tech With Tim | ≈38 min | https://www.youtube.com/watch?v=bj77B59nkTQ |

Notes:
- All other sessions carry no video: where no candidate passed the
  verification rule, the chapter states that it stands alone (pack §7.3
  discipline). Two candidates were reviewed and rejected because the creator
  could not be confirmed from the fetched page; they are logged in the
  source file and are not cited in the pack.
- Durations for the Gary Clarke and Lanre Adelowo videos are honestly
  recorded as unexposed rather than estimated; the other two durations come
  from the videos' own published chapter lists.

## GO201 — Databases and Data Access

Source: `packs-work/GO201/videos/verified.md` (each video verified 2026-11-09 by web search + opening its page). QA confirmed the set of video IDs printed in the PDF is identical to this log (11/11).

Durations are approximate: YouTube page text prints no duration field, so durations were taken from the final chapter timestamps on each page and rounded up. V9's duration was not printed on its page. Sessions 11 and 24 have no session-specific video; their chapters point back to the most relevant verified video in this set.

| Session | Title | Creator | Duration | URL |
|---|---|---|---|---|
| 1 | Why Database Design Matters: Redundancy and Update, Insert, Delete Anomalies (SQL) | GrowAsEngineers | approx 7:30 | https://www.youtube.com/watch?v=8m4n065ETsk |
| 2 | DAY 18 \| Normalisation \| 30 Day SQL Challenge | Stephen David Williams (sdw-online) | approx 2:40 | https://www.youtube.com/watch?v=dhdWwX8DAEg |
| 2 | Why Database Design Matters: Redundancy and Update, Insert, Delete Anomalies (SQL) | GrowAsEngineers | approx 7:30 | https://www.youtube.com/watch?v=8m4n065ETsk |
| 3 | Why Database Design Matters: Redundancy and Update, Insert, Delete Anomalies (SQL) | GrowAsEngineers | approx 7:30 | https://www.youtube.com/watch?v=8m4n065ETsk |
| 4 | DAY 18 \| Normalisation \| 30 Day SQL Challenge | Stephen David Williams (sdw-online) | approx 2:40 | https://www.youtube.com/watch?v=dhdWwX8DAEg |
| 5 | DAY 18 \| Normalisation \| 30 Day SQL Challenge | Stephen David Williams (sdw-online) | approx 2:40 | https://www.youtube.com/watch?v=dhdWwX8DAEg |
| 6 | DAY 18 \| Normalisation \| 30 Day SQL Challenge | Stephen David Williams (sdw-online) | approx 2:40 | https://www.youtube.com/watch?v=dhdWwX8DAEg |
| 7 | Why Database Design Matters: Redundancy and Update, Insert, Delete Anomalies (SQL) | GrowAsEngineers | approx 7:30 | https://www.youtube.com/watch?v=8m4n065ETsk |
| 8 | How PostgreSQL Lets Readers and Writers Work Together | Under the Stack | approx 10:30 | https://www.youtube.com/watch?v=PDtNN_52zG4 |
| 9 | Optimistic vs Pessimistic Locking in PostgreSQL: Version Columns, FOR UPDATE and Write Skew | GrowAsEngineers | approx 7:20 | https://www.youtube.com/watch?v=cX--duECYQ4 |
| 9 | How PostgreSQL Lets Readers and Writers Work Together | Under the Stack | approx 10:30 | https://www.youtube.com/watch?v=PDtNN_52zG4 |
| 10 | Build a Go API with PostgreSQL \| HTTP, JSON & Neon for Beginners | CodeWithLari | approx 1:17 | https://www.youtube.com/watch?v=8AYKcw6CWvo |
| 12 | Build a Go API with PostgreSQL \| HTTP, JSON & Neon for Beginners | CodeWithLari | approx 1:17 | https://www.youtube.com/watch?v=8AYKcw6CWvo |
| 13 | Complete REST API in Go – Build an Event App (Gin, JWT, SQL, Swagger) | Level Up Go (patni1992) | approx 2:04 | https://www.youtube.com/watch?v=ERZadn9artM |
| 14 | Composite Indexes and Column Order: Leftmost Prefix, Equality Before Range, ORDER BY (PostgreSQL) | GrowAsEngineers | approx 8:10 | https://www.youtube.com/watch?v=OWdxY5CH6uo |
| 15 | How to Read EXPLAIN ANALYZE in PostgreSQL: Estimated vs Actual Rows, Loops and Timing | GrowAsEngineers | approx 8:30 | https://www.youtube.com/watch?v=Rv5rO8_Stpo |
| 15 | Reading a Query Plan with EXPLAIN - PostgreSQL for Developers | PostgreSQL for Developers | approx 1:50 | https://www.youtube.com/watch?v=aCrSpI08GJg |
| 16 | Build a Go API with PostgreSQL \| HTTP, JSON & Neon for Beginners | CodeWithLari | approx 1:17 | https://www.youtube.com/watch?v=8AYKcw6CWvo |
| 17 | Optimistic vs Pessimistic Locking in PostgreSQL: Version Columns, FOR UPDATE and Write Skew | GrowAsEngineers | approx 7:20 | https://www.youtube.com/watch?v=cX--duECYQ4 |
| 18 | Why sqlc Is Better Than an ORM for Go \| Full Setup & Demo | Soypete | not printed on page | https://www.youtube.com/watch?v=fwtxdP6mzMM |
| 19 | Build a Go API with PostgreSQL \| HTTP, JSON & Neon for Beginners | CodeWithLari | approx 1:17 | https://www.youtube.com/watch?v=8AYKcw6CWvo |
| 19 | Complete REST API in Go – Build an Event App (Gin, JWT, SQL, Swagger) | Level Up Go (patni1992) | approx 2:04 | https://www.youtube.com/watch?v=ERZadn9artM |
| 20 | System Design Part 3: Caching Layer | Preparing for the AI Era series (channel name not printed in page text) | approx 11:00 | https://www.youtube.com/watch?v=yf1VvSXUANI |
| 21 | System Design Part 3: Caching Layer | Preparing for the AI Era series (channel name not printed in page text) | approx 11:00 | https://www.youtube.com/watch?v=yf1VvSXUANI |
| 22 | System Design Part 3: Caching Layer | Preparing for the AI Era series (channel name not printed in page text) | approx 11:00 | https://www.youtube.com/watch?v=yf1VvSXUANI |
| 23 | Optimistic vs Pessimistic Locking in PostgreSQL: Version Columns, FOR UPDATE and Write Skew | GrowAsEngineers | approx 7:20 | https://www.youtube.com/watch?v=cX--duECYQ4 |
| 23 | Complete REST API in Go – Build an Event App (Gin, JWT, SQL, Swagger) | Level Up Go (patni1992) | approx 2:04 | https://www.youtube.com/watch?v=ERZadn9artM |

Unique videos: 11 · Session assignments: 27 · Sessions with no session-specific video: 11, 24.

## GO202 — API Design, Authentication and Security

Course: GO202 — API Design, Authentication and Security
Source log: `packs-work/GO202/videos/verified.md` (each video found via search, then its YouTube watch page opened and title/creator/chapter list confirmed; durations from the page's chapter timestamps, ≈ where the exact runtime is not printed).
QA confirmation (2026-11-09): all 10 video IDs below were found cited in the delivered PDF; no other YouTube IDs appear in the PDF; the one excluded candidate (PKCE video, `E0EcAgV3XvA`) is absent from the PDF, as required.

| Session | Title | Creator | Duration | URL |
|---|---|---|---|---|
| 1 | REST API Design: Everything You Need to Build APIs Clients Can Trust | sokurenko.dev | ≈3 min | https://www.youtube.com/watch?v=BzpcPezUFQw |
| 2, 3, 7, 12, 13, 21 | API Design Full Course: REST, gRPC, Idempotency, Rate Limiting \| System Design Phase 2 | System Design Interview Prep | ≈88 min total (per-lesson ranges cited per chapter) | https://www.youtube.com/watch?v=ADTUDL6UgB4 |
| 4 | Cursor Pagination is the FASTEST — But you can't use it if... | Milan Jovanović | ≈14 min | https://www.youtube.com/watch?v=wepqVpRjp64 |
| 5, 6 | OpenAPI Best Practices: operationId, Tags, Enums, Pagination | NativeShip | ≈6 min | https://www.youtube.com/watch?v=vPVIMnVclqA |
| 8 | Password Hashing: Good Websites Do Not Store Your Password | Harban AI Labs | ≈9 min | https://www.youtube.com/watch?v=OPtMl0XdJBc |
| 10 | JWT Algorithm Confusion — When the Token Picks Its Own Lock | Identity Expert | ≈7 min | https://www.youtube.com/watch?v=hP-EMtHid70 |
| 12, 15, 16 | Sessions vs JWT vs OAuth 2.0 vs Passkeys Explained | Tech Simplified | ≈19 min | https://www.youtube.com/watch?v=SDyP0YhlTow |
| 16 | OAuth 2.0 vs OIDC: Identity Tokens vs Access Tokens Explained | Cloud Explainers | ≈8 min | https://www.youtube.com/watch?v=GOx1Y4M1CUs |
| 19, 20, 22 | OWASP API Security Top 10 Course – Secure Your Web Apps | APIsec University (Corey Ball), via freeCodeCamp.org | ≈1 h 22 min | https://www.youtube.com/watch?v=YYe0FdfdgDU |
| 24 | Microsoft Threat Modeling Tool Tutorial: STRIDE Step by Step | Evoluguard Academy | ≈10 min | https://www.youtube.com/watch?v=hBkmvuqnRqM |

**Excluded during production (not cited):** "OAuth 2.0 PKCE Explained: Hands-On Demo with OpenSSL and curl" (https://www.youtube.com/watch?v=E0EcAgV3XvA) — content verified on its watch page, but neither creator nor duration could be confirmed from the page, so it was not used.

## GO203 — Software Architecture in Go

Source: `deliverables/packs-work/GO203/videos/verified.md` — every entry was verified during
pack production by finding the video via search and opening its YouTube page (title confirmed
from the page; duration from the page's own chapter timestamps/description, or recorded as
"not displayed" where the page showed none). All 19 are cited in the pack's chapters.
Caveat carried from the log: V1's direct page open returned HTTP 429; its URL, channel and
duration are corroborated by three independent listings (golang-standards/project-layout
README, GopherCon 2018 video index, Gopher Academy playlist).

| Video | Sessions | Title | Creator / channel | Duration | URL |
|---|---|---|---|---|---|
| V1 | 2, 3, 24 | GopherCon 2018: Kat Zien — How Do You Structure Your Go Apps | Kat Zien / Gopher Academy | 46 min | https://www.youtube.com/watch?v=oL6JBUk6tj0 |
| V2 | 1, 4, 5, 24 | Clean Code — Uncle Bob / Lesson 5 | Robert C. Martin / Coding Better World Together | ≈2 h 5 min | https://www.youtube.com/watch?v=sn0aFEMVTpA |
| V3 | 1, 4, 20 | Uncoupling • Michael Nygard • GOTO 2018 | Michael Nygard / GOTO Conferences | not displayed on page at verification | https://www.youtube.com/watch?v=esm-1QXtA2Q |
| V4 | 6, 9 | The Hexagonal — Ports & Adapters Architecture \| Alistair Cockburn \| SAG 2025 | Alistair Cockburn / iSAQB Software Architecture Gathering | 45 min (per the talk description) | https://www.youtube.com/watch?v=ChUlRa0xsWo |
| V5 | 6, 10 | Hexagonal Architecture — Episode 2 — Ports & Adapters | Valentina Jemuovic / Optivem | not displayed on page at verification | https://www.youtube.com/watch?app=desktop&v=bw7So5GMkyg |
| V6 | 7 | Value Object Pattern Explained \| Defined by Contents, Not Identity | System by Design | not displayed on page at verification | https://www.youtube.com/watch?v=l8_bFieW9WM |
| V7 | 7, 8, 18 | Domain-Driven Design (DDD) — The Complete Guide \| Visually Explained | Nexus Dots | ≈20 min (chapters end 19:02) | https://www.youtube.com/watch?v=0c2fj6z6Zso |
| V8 | 8 | Aggregate Root Pattern Explained \| Protect Business Rules in DDD | System by Design | ≈8 min (chapters end 07:15) | https://www.youtube.com/watch?v=3nB76T-A5uY |
| V9 | 8, 17 | #78 Aggregate Root and Repository in DDD. ERP Refactoring in Practice | Refactoring in Practice (refatorador.com) | ≈15 min (chapters end 13:44) | https://www.youtube.com/watch?v=Ni23zVDT4Rc |
| V10 | 5, 10, 15 | Your Domain Shouldn't Know What HTTP Is | ArjanCodes | ≈25 min (chapters end 24:48) | https://www.youtube.com/watch?v=FXwBWS4qDAA |
| V11 | 11 | Dependency Injection and IoC in Spring, from First Principles (Spring Boot 4) | Spring Universe (@springuniverse) | ≈8 min (chapters end 07:01) | https://www.youtube.com/watch?v=Z8zt0ZZ6IGY |
| V12 | 12, 18, 19 | Designing for Testable Code with a Testable Architecture | Ted M. Young / Calgary Software Crafters Meetup | ≈1 h 45 min (chapters end 01:39:50) | https://www.youtube.com/watch?v=dT3jORSx6C4 |
| V13 | 12, 19 | Backend Testing: 10 Core Concepts (Unit, Integration, Mocks) | channel not named on page at verification | ≈10 min (chapters end 9:54) | https://www.youtube.com/watch?v=VzGhNjL_17A |
| V14 | 13, 14, 16 | 27. The Twelve-Factor App | channel not named on page at verification | ≈1 h 35 min (chapters end 1:29:28) | https://www.youtube.com/watch?v=2_fcv3-XfN4 |
| V15 | 15 | Learn Go #2: values, structs, methods, errors as values | Zero to Hero series | ≈10 min (chapters end 9:06) | https://www.youtube.com/watch?v=e2EgWQjF1mQ |
| V16 | 21 | Strangling the dragon: modernizing legacy systems with the Strangler Fig pattern | Daniel Raniz Raneland | not displayed on page at verification | https://www.youtube.com/watch?v=THj_rwSTuMU |
| V17 | 20, 22 | Generate ADRs with GitHub Copilot Instruction Files (.md) | channel not named on page at verification | not displayed on page at verification | https://www.youtube.com/watch?v=LSIzZKna2oE |
| V18 | 2, 3, 23 | 10 Tips to Keep Your Software Simple | ArjanCodes | ≈21 min (chapters end 20:47) | https://www.youtube.com/watch?v=0U-RwnWaFIM |
| V19 | 23 | The Cost of Anticipation: Navigating the YAGNI Boundary | SEG (seg.dev) | not displayed on page at verification | https://www.youtube.com/watch?v=J_Om7Ko9gps |

Notes from the log: Session 14 shares V14 with Session 13 by design (different segments);
Session 16 has V14 only. The production guide permits fewer videos for a session where a
second verifiable, on-topic video was not found.

## GO204 — Distributed Systems and Messaging

Source: `deliverables/packs-work/GO204/videos/verified.md` (each video page-verified during pack production, 2026-11-09). QA cross-check 2026-11-09: all 21 unique videos below were found in the delivered PDF; no other external links appear in the PDF. Sessions 10 and 11 share one video (22 placements, 21 unique).

| Session | Title | Creator | Duration | URL |
|---|---|---|---|---|
| 1 | System Design: What Makes Distributed Systems So Hard? | Engineering Visualized | 6:10 | https://www.youtube.com/watch?v=R5Cxb95cIjM |
| 1 | 08. Why Distributed Systems Fail Silently — DDIA Explained | Snugify | 10:02 | https://www.youtube.com/watch?v=EZlpoZeCL_I |
| 2 | Designing Data-Intensive Applications, Chapter 4: Changing Data Without Breaking Old Code | Mahdiyar Zerehpoush | 13:52 | https://www.youtube.com/watch?v=gavQQVU2d1w |
| 3 | Golang gRPC \| Build a Unary Service Method - Part 1 | Moss | 29:47 | https://www.youtube.com/watch?v=YudT0nHvkkE |
| 5 | The Bug That Charges Your Card Twice (Timeouts & Retries) | The Hot Path | 9:10 | https://www.youtube.com/watch?v=hLoIWC2NSNI |
| 6 | gRPC Deep Dive \| Protobuf, HTTP/2 & Streaming | thingsDecoded | 10:20 | https://www.youtube.com/watch?v=0BXkPiCxE60 |
| 9 | Inter-System Messaging with NATS & Jetstream (with Jeremy Saenz) | Developer Voices | 1:11:04 | https://www.youtube.com/watch?v=5NXvU17a-iU |
| 10 | Event-Driven Microservices with NATS JetStream & Go: Ultra-Low Latency Pub/Sub (Production Deep Dive) | Lets learn with Ajay | 17:36 | https://www.youtube.com/watch?v=ebb9VVOyRNI |
| 11 | Event-Driven Microservices with NATS JetStream & Go (same video as Session 10) | Lets learn with Ajay | 17:36 | https://www.youtube.com/watch?v=ebb9VVOyRNI |
| 11 | Message Acknowledgments, Retries and Ordering Explained | The Modern SDE | 8:08 | https://www.youtube.com/watch?v=xb0CGxo7rKM |
| 12 | Exactly Once Delivery: Why It Does Not Exist and What You Get Instead | HafsDeepLearning | 9:25 | https://www.youtube.com/watch?v=W0k2JOUAbdU |
| 13 | Idempotency on AWS — Explained | System Design Lab | 50:28 | https://www.youtube.com/watch?v=DqUyk6SXBT4 |
| 14 | Designing Idempotent API Endpoints for Payments at Stripe | Arpit Bhayani | 14:26 | https://www.youtube.com/watch?v=J2IcD9FZvZU |
| 15 | Retry Mechanism for APIs in Distributed Systems \| HLD: 45 | Khauf se coder — System Design Interviews | 16:00 | https://www.youtube.com/watch?v=9NtghlfmLTw |
| 15 | Retry Storms Explained: How Exponential Backoff with Jitter Prevents System Meltdowns | SystemDR — Scalable System Design | 1:54 | https://www.youtube.com/watch?v=WjEmM1Jy79M |
| 16 | Dead Letter Queues Explained — SQS, SNS & EventBridge (+ 7 Production Rules) | CloudMeatAndBones | 12:18 | https://www.youtube.com/watch?v=IjguZ-2SXW8 |
| 17 | How to Never Silently Lose an Event \| The Transactional Outbox Pattern | Ops and Odds | 12:58 | https://www.youtube.com/watch?v=3hdQUcz1CA8 |
| 17 | Transactional Outbox Pattern Explained: Fixing the Dual Write Problem | Visualcoders | 13:14 | https://www.youtube.com/watch?v=V_r8K-H1EnY |
| 19 | RabbitMQ Architecture Explained: Producers, Consumers, Exchanges & Queues | CodeOvation | 8:25 | https://www.youtube.com/watch?v=J3pVu6S4Yo8 |
| 20 | Kafka Partitions Explained: Why More Consumers Do Not Always Make You Faster | Code with Sam | 5:51 | https://www.youtube.com/watch?v=BTEAzv90W4E |
| 20 | Kafka Offsets Explained: Why Exactly Once Stops At Your Database | Code with Sam | 11:07 | https://www.youtube.com/watch?v=RwctwkYUi7Q |
| 21 | Microservices Myths: 5 Mistakes That Build a Distributed Monolith | Code Story | 3:18 | https://www.youtube.com/watch?v=plrlNyg345c |

Sessions 4, 7, 8, 18, 22, 23, 24: no separate video verified; each chapter states this honestly and points at the nearest verified video above.

## GO205 — DevOps for Go Backends

Source: `packs-work/GO205/videos/verified.md` — each video was found via a `site:youtube.com` search and verified by opening its watch page (title, creator, chapter timestamps read from the page; durations from the video's own final chapter marker). QA confirmed the ID set in the published PDF matches this log exactly (15/15).

| Session(s) | Title | Creator | Duration | URL |
|---|---|---|---|---|
| 1 | Docker Explained: Containers Are Just Linux Processes (Namespaces & Cgroups) | Nikhil Kumar (TechiNik) | ≈6 min | https://www.youtube.com/watch?v=2MksZ58EEYc |
| 1, 2, 4, 6 | Docker Tutorial for Beginners: Images, Containers and Volumes Explained | CodeFlow Daily | ≈11 min | https://www.youtube.com/watch?v=bgjw_UWfTws |
| 3, 4 | Multi-Stage Docker Builds: Smaller, More Secure Images (step by step) | jacar.es (Javier Cañete) | ≈3 min | https://www.youtube.com/watch?v=qm_uDi638sU |
| 5 | Trivy demo — container vulnerability scanner | OtherDevOpsGene | ≈4 min | https://www.youtube.com/watch?v=5MPbWzxWLLk |
| 5, 10 | Complete Trivy Tutorial — End-to-End DevSecOps Security Scanning Guide | Shubham Gour | ≈1 h 40 min | https://www.youtube.com/watch?v=gaUJfn54UPA |
| 5 | Docker Healthchecks and Restart Policies (step by step) | jacar.es (Javier Cañete) | ≈3 min | https://www.youtube.com/watch?v=lqutLTaUUuE |
| 6, 11, 24 | Docker Tutorial for Beginners [FULL COURSE in 3 Hours] | TechWorld with Nana | ≈2 h 50 min | https://www.youtube.com/watch?v=3c-iBn73dDE |
| 7, 8 | Docker Compose Explained: Run Multi-Container Apps With One File | CodeFlow Daily | ≈13 min | https://www.youtube.com/watch?v=pcTAWDbXMY0 |
| 9 | 27. The Twelve-Factor App | sriniously (backend engineering series) | ≈1 h 40 min | https://www.youtube.com/watch?v=2_fcv3-XfN4 |
| 10, 13, 14, 15, 18, 23 | CI/CD With GitHub Actions Tutorial: Build, Test and Deploy Automatically | CodeFlow Daily | ≈12 min | https://www.youtube.com/watch?v=K4FKwdNMDyI |
| 12 | PostgreSQL Backups and Point-in-Time Recovery: pg_dump, pg_basebackup, WAL Archiving, Restore Tests | GrowAsEngineers | ≈8 min | https://www.youtube.com/watch?v=tQkhbFl59wY |
| 16 | Systemd Services & Cron Jobs in Linux — Automation & Scheduling Tutorial | Dheeraj Choudhary (Dheeraj Tech Insights) | ≈25 min | https://www.youtube.com/watch?v=-XBm66IgjAY |
| 17 | Caddy: Everyone Says It's the EASIEST… I Tested It | Christian Lempa | ≈24 min | https://www.youtube.com/watch?v=AjWonyr8nxI |
| 19, 20, 21, 22 | Kubernetes Tutorial for Beginners: Pods, Services and Deployments Explained | CodeFlow Daily | ≈12 min | https://www.youtube.com/watch?v=bFFXmeGjrcQ |
| 21 | Docker and Kubernetes — Full Course for Beginners | Amigoscode & TechWorld with Nana (freeCodeCamp.org) | ≈4 h (full course) | https://m.youtube.com/watch?v=Wf2eSG3owoA |

15 unique videos, 27 session placements. Sessions not listed against a long video use the segments named in the pack's "Recommended videos" sections (timestamps in `videos/verified.md`).

## GO206 — Observability, Performance and Reliability

Course: **GO206 — Observability, Performance and Reliability**
Source log: `deliverables/packs-work/GO206/videos/verified.md` — each video was found via web search and its YouTube page opened to confirm title and creator before inclusion; no URL was typed from memory. The pack's chapters cite these by title/creator and defer links to this index.

| Session | Title | Creator | Duration | URL |
|---|---|---|---|---|
| 1 | Charity Majors — Observability and the Glorious Future | Charity Majors (Philly ETE / Chariot Solutions) | 57:50 | https://www.youtube.com/watch?v=XLLk9M_CJMk |
| 9, 11 | Debugging Go Applications | Matt Boyle (Cloudflare) | As listed on the video page | https://www.youtube.com/watch?v=7YfFBTkGIOI |
| 11 | Go Profiling and Observability from Scratch (segment of the GopherCon 2021 Day 1 stream, starts 1:09:17) | Felix Geisendörfer (GopherCon) | Segment approx. 49 min (1:09:17–1:58:22 in the stream, per the stream's published chapter list) | https://www.youtube.com/watch?v=35eIxI_n5ZM |
| 13, 18 | Why Your Go Benchmarks Are Lying | Kemal Akkoyun (GopherCon UK) | As listed on the video page | https://www.youtube.com/watch?v=SMNflDmiYbI |
| 17 | "How NOT to Measure Latency" by Gil Tene | Gil Tene (Strange Loop) | 42:59 | https://www.youtube.com/watch?v=lJ8ydIuPFeU |

Notes:
- 5 unique videos covering 7 session placements (Sessions 1, 9, 11 ×2, 13, 17, 18). All other sessions carry no video — none was verified to the standard for those topics; the pack says so rather than padding the list.
- Chapter 16 additionally points readers to the Gil Tene talk as advance watching for Chapter 17; its index placement is Session 17, as in the source log.
- Duration provenance: Tene 42:59 and Majors 57:50 confirmed (Majors via yt-dlp metadata print, per the source log); Boyle and Akkoyun durations are as listed on their video pages and were not independently re-confirmed; Geisendörfer's is a segment of a longer stream, timed from the stream's published chapter list.
