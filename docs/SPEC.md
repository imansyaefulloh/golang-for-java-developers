# Spec: Golang for Java Developers — V1

Status: approved on 2026-12-27, with the owner's answers under [Settled Questions](#settled-questions)
Date: 2026-12-27
Based on: [the confirmed intent](intent/golang-for-java-developers.md)

## Objective

Build a website that teaches Go to people who know Java. Each lesson explains one topic and solves the same task in Java and in Go, side by side. Visitors can edit and run both versions and see their output.

The owner is the first learner. After launch, anyone can use the site without an account.

### User stories

- As a learner, I read a short explanation next to the code, so I don't have to switch between pages.
- As a Java developer, I see familiar Java next to the Go version, so I can connect new syntax to what I know.
- As a learner, I change either version and run it again to test my understanding.
- As a learner, I undo my experiments with one click and get the original code back.
- As a returning learner, I see which lessons I finished and continue where I stopped.

### Milestones

| Milestone | Contains | Done when |
|---|---|---|
| **M1: First five lessons** | Full lesson page, working runs for both languages, 5 lessons, running locally | The owner has studied all five and approved the lesson format |
| **M2: Launch** | The remaining 23 lessons, deployment to the VPS | The site is public and meets the success criteria |
| **M3: URL shortener** | The guided project, 8 steps | The owner has built and run the app by following it |

No lesson beyond the first five is written before M1 is approved. M3 gets its own short spec before work on it starts. This spec only sets its outline.

## Features

### Lesson page (`/lessons/:slug`)

On a wide screen:

```
┌──────────────────────────────────────────────────────────────┐
│ Lessons ▾    21. Goroutines and channels        [ Run both ]  │
├────────────────┬──────────────────────┬──────────────────────┤
│ Explanation    │ Java   [Reset] [Run] │ Go     [Reset] [Run] │
│                │                      │                      │
│ The task       │ Main.java            │ main.go              │
│ How Go does it │ (editor)             │ (editor)             │
│ Watch out for  │                      │                      │
│ Try this       ├──────────────────────┼──────────────────────┤
│                │ Output       1.9 s   │ Output       1.2 s   │
├────────────────┴──────────────────────┴──────────────────────┤
│ ← Previous             [ Mark as done ]               Next → │
└──────────────────────────────────────────────────────────────┘
```

- **Run** runs one language. **Run both** starts Go and Java, and shows each result as soon as it is ready.
- While waiting, the output panel says whether the run is in line or running.
- The output panel separates normal output from errors. Compile errors, crashes, timeouts and memory limits each get a clear message.
- **Reset** restores the original code after confirmation, if there are edits.
- A lesson with several files shows file tabs above the editor. Visitors can edit files, but not add, rename or delete them.
- On larger screens, visitors can drag the borders between the explanation, Java and Go, and the one above the output. The keyboard works too, and a double click brings the default back.
- Below 1,024 px, the explanation comes first and Java and Go become two tabs. Everything still works on a phone.
- `Ctrl+Enter` (`Cmd+Enter` on a Mac) runs the focused editor. The Tab key indents, and Escape followed by Tab leaves the editor.

### Home page (`/`)

A short introduction, a button to start or continue, and a comparison of Java and Go that switches between four topics. Below it are the four courses. Each has a small picture, one sentence, its size, and the visitor's progress once there is some. The page doesn't list single lessons or chapters, so it stays short when a course grows.

### Course pages (`/lessons`, `/project`, `/web-app`, `/testing`)

Each course has a page with its lessons, steps or chapters, a button to start or continue this course, and its progress. The lessons are grouped by section, and each one shows its counterpart in both languages, such as `ArrayList<T>` and `[]T`. In the two long projects, only the section to continue with is open. Finished pages have a mark. At the end is a link to the next course.

### Saved progress

Finished lessons, the last lesson opened, edited code, the theme, the color scheme and the sizes of the panes are kept in `localStorage`. The site must keep working when `localStorage` is blocked or full.

### Theme

Light and dark. It follows the system until the visitor chooses one.

