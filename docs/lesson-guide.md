# Lesson guide

How to write a lesson that fits the others. The [spec](SPEC.md#lessons) has the rules, and lessons 1, 7, 9, 17 and 21 are the approved examples.

## The reader

Someone who writes Java at work and has never used Go. They know what a loop, a map and an interface are. They don't want programming explained again. They want to know what is different here, and what will trip them up.

## Choose the task first

The task carries the lesson. A good one:

- is a small, ordinary problem: step counts, a bank account, a weather station. No `Foo`, no animals that inherit from each other.
- needs the topic. If the program would work just as well without it, find another task.
- prints a few lines that both languages can print in the same way.
- fits one topic. Leave out everything that needs its own explanation, or link to its lesson by number.

Names, prices and places may come from anywhere, and should make sense without knowing that place.

## Write both programs

- Write the Java version as a good Java 21 developer would: records, `var`, streams where they help, `switch` expressions. Never make it longer to flatter Go.
- Write the Go version as a Go developer would, not as translated Java: short names in small scopes, early returns, no getters without a reason.
- Use only the standard library, no input, and nothing that depends on the date, the time or luck. If the order of the lines can change, set `output: varies`.
- Stay under 60 lines, and under 62 columns with tabs as four. Longer lines don't fit next to each other.
- Comment only what a Java developer would stop at, such as `// _ ignores the index`.
- Use headings, paragraphs, lists, code and links. Tables are not supported.
- If Java has no equivalent, show the closest realistic solution, and say so in the text.

The sandbox has one CPU, 400 MB, 15 seconds and no network. Never promise that goroutines make calculations faster.

## Write the text

| Part | What it does | Length |
|---|---|---|
| **The task** | Says what both programs do | 1 or 2 sentences |
| **How Go does it** | Explains the differences that the two programs show | 150 to 400 words |
| **Watch out for** | Names two or three mistakes that Java habits cause | 1 to 3 sentences each |
| **Try this** | Gives one to three changes that show something surprising | 1 to 3 sentences each |

Tone:

- Short sentences, plain words, "you". Explain a new word when it first appears, in bold.
- Start from what the reader knows ("Like Java's `subList`, …"), then say what is different.
- Compare fairly. Say what Java does better, too, for example that ignored errors are silent in Go.
- No praise for either language, no jokes, and no "simply" or "just".
- Say what happens, not that it is "undefined" or "dangerous".

Code in the text stays under 34 characters a line, because the column is narrow. End with one or two links to the official Go documentation.

## Check every claim

1. Look up each statement about Go in the specification, the package documentation or Effective Go. Don't rely on memory.
2. Make every change that "Try this" suggests, and read the output. Quote error messages exactly.
3. Try each mistake in "Watch out for". If the compiler catches it, say that instead.

## Checklist

- [ ] `cd server && go run ./cmd/lessoncheck ../content/lessons` passes.
- [ ] `cd web && npm test -- --run src/features/lesson` passes. It checks headings, lengths and columns.
- [ ] Both programs do the same task and print comparable lines.
- [ ] Every claim is checked, and every suggested change was tried.
- [ ] It mentions other lessons only by number, and doesn't rely on later ones.
- [ ] It reads well in the browser, at full width and on a phone.

## Template

Create `content/lessons/NN-short-name/` with `java/Main.java`, `go/main.go`, `expected/java.txt`, `expected/go.txt` and this `lesson.md`. Several files are allowed, in folders at most one level deep. The slug can't change after the launch.

````markdown
---
title: "Maps compared with HashMap"
slug: maps
section: basics            # basics, modeling, errors, concurrency or web-service
summary: One sentence that says what the reader will do.
output: fixed              # or varies, if the order of the lines can change
mode: run                  # or test, with a _test.go and a *Test.java file
---

## The task

…

## How Go does it

…

## Watch out for

- **The mistake.** What happens, and what to do instead.

## Try this

1. Change …, and run it.

Read more: [title](https://go.dev/…).
````

## Chapters of the web app

The chapters in `content/web-app` follow the same rules for tone, checked claims and tried suggestions. Their form is different:

- `files/` contains every file that the chapter adds or changes, always as a whole. All other files stay as they were in the chapter before.
- The text has the headings `What you build`, `Build it` and `Try it`, and shows every file in `files/`. The blocks stay empty, because the site fills them in.
- Programs that run on the site are in `java/`, `go/` and `expected/`, as in a lesson. They use only the standard libraries, and their lines have at most 62 columns.
- Every command that changes `go.mod` is in the text, on a line of its own. `projects/check-steps.sh` runs it.
- Since chapter 26, some tests need PostgreSQL. `projects/check-steps.sh` runs them only if `TEST_DATABASE_URL` is set, as in CI. Since chapter 49, one test needs Mailpit, with `TEST_SMTP_ADDRESS` and `TEST_MAILPIT_URL`.

| In the text | What the reader sees |
|---|---|
| ```` ```go file=main.go ```` | The whole file |
| ```` ```go file=main.go change ```` | The lines that changed since the last chapter |
| ```` ```go file=internal/handlers/log.go from=log.go change ```` | The lines that changed in a file that the chapter moves. `deletes` names the old file |
| ```` ```java spring=HomeController.java region=home ```` | A part of the Spring code in `projects/pigura-spring` |

Every block names its language, because the colors depend on it: `go`, `java`, `html`, `bash`, `sql`, `yaml`, `json`, `css`, `dockerfile`, `nginx`, `properties` (also for `.env`), `gitignore`, `crontab`, `checksums` or `diff`. Only the output of programs and lists of files have no language, or `text`. A test checks the blocks of the projects. The rules for the small formats are in `web/src/features/lesson/simpleColors.ts`.

````markdown
---
title: A page in the browser
slug: first-page
section: first-steps       # an id from web/src/features/webApp/sections.ts
summary: One sentence that says what the reader will do.
deletes: request.go        # only if the chapter deletes files; the text names them too
---
````

## Chapters of the testing course

The chapters in `content/testing` have the form of the web app's chapters, with the sections from `web/src/features/testing/sections.ts`. The [spec](SPEC-testing.md) has their rules. What is different:

- Java code comes from `projects/resi-java`, with a block such as ```` ```java java=PriceTest.java region=limits ````. The Spring code of part 3 is in its folder `spring`, which is a project of its own.
- `copies: resi-rescue/shop` in the header puts a whole folder of `projects` into the reader's project, for an app that is too long to show. The text must name the folder. Later chapters can change its files.
- Every test must have failed once for the reason that it names. Take out the line that it protects, and see whether it fails. A change that doesn't compile proves nothing.
- Each case has one reason to fail. A number without `RSI` that is also too long doesn't test the check for `RSI`.

The last chapter of each section has a fourth heading, `Bug hunt`, after the links. It describes the task, names the command, and shows our solution in a closed block:

````markdown
```bash
go run ./hunt 2
```

```go solution=02-many-cases/delivery_test.go
```
````

### A new hunt

A hunt has the number of its section, and the same folder name everywhere of `projects/resi-workshop`:

| Folder | Contains |
|---|---|
| `hunts/NN-name/` | The correct code, whose comments describe everything that the tests may expect |
| `bugs/NN-name/harmless/` | Another correct version, with a different inside and different words in errors |
| `bugs/NN-name/1/` and so on | Three to five versions with one bug each, always with all files, and `hint.txt` |
| `_solutions/NN-name/` | Our tests |

A bug is a mistake that people really make, and the description alone must be enough to find it. The hint asks a question and doesn't name the bug. `go test ./...` in `projects/resi-workshop` checks all of this, except whether the bugs are interesting. Hunt 15 needs `TEST_DATABASE_URL`, and is skipped without it.
