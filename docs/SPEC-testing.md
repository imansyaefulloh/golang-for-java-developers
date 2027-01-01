# Spec: Test a Go program, the third guided project (M5)

**Status:** approved by the owner on 2027-01-01. The rules of the [main spec](SPEC.md) apply here too, and this document only adds to them, with one exception under [Bug hunts](#bug-hunts).

## Objective

After this course, the reader can test Go code that they wrote, code that depends on someone else's service, and code that was never meant to be tested. It has 19 sections and 51 chapters in three parts.

The reader knows our 28 lessons and has written tests with JUnit and Mockito. The URL shortener and Pigura aren't required. New here is how Go tests without a framework, and how to judge whether tests are any good.

## Where the curriculum comes from

The topics are inspired by [Test with Go](https://testwithgo.com/) by Jon Calhoun. Only the public list of topics on its home page is used.

- Never open, quote or use the course's lessons, samples, videos, exercises or source code.
- Never copy its list of lesson titles, or its projects: a form builder, a Stripe client and a sticker shop.
- Our app, names, code, texts and bugs are our own. On the site, the course is called **Test a Go program**.
- Its first page says: "The topics were inspired by Test with Go by Jon Calhoun. This site isn't affiliated with that course." It links to the course.

The page is from 2018. We add what Go has gained since: fuzz tests, `testing/synctest`, `b.Loop`, and coverage of a running program. `testing/quick` is only mentioned, because it is frozen.

## The program: Resi

*Resi* is Indonesian for the tracking number of a parcel.

| Part | What it is | Where it starts |
|---|---|---|
| 1. A package you can trust | `parcel` checks tracking numbers and prints labels | An empty folder |
| 2. Someone else's service | `courier` asks a made-up courier where a parcel is | The result of part 1 |
| 3. An app without tests | A small web app in which a shop follows its parcels | A working app that we supply. It is hard to test, and has bugs |

### Rules of the package

- **A tracking number** is `RSI`, eight digits and one check digit, such as `RSI123456782`. The check digit follows the Luhn algorithm. Spaces and lowercase letters are accepted and removed.
- **A label** is plain text with a fixed width: tracking number, sender, recipient, weight and service. Long names are cut between characters, never inside one.

### The courier's API

| Request | Success | Errors |
|---|---|---|
| `GET /v1/parcels/{number}` | `200` with the status and its history | `404` |
| `POST /v1/parcels` | `201` with the new tracking number | `422` with the wrong fields |
| All | | `401` without a valid key, `429` with `Retry-After`, `503` |

The courier doesn't exist. We supply it as a small program for the reader's computer, which stands for "the real service". The client sends a key, tries again after `429` and `503`, at most three times, and gives up when its context ends. It doesn't repeat a `POST` after a `503`, because the parcel might already exist.

### The app of part 3

The shop adds parcels, sees their status on a page, and gets a list of late ones. Data is in PostgreSQL, in two tables, `parcels` and `events`. Another program prints labels.

It is written as such apps often are: a global database and client, SQL and HTML in the handlers, direct calls to `time.Now`, settings read in the middle of the code, and a `main` that does everything. It contains six bugs, for example a time zone in the list of late parcels and an ignored error. `projects/resi-rescue/BUGS.md` lists them for us, and the chapters say when to find which.

### Technology

| Purpose | Choice | Reason |
|---|---|---|
| Tests | `testing`, `httptest`, `synctest`, `iotest` | Standard library |
| Differences between values | `github.com/google/go-cmp` | The only test dependency. Readable differences, and common in Go projects |
| Database | PostgreSQL 18 and `github.com/jackc/pgx/v5` | As in the other projects |
| Router | The standard library | Enough for five routes |

Testify and mock generators are named and compared, but not used. Any other dependency needs the owner's approval.

## Sections and chapters

**Run** marks chapters with a small program in both languages that runs on the site. The site runs tests with one fixed command and without other options. Fuzzing, benchmarks, coverage, the race detector and hunts therefore run on the reader's computer. *Lesson* means that the chapter links to one of our lessons. Topics that the site already teaches are kept short, and then go further.

### Part 1: A package you can trust

| Section | Chapters | Java next to it |
|---|---|---|
| 1. First tests | 1. A check without any tool **Run** · 2. The same check with `go test` **Run** (*lesson 28*) · 3. Messages that explain the failure | JUnit, AssertJ |
| 2. Many cases | 4. A table with named cases **Run** · 5. Choose the cases **Run** · 6. What coverage says, and what it doesn't | `@ParameterizedTest`, JaCoCo |
| 3. Tests that explain | 7. Examples that are checked · 8. Test from outside the package (*lesson 14*) | Package-private access |
| 4. Compare results | 9. Structs, slices and errors **Run** (*lesson 18*) · 10. A label as a golden file · 11. Update golden files with care | `assertEquals`, records |
| 5. Help for tests | 12. Helpers and cleaning up · 13. Test data that shows what matters | `@BeforeEach`, `@TempDir` |
| 6. Unexpected input | 14. Rules that always hold **Run** · 15. Fuzz tests · 16. Benchmarks | jqwik, JMH |

### Part 2: Someone else's service

| Section | Chapters | Java next to it |
|---|---|---|
| 7. A client | 17. A server inside the test · 18. Check what was sent · 19. Errors of the service | WireMock |
| 8. Stand-ins | 20. Stubs, mocks and fakes without a library **Run** (*lesson 12*) · 21. A courier that remembers · 22. The same tests for the fake and the real courier | Mockito |
| 9. Recorded answers | 23. Record real answers · 24. Replay them, without secrets | WireMock's recorder |
| 10. Time | 25. A clock as a dependency **Run** · 26. Wait for retries without waiting · 27. Time limits and cancelling (*lesson 25*) | `java.time.Clock` |
| 11. Several at once | 28. Parallel tests · 29. Find data races (*lesson 24*) · 30. Races that the detector can't see · 31. Tests that fail only sometimes | JUnit's parallel execution |
| 12. The right tests at the right time | 32. Fast and slow tests · 33. Help for users of your package | `@Tag` |

### Part 3: An app without tests

| Section | Chapters | Java next to it |
|---|---|---|
| 13. Take over the app | 34. Start it and look around · 35. Pin down what it does today · 36. See which code the tests reach in the running app | — |
| 14. No more globals | 37. What global values do to tests · 38. Pass in what the code needs · 39. A `main` that can be tested | Constructor injection |
| 15. The database | 40. A clean database for each test · 41. SQL out of the handlers · 42. When the database fails | Testcontainers, `@DataJpaTest` |
| 16. Pages | 43. Handlers on their own · 44. Middleware · 45. Forms and pages | MockMvc |
| 17. The courier and the clock | 46. The app with the courier that remembers · 47. Late parcels at any time of day | `@MockitoBean` |
| 18. Other programs | 48. Test code that starts a program | `ProcessBuilder` |
| 19. The whole app | 49. One test through everything · 50. Tests in CI · 51. Which tests to keep | `@SpringBootTest` |

Chapter 30 is about races in the logic, such as two requests that both check for a parcel and then both create it. Every access is synchronized, so the race detector is silent. The test forces the order that goes wrong, so it fails every time and not by luck.

Part 3 changes the code in small steps. A chapter first adds tests, and then changes the code while they stay green. A bug is fixed only after a test shows it.

A title or the split inside a section may still change while writing. Adding or removing a section, or changing the total by more than five chapters, needs the owner's approval.

## Bug hunts

The main spec rules out checked exercises. This course is the only exception, and the checks run only on the reader's computer. The site stores and checks nothing.

Each of the 19 sections ends with a hunt. The reader gets a small, correct piece of code with a description, and writes its tests. Then one command tries them on other versions of the code:

```
$ go run ./hunt 2
The correct code     your tests pass
A harmless change    your tests pass
Bug 1                found by TestPrice/2000_grams
Bug 2                not found. Hint: what costs a parcel without a weight?
Bug 3                found by TestPrice/heavy

2 of 3 bugs found
```

**Rules**

- A hunt stands alone in its folder, and doesn't depend on the code that the reader built.
- It has three to five bugs. Each is a mistake that people really make, is described by the text of the task, and has a hint that doesn't give it away.
- **The correct code comes first.** If the tests fail there, the command shows why and stops.
- **The harmless change** is another correct version. If the tests fail there, they test how the code works instead of what it does. The command stops here too.
- A bug counts as found if a test fails, panics, or runs longer than 10 seconds. Code that doesn't compile never counts.
- If something is missing, such as the database, the command says so and stops. Skipped tests never look like missed or found bugs.
- The reader's files are never changed. The command uses `go test -overlay`, which replaces a file only for one run. This was tried with Go 1.27.4 on 2027-01-01.
- Our own solution is in the repository, and a closed block on the site shows it.

Readers get the hunts, the app and the courier by cloning this repository. The bugs are then readable, and the text asks the reader not to look.

## On the site

- The course has its own part after Pigura, at `/testing/<chapter>`, with the format of Pigura's chapters: "What you build", "Build it" and "Try it".
- The last chapter of each section also has "Bug hunt", with the task, the command and the closed solution.
- The course page `/testing` and the menu show its sections with their progress. Only the section to continue with is open. Sections that aren't written yet are listed as "coming".

### Where the code is

```
content/testing/NN-name/           step.md, files/, java/, go/ and expected/, as for Pigura
projects/resi/                     the program after the last written chapter, created by a script
projects/resi-rescue/              the app that part 3 starts with, and BUGS.md
projects/resi-workshop/            a module of its own, for the reader
  courier/                         the made-up courier
  hunt/                            the command
  hunts/NN-name/                   the correct code. The reader's tests go here
  bugs/NN-name/                    the other versions, and hints
  _solutions/NN-name/              our tests. Go skips folders that start with _
projects/resi-java/                the Java code that the chapters show
```

Chapter 34 adds the whole app of part 3. Its text names a folder to copy, instead of showing every file. This is new in the chapter format, and `projects/check-steps.sh` learns it.

## Testing

| What | How |
|---|---|
| Every chapter | `projects/check-steps.sh` follows the course like a reader. After each chapter, the code is formatted, compiles, and passes `go vet` and its tests |
| Hunts | For each hunt, our solution passes the correct code and the harmless change, and finds every bug. All versions compile |
| The hunt command | Tests for missed bugs, wrong tests, code that doesn't compile, endless loops, skipped tests, and unchanged files afterwards |
| The app of part 3 | A test for each of the six bugs fails in `resi-rescue` and passes in `resi` |
| Tests of the course | With `-race` and `-shuffle=on`. Fuzz tests run for a few seconds each |
| The client | The same tests against the fake and the supplied courier |
| Coverage | At least 80% for `parcel`, `courier`, and the app's packages with rules |
| Programs on the site, Java code, pages | The lesson check, a build with tests in CI, and the accessibility check, as for Pigura |

The course gets its own job in CI, which should take at most 10 minutes. Hunts run in parallel.

## Boundaries

- **Always:** make every test in the course fail once before trusting it. Check facts about Go and the Java libraries in the official documentation. Say when something is a matter of taste.
- **Ask first:** dependencies beyond the table, changes to the sandbox or its commands, and every release to `main`.
- **Never:** use material of the original course beyond its public topic list. Call a real courier or need an account. Run the app, the courier or the hunts on the VPS. Show a test that depends on sleeping or luck, except as a mistake to fix.

## Delivery

| Stage | Contains |
|---|---|
| 1 | The hunt command, and sections 1 to 3: chapters 1 to 8 |
| 2 | Sections 4 to 6: chapters 9 to 16 |
| 3 | Part 2: chapters 17 to 33 |
| 4 | Part 3: chapters 34 to 51 |

Each stage gets its own tasks in `docs/tasks/`, and is written on `dev`. After stage 1, the work stops until the owner has read its chapters, done its three hunts, and approved the format. After each later stage, the owner decides about a release.

## Success criteria

- [ ] All 51 chapters are on the site, and CI follows them from an empty folder to the finished app.
- [ ] All 19 hunts pass their check in CI.
- [ ] Hunts work on Linux, macOS and Windows. CI runs the command on all three.
- [ ] The finished app has no global database, client or clock, and the six bugs are fixed, each with a test.
- [ ] Without a database and a courier, `go test ./...` passes in under 10 seconds after compiling, and says which tests it skipped with `-v`.
- [ ] Every section except 13 has a comparison with Java, and CI compiles it.
- [ ] The owner has done the hunts of stage 1, and built the program from the site's texts by the end.

## Not included

Checks or hunts in the browser, scores and accounts, tests of JavaScript in a browser, load tests, tools that create bugs automatically, and generated mocks.

## Answers from the owner

From 2027-01-01:

1. **Shape:** three connected parts, with an app to rescue at the end.
2. **Size:** about 50 chapters, including topics that the site already teaches. Chapter 30, about races that the race detector misses, was added at the approval.
3. **Practice:** a bug hunt at the end of each section, as an exception to the rule against checked exercises.