Visitors can also choose a color scheme: the default, Gruvbox, Monokai Pro, Material Theme or Dracula. Each has a light and a dark version, and readable colors (WCAG AA). The browser remembers the choice.

## Lessons

### What a lesson contains

1. **The task:** one or two sentences, the same for both languages.
2. **How Go does it:** what matches Java and what differs, 150 to 400 words.
3. **Watch out for:** mistakes that Java habits cause in Go.
4. **Try this:** one to three changes to make and run. They aren't checked.

Rules:

- Both programs solve the same task and print comparable output.
- Each is idiomatic in its own language. The Go code isn't Java written in Go syntax, and the Java code isn't made longer to make Go look better.
- Where Java has no direct equivalent, the lesson says so and shows the closest realistic solution. For example, goroutines are compared with virtual threads.
- Programs use only the standard library, need no input, and normally stay under 60 lines each.
- Text and code are original. Links to official Go documentation are welcome.

### Lesson files

```
content/lessons/
  21-goroutines-and-channels/
    lesson.md            Title, slug, section, summary, and the explanation
    java/Main.java
    go/main.go
    expected/java.txt    Output that the check compares with
    expected/go.txt
```

Header of `lesson.md`:

```yaml
---
title: "Goroutines and channels: a first look"
slug: goroutines-and-channels
section: concurrency
summary: Start concurrent tasks and collect their results.
output: varies        # fixed (default) or varies, when the order can change
mode: run             # run (default) or test, which runs tests instead of a program
---
```

Folder numbers set the order. The slug never changes after launch, because it is part of the URL and of saved progress.

Lessons are bundled into the frontend at build time. This differs from the earlier suggestion that the API serves them: explanations and code then stay readable when the backend is down.

### Curriculum

The five lessons of M1 are in bold. They cover easy, familiar and very different topics, to test the format on each.

| Section | Lessons |
|---|---|
| **Basics** | **1. Hello, Go: program structure and variables** · 2. Types, conversions and zero values · 3. Constants and `iota` · 4. `if`, `switch` and `for` · 5. Functions and multiple return values · 6. Strings, bytes and runes · **7. Slices compared with `ArrayList`** · 8. Maps compared with `HashMap` |
| **Go's way of modeling** | **9. Structs and methods instead of classes** · 10. Pointers · 11. Value and pointer receivers · 12. Interfaces without `implements` · 13. Embedding instead of inheritance · 14. Packages and visibility · 15. Generics · 16. Closures and function values |
| **Errors and cleanup** | **17. Errors instead of exceptions** · 18. Wrapping and inspecting errors · 19. `defer`, `panic` and `recover` · 20. `nil` compared with `null` |
| **Concurrency** | **21. Goroutines and channels: a first look** · 22. Buffered channels, closing and `range` · 23. `select` and timeouts · 24. Mutexes and data races · 25. `context` and cancellation |
| **Toward a web service** | 26. JSON · 27. HTTP handlers · 28. Testing |

Notes:

- Lesson 27 starts a server and calls it from the same program. This needs only the sandbox's own loopback address.
- Lesson 28 needs `go test` and JUnit. The runner gets a separate, fixed `test` command for it in M2.
- Each sandbox has one CPU. Concurrency lessons can show waiting work overlapping, but must not promise faster calculations.

### URL shortener outline (M3)

1. Project setup and layout · 2. Generating short codes · 3. Storage behind an interface · 4. HTTP routes and JSON · 5. PostgreSQL · 6. Validation and error responses · 7. Tests · 8. Docker Compose and a clean shutdown

The site shows the explanation and code for each step, with Java next to it where that helps. The complete app is in `projects/url-shortener/` and runs on the learner's computer. Only self-contained pieces, such as step 2, have a Run button.

## Architecture

```
Internet ──> VPS nginx (HTTPS) ──> web (nginx) ──/──────> static React build
                                        └──/api/──> api (Go)
                                                     ^
                                                     │ internal network,
                                                     │ runners ask for work
                                                   runner ×4 (Go supervisor
                                                   in gVisor, one job each)
```

| Part | Responsibility | Must not |
|---|---|---|
| **web** | Serve the site, forward `/api`, limit request size and rate | Expose the runners |
| **api** | Check input, limit visitors, keep the line, return results | Run visitors' code or access the Docker socket |
| **runner** | Take one job, compile and run it, report, then exit. Docker replaces it with a clean one | Reach the internet, other apps or the host, or keep anything between jobs |

### Why the runners ask for work

The owner's two existing projects solve this in different ways:

- `learn-design-pattern-with-java` starts a container for each run. Its runner needs the Docker socket, which effectively gives it root on the VPS.
- `learn-go-with-tests-interactives` keeps a few closed containers waiting. They fetch jobs from the app, and nothing has access to Docker.

This project uses the second design, because no part of it can control Docker. It is also written in Go, and its attack tests passed on the VPS on 2026-12-25. Its `internal/runner`, `internal/sandbox` and `deploy/runner` are the starting point. Features not needed here, such as live programs, are removed.

The price is lower capacity. Docker delays restarts of containers that lived less than ten seconds, so each runner stays at least that long. Four runners then handle at most about 20 to 24 runs a minute.

### Runner image

One image with Go 1.27 and Eclipse Temurin JDK 21, so any runner can take any job. It includes a filled Go build cache, because compiling the standard library for each run would be too slow.

The commands are fixed, and visitors can't influence them:

| Language | Compile | Run |
|---|---|---|
| Java | `javac -d <out> <files>` | `java -XX:+UseSerialGC -XX:TieredStopAtLevel=1 -Xmx256m -cp <out> Main` |
| Go | `go build -o <out> .` | `<out>` |
| Java tests | `javac -cp <junit> -d <out> <files>` | `java <the same options> -jar <junit> execute --class-path <out> --scan-class-path` |
| Go tests | `go test -c -vet=off -o <out> .` | `<out> -test.v` |

JUnit is in the image, because nothing can be downloaded during a run.

### Run API

`POST /api/runs`

```json
{
  "language": "go",
  "files": [{ "path": "main.go", "content": "package main ..." }]
}
```

With `"mode": "test"`, the server runs the tests in the files instead of a program. It then needs a test file, `*_test.go` or `*Test.java`, instead of the main file. A failing test ends as `runtime_error`, and the test report is the output.

The answer is a stream with one JSON object per line (`application/x-ndjson`), so the page can show whether the run is in line or running:

```json
{"event": "waiting", "ahead": 2}
{"event": "running"}
{"event": "result", "status": "compile_error", "stdout": "", "stderr": "./main.go:7:2: undefined: x", "exitCode": 1, "durationMs": 840, "truncated": false}
```

The last line is always `result`, or `unavailable` when no runner took the job in time or the runner was lost. A finished run is a `result` even when the visitor's program fails. The program's output comes all at once, at the end.

`status` is `success`, `compile_error`, `runtime_error`, `timeout` or `memory_limit`. `exitCode` is `null` when the program was stopped. A program that prints too much ends as `runtime_error` with `truncated: true`.

Requests that never get in line are refused with a normal HTTP error:

| HTTP status | When |
|---|---|
| `400` | Unknown language, bad file path, missing main file or too many files |
| `413` | Request too large |
| `429` | Visitor limit reached. `Retry-After` says when to try again |
| `503` | Line full, or runs are switched off |

Errors use `application/problem+json`. `GET /api/health` reports whether runs are on or off, and the number of ready runners.

**Input rules:** 1 to 8 files and 64 KB in total. Paths are unique and at most one folder deep. Folder names use lowercase letters and digits. Files end in `.java` or `.go`, matching the language. The runner creates `go.mod` itself.

If the visitor closes the page, a waiting job is dropped and a running one is stopped.

### Limits

Starting values, all configurable. They must be confirmed on the VPS before launch.

| Limit | Value |
|---|---|
| Runs at the same time | 1 |
| Line | 10 waiting, 20 seconds at most |
| Time per run, including compilation | 15 seconds |
| Memory per run | 400 MB for the program and its files. The container has 512 MB and no swap |
| CPU per run | 1 vCPU |
| Processes and threads | 128 |
| Output | 64 KB, then the program is stopped |
| Runs per visitor | 20 in 5 minutes, and 2 in line at once |

One visitor means one IPv4 address or one IPv6 /64 network.

**Memory budget:** web 64 MB, api 128 MB, one working runner 512 MB and three waiting runners at about 45 MB each. That is about 840 MB. On 2026-12-24, the VPS had 5.5 GB available.

### Sandbox rules

- gVisor (`runsc`) is required in production. A runner refuses to work without it.
- Visitors' code has no network except its own loopback address, and can't see the supervisor.
- Ordinary user, read-only system, no capabilities, `no-new-privileges`, and a restricted system call list.
- Files exist only in memory. Each job gets a new container.
- No host folders, Docker socket or secrets are reachable from visitors' code.
- An off switch (`API_RUNS=off`) stops all runs. The site then shows lessons without Run buttons and explains why.

### Speed

Measured on the development laptop on 2026-12-27, for one small program including container start, compilation and run (three runs each, median):

| | Docker default | gVisor |
|---|---|---|
| Java 21 | 1.4 s | 2.2 s |
| Go 1.27 | 0.6 s | 1.4 s |

Waiting runners have already started, so that part of the time disappears. The VPS is slower: the Go course's tests took roughly twice as long there. The VPS has not been measured for this project.

### Privacy

No accounts, cookies or trackers. Submitted code is never logged or stored after the run. Visitor addresses are kept only in memory, for the limits. The project's own logs contain no full IP addresses.

## Environments

| | Development | Production |
|---|---|---|
| Frontend | Vite dev server with live reload | Static build in the web container |
| Runner | gVisor, or Docker's default if `RUNNER_RUNTIME=runc` is set | gVisor required |
| Images | Built locally | Built by GitHub Actions, tagged with the commit SHA, and pulled from GitHub Container Registry |
| Open ports | `127.0.0.1` only | web only, on `127.0.0.1:3300` |

The VPS's own nginx already serves other sites and handles HTTPS with Certbot, so this project's nginx sits behind it. Ports 3200 and 8088 are used by the other courses' configurations. Before the first deployment, check that 3300 and the internal network `10.213.78.0/28` are free on the VPS.

## Branches and Delivery

The code is in a public GitHub repository, which the owner creates and pushes.

```
feature/<task> ──> dev ──(owner merges)──> main ──> CI ──> images ──> VPS
```

- Each task gets its own branch from `dev`. When its criteria are met and all checks pass, it is merged into `dev`.
- **CI** runs on every push to `dev` and `main` and on every pull request: linters, type checks, tests, builds and the lesson check.
- **Merging `dev` into `main` releases the site.** After CI passes, GitHub Actions builds the images and asks the VPS to release that commit. There is no further approval step, so only the owner merges into `main`.
- Deployment stays off, through the repository variable `DEPLOY_ENABLED`, until the VPS is ready.
- The deployment key can do one thing on the VPS: release a commit of this project. If a release doesn't become healthy, the VPS returns to the previous one.

The workflows and scripts of the design patterns project are the starting point.

## Tech Stack

Exact versions are pinned in lockfiles and image tags. If two tools conflict, use the newest versions that work together.

| Area | Choice |
|---|---|
| Frontend | React 19, TypeScript 6, Vite 8, Tailwind CSS 4, shadcn/ui, React Router 8 |
| Editor | CodeMirror 6 with its Java and Go language packages |
| Lesson text | Markdown, rendered with `react-markdown` |
| Backend | Go 1.27, standard library (`net/http`, `log/slog`) |
| Languages in lessons | Go 1.27, Java 21 LTS |
| Sandbox | Docker with gVisor |
| Tests | Go's `testing`, Vitest, React Testing Library, Playwright |
| Deployment | Docker Compose, nginx, GitHub Actions, GitHub Container Registry |

- TypeScript 7 is out, but the design patterns project found on 2026-12-26 that `typescript-eslint` doesn't support it yet.
- Java 21 is an LTS version, and the one the owner already uses locally and in the design patterns project. It includes virtual threads, records, sealed types and pattern matching, which the comparisons need.
- There is no database in V1. Nothing on the server needs to be stored.

## Commands

Run them from the folder named in each comment.

```bash
# Everything, development (from the project root)
docker compose -f compose.yaml -f compose.dev.yaml up --build

# Everything, production (run on the VPS by the deployment script)
docker compose -f compose.yaml -f compose.prod.yaml up -d --wait

# Frontend (from web/)
npm ci
npm run dev
npm run build
npm run lint
npm run typecheck
npm test -- --run
npm run e2e

# Backend (from server/)
go build ./...
go vet ./...
go test -race ./...

# Run every lesson and compare its output (from server/)
go run ./cmd/lessoncheck ../content/lessons

# Attack the sandbox (from the project root)
./tests/sandbox/check.sh
```

## Project Structure

```
content/lessons/        Lesson text, Java and Go code, expected output
projects/url-shortener/ The complete guided project (M3)
web/                    React app
  src/components/       Shared components, including shadcn/ui
  src/features/         lesson, runner, progress, theme
  src/pages/            Home and lesson pages
  e2e/                  Playwright tests
server/                 Go module
  cmd/api/              Web API
  cmd/runner/           Supervisor inside each runner container
  cmd/lessoncheck/      Checks every lesson
  internal/             runs, queue, limit, sandbox, runner
deploy/                 nginx, Dockerfiles, runner image and deployment files
tests/sandbox/          Attacks on the sandbox
docs/                   Spec, intent, decisions, tasks and deployment guide
.github/workflows/      CI and deployment
```

## Code Style

**Go:** `gofmt`, small packages, errors wrapped with context, `context.Context` as the first parameter, and interfaces defined where they are used. The backend is also an example for someone learning Go, so clear code beats clever code.

```go
// Submit puts a job in line and waits for its result.
func (q *Queue) Submit(ctx context.Context, job Job) (Result, error) {
	select {
	case q.waiting <- struct{}{}:
		defer func() { <-q.waiting }()
	default:
		return Result{}, ErrQueueFull
	}

	result, err := q.runner.Run(ctx, job)
	if err != nil {
		return Result{}, fmt.Errorf("run %s job: %w", job.Language, err)
	}
	return result, nil
}
```

**TypeScript:** strict mode, no `any`, function components, named exports. Components use `PascalCase.tsx`, and other files `camelCase.ts`. API responses are checked before use.

```tsx
type RunButtonProps = {
  language: Language;
  isRunning: boolean;
  onRun: (language: Language) => void;
};

export function RunButton({ language, isRunning, onRun }: RunButtonProps) {
  return (
    <Button disabled={isRunning} onClick={() => onRun(language)}>
      {isRunning ? "Running…" : `Run ${languageNames[language]}`}
    </Button>
  );
}
```

**Lesson code** follows each language's own conventions. Comments explain only what is new to a Java developer.

## Testing Strategy

| Level | Covers | Where |
|---|---|---|
| Go unit tests | Input rules, line, visitor limits, result mapping | Next to the code |
| Go integration tests | The api with a real runner: success, compile error, crash, timeout, memory limit, large output | `server/` |
| Lesson check | Every program compiles and runs. Its output matches the expected file, or the same lines in any order if `output: varies` | `cmd/lessoncheck` |
| Frontend tests | Running, output states, reset, progress, blocked `localStorage` | Next to the code |
| End-to-end tests | Open, edit, run, reset and finish a lesson, on desktop and phone sizes | `web/e2e/` |
| Accessibility | Automatic checks of both pages in both themes, plus a keyboard walkthrough | `web/e2e/` |
| Sandbox attacks | Network, host files, other containers, supervisor, and floods of memory, processes, files and output | `tests/sandbox/` |

New behavior starts with a failing test. There is no overall coverage target, but input rules, the line, visitor limits and result mapping need tests for every branch. The sandbox attacks run after each change to the runner and after gVisor or Docker updates, both locally and on the VPS.

## Boundaries

**Always**

- Run the affected tests, linters and lesson check before calling work done.
- Treat submitted code, file names and program output as hostile. Show output as plain text only.
- Keep limits in one place, and test them.
- Update this spec first when a decision changes.

**Ask first**

- Anything that touches the VPS, including deployments and its nginx or Docker settings
- New dependencies beyond the tech stack
- Changes to sandbox rules, limits or the system call list
- A database, accounts, cookies or analytics
- Pushing to GitHub, and merging into `main`, because that releases the site

**Never**

- Run visitors' code in the api or web container, or in production without gVisor
- Give any container the Docker socket
- Log or store submitted code
- Commit secrets
- Remove or weaken a failing test to make it pass
- Copy lessons from other tutorials

## Success Criteria

### M1: First five lessons

- [x] One command starts the whole site locally.
- [x] All five lessons show the explanation, both programs and both outputs on one page at 1,440 px.
- [x] Both programs can be edited, run and reset in all five lessons.
- [x] Compile errors, crashes, timeouts and memory limits each show a clear message.
- [x] The lesson check passes for all ten programs.
- [x] All sandbox attacks are contained locally, and the next run after each attack works.
- [x] The owner has studied all five lessons and approved the format.

### M2: Launch

- [x] All 28 lessons are published and pass the lesson check.
- [x] All sandbox attacks are contained on the VPS, and no other container there restarts.
- [x] With an empty line, 95% of runs of unedited lesson code finish within 6 seconds on the VPS.
- [x] With 10 visitors running code at once, every request gets a result or a clear "busy" message, and the VPS's other sites keep responding.
- [x] The 21st run within 5 minutes from one address gets `429`.
- [x] Explanations and code stay readable while the api is stopped.
- [x] Automatic accessibility checks find no WCAG 2.2 AA violations, and every feature works with the keyboard.
- [x] The site is available over HTTPS at `golang-for-java-developers.imans.dev`.
- [x] Merging `dev` into `main` releases the new version without manual steps on the VPS.
- [x] Going back to the previous version has been tried once.

### M3: URL shortener

- [x] `docker compose up` in `projects/url-shortener/` starts the app and its database.
- [x] A shortened URL redirects, and still does after a restart.
- [ ] The owner has built the app by following the steps.

### M4: Build a web app

Approved on 2026-12-31. The second guided project, a photo gallery in 72 chapters, has [its own spec](SPEC-web-app.md) with the success criteria.

### M5: Test a Go program

Approved on 2027-01-01. The third guided project, about testing, has 51 chapters and [its own spec](SPEC-testing.md) with the success criteria.

## Out of Scope (Deferred)

| Idea | Why not now |
|---|---|
| Checked exercises | Not wanted. Reading, editing and running is enough. The only exception is the [bug hunts](SPEC-testing.md#bug-hunts) of the testing course, which run on the reader's computer |
| Accounts and progress on several devices | Needs a database and personal data |
| PHP or Python comparisons | Would dilute the focus on Java |
| Running the full URL shortener in the browser | Needs a network and a database in the sandbox |
| Program input and live output | Lessons don't need it, and it makes the runner more complex |
| External Go modules or Maven packages in runs | Needs internet access or a much larger image |
| Remembering results of unedited code | Could save much CPU time. Decide after measuring on the VPS |
| Sharing edited code by link | Needs storage and handling of abuse |
| Other interface languages | English only for now |

## Risks

| Risk | Response |
|---|---|
| Visitors' code escapes and reaches the VPS | gVisor, no Docker access, attack tests on the VPS, and an off switch. A flaw in gVisor itself remains possible |
| Several courses run code on the same 2 vCPUs | One run at a time here, CPU limits, and a load test next to the other sites |
| Java is too slow on the VPS | Measure on the VPS early in M2, before writing the remaining lessons |
| Writing 28 lessons stalls the project | Approve the format after five, then write one section at a time |
| Wrong or unidiomatic lessons teach bad habits | Lesson check, official Go documentation, and a review of each lesson |

## Settled Questions

Answered by the owner on 2026-12-27.

1. **Repository:** public, on GitHub. The owner pushes it.
2. **Deployment:** automatic when `dev` is merged into `main`. Each task has its own feature branch, merged into `dev` when done.
3. **VPS:** the same one as the other two courses. Lessons therefore use Java 21, like the design patterns project.
