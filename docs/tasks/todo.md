# Tasks: Golang for Java Developers — V1

Order, decisions and risks: [plan.md](plan.md). Requirements: [SPEC.md](../SPEC.md).

**A task is done only when** all its criteria are met, linters, type checks and tests pass for the code it touched, the spec still matches what was built, and its branch is merged into `dev`.

**[You]** marks tasks that need the owner's action or access. Sizes: **S** is 1 to 2 files, **M** is 3 to 5. Generated files, lockfiles and small test data don't count.

## Phase 1: First run

### [x] T1: Set up the repository [You: GitHub]
Initialize Git with the branches `main` and `dev`, and connect it to a public GitHub repository.
- [x] The first commit on `main` contains the docs, `README.md` and `.gitignore`. `dev` starts from it.
- [x] `.env`, build output and dependency folders are ignored.
- [x] Both branches are on GitHub, in a public repository.

**Verify:** `git status --short` prints nothing, `git check-ignore .env web/node_modules web/dist` lists all three, and `git ls-remote --heads origin` shows both branches.
**Depends on:** none · **Size:** S · **Files:** `.gitignore`, `README.md`

### [x] T2: Define jobs and their input rules
Create the Go module, and the types for a job and its result with every input rule from the spec.
- [x] Valid Java and Go jobs are accepted, including files one folder deep.
- [x] Each rule has a test that breaks it: language, number of files, total size, duplicate paths, bad paths such as `../x.go`, wrong extension, and missing main file.
- [x] The compile and run commands come only from the language, never from the request.

**Verify:** `cd server && go vet ./... && go test -race ./internal/job/`
**Depends on:** T1 · **Size:** S · **Files:** `server/go.mod`, `server/internal/job/job.go`, `job_test.go`

### [x] T3: Build the runner image
Create one image with Go 1.27, JDK 21 and a filled Go build cache.
- [x] A small Java and a small Go program compile and run in it without a network, as an ordinary user, with a read-only system.
- [x] Both also work with `--runtime=runsc`, 512 MB of memory and 128 processes.
- [x] A Go program that uses `fmt`, `sync`, `net/http` and `encoding/json` compiles within 5 seconds on the development computer.

**Verify:** `docker build -t gfj-runner:local -f deploy/runner/Dockerfile . && deploy/runner/test.sh`
**Depends on:** T1 · **Size:** M · **Files:** `deploy/runner/Dockerfile`, `deploy/runner/test.sh`, `deploy/runner/testdata/`, `.dockerignore`

### [x] T4: Add the queue
Hold waiting jobs in the api, and hand each one to a runner that asks for work.
- [x] One job runs at a time and 10 can wait. The next is refused, and a job that waits longer than 20 seconds ends as `unavailable`.
- [x] A visitor who leaves removes a waiting job. A runner that goes silent for 5 seconds ends its job.
- [x] Runner requests without the right secret are refused.

**Verify:** `cd server && go test -race ./internal/queue/`
**Depends on:** T2 · **Size:** M · **Files:** `server/internal/queue/queue.go`, `runners.go`, `client.go`, `queue_test.go`

### [x] T5: Run one job in the supervisor
Write the program that takes one job, compiles and runs it, reports the result and exits.
- [x] Working code, a compile error and a crash end as `success`, `compile_error` and `runtime_error` for both languages, with the right output and exit code.
- [x] The supervisor creates `go.mod` for Go jobs.
- [x] It exits after one job, and stays at least 10 seconds in total.

**Verify:** `cd server && go test -race ./internal/runner/` (uses the local Go and Java)
**Depends on:** T3, T4 · **Size:** M · **Files:** `server/cmd/runner/main.go`, `server/internal/runner/runner.go`, `commands.go`, `runner_test.go`

### [x] T6: Add the run API
Offer `POST /api/runs` and `GET /api/health`.
- [x] The answer streams `waiting`, `running` and `result` lines as they happen.
- [x] Bad input, a request that is too large and a full line return `400`, `413` and `503` as `application/problem+json`.
- [x] Logs contain no submitted code and no full IP addresses, and a test proves it.

**Verify:** `cd server && go test -race ./internal/web/ ./cmd/api/`
**Depends on:** T4 · **Size:** M · **Files:** `server/cmd/api/main.go`, `main_test.go`, `server/internal/web/web.go`, `runs.go`, `runs_test.go`

### [x] T7: Start the backend with Compose
Run the api and four runners together for development.
- [x] One command starts everything. `/api/health` reports four ready runners.
- [x] The runners use gVisor unless `RUNNER_RUNTIME=runc` is set. They are only on an internal network without internet access, and no container has the Docker socket.
- [x] A Java and a Go job sent with `curl` return the expected output, five times in a row.

**Verify:** `docker compose -f compose.yaml -f compose.dev.yaml up --build --wait && tests/smoke.sh`
**Depends on:** T5, T6 · **Size:** M · **Files:** `compose.yaml`, `compose.dev.yaml`, `deploy/api/Dockerfile`, `deploy/runner/Dockerfile`, `tests/smoke.sh`, `.env.example`

### Checkpoint A: first run
- [x] Java and Go run through the API inside gVisor.
- [x] All server tests pass.

## Phase 2: Safe runs

### [x] T8: Separate visitors' code from the supervisor
Start each program with its own network, process list and user inside the container.
- [x] The program can't see or stop the supervisor, reach the api, or find the runner secret.
- [x] It can still open a server on `127.0.0.1` and call it.
- [x] In production mode, the runner refuses to work without gVisor. Only the development setup allows it.

**Verify:** `tests/smoke.sh`, and `cd server && go test -race ./internal/runner/`
**Depends on:** T7 · **Size:** M · **Files:** `server/internal/runner/inside.go`, `protect.go`, `loopback.go`, `inside_test.go`, `deploy/runner/seccomp.json`, `compose.yaml`, `tests/programs/`

### [x] T9: Enforce the run limits
Stop programs that use too much time, memory, output or too many processes.
- [x] An endless loop ends as `timeout` after 15 seconds, including compilation.
- [x] A Java and a Go program that fill the memory both end as `memory_limit`.
- [x] Output stops at 64 KB with `truncated: true`, and nothing from a stopped program keeps running.

**Verify:** `cd server && go test -race ./internal/runner/ && ../tests/smoke.sh limits`
**Depends on:** T8 · **Size:** M · **Files:** `server/internal/runner/limits.go`, `limits_test.go`, `execute.go`, `tests/smoke.sh`, `tests/programs/`

### [x] T10: Attack the sandbox
Write the attack tests, and make them easy to run on the VPS as well.
- [x] Attacks on the internet, the host, other containers, the api, host files, the supervisor and the Docker socket all fail.
- [x] Floods of memory, processes, files and output are stopped by their limits, and the next run works.
- [x] With the separation from T8 removed on purpose, the test reports a failure.

**Verify:** `./tests/sandbox/check.sh` passes locally with gVisor.
**Depends on:** T9 · **Size:** M · **Files:** `tests/sandbox/sandbox_test.go`, `attacks/probe.go`, `check.sh`, `compose.yaml`, `docs/decisions/001-sandbox.md`

### [x] T11: Limit each visitor
Count runs per IPv4 address or IPv6 /64 network.
- [x] The 21st run within 5 minutes, and a third run in line at once, get `429` with `Retry-After`.
- [x] The visitor's address comes from the proxy header only when the setting for it is on.
- [x] Addresses stay in memory only, and old entries are removed.

**Verify:** `cd server && go test -race ./internal/limit/ ./internal/web/`
**Depends on:** T6 · **Size:** M · **Files:** `server/internal/limit/limit.go`, `limit_test.go`, `server/internal/web/runs.go`, `web.go`, `server/cmd/api/main.go`, `compose.dev.yaml`

### [x] T12: Add the off switch
Let one setting stop all runs without stopping the site.
- [x] With runs switched off, `POST /api/runs` returns `503`, and `/api/health` says that runs are off.
- [x] The api starts and stays healthy without any runner.

**Verify:** `cd server && go test -race ./internal/web/`
**Depends on:** T7 · **Size:** S · **Files:** `server/internal/web/web.go`, `runs.go`, `server/cmd/api/main.go`, `compose.yaml`, `.env.example`

### Checkpoint B: runs are safe locally
- [x] Every attack is contained, and the next run after each one works.
- [x] The owner has read `docs/decisions/001-sandbox.md`, including what risk remains. Accepted on 2026-12-27.

## Phase 3: Lesson page

### [x] T13: Create the web app
Set up React, TypeScript, Vite, Tailwind CSS, shadcn/ui, React Router, ESLint and Vitest.
- [x] Two empty pages exist: `/` and `/lessons/:slug`. Unknown addresses show a "not found" page.
- [x] TypeScript runs in strict mode, and `any` is a lint error.
- [x] `lint`, `typecheck`, `test` and `build` all pass.

**Verify:** `cd web && npm ci && npm run lint && npm run typecheck && npm test -- --run && npm run build`
**Depends on:** T1 · **Size:** M · **Files:** `web/package.json`, `vite.config.ts`, `eslint.config.js`, `src/App.tsx`, `src/App.test.tsx`

### [x] T14: Add CI [You: push]
Check every pull request and every push to `dev` and `main` on GitHub.
- [x] The web and server jobs run their linters, type checks, tests and builds.
- [x] Actions are pinned to full commit SHAs, and the workflow can only read the repository.
- [x] A deliberately broken test on a trial branch makes CI fail.

**Verify:** CI is green for `dev` on GitHub.
**Depends on:** T2, T13 · **Size:** S · **Files:** `.github/workflows/ci.yml`

### [x] T15: Define the lesson format with lesson 1
Load lessons from `content/lessons/` at build time, and write "Hello, Go: program structure and variables".
- [x] Lesson 1 meets the [lesson criteria](#criteria-for-every-lesson).
- [x] A missing file, an unknown section, a duplicate slug or an incomplete header stops the build with a message that names the lesson.
- [x] Lessons are sorted by folder number.

**Verify:** `cd web && npm test -- --run lessons && npm run build`
**Depends on:** T13 · **Size:** M · **Files:** `web/src/features/lesson/lessons.ts`, `lessons.test.ts`, `content/lessons/01-hello-go/`

### [x] T16: Check every lesson automatically
Write the command that compiles and runs each lesson and compares its output.
- [x] It names the lesson and shows the difference when output doesn't match.
- [x] For `output: varies`, the same lines in another order pass, and a missing line fails.
- [x] Go code that isn't formatted with `gofmt` fails. CI runs the check.

**Verify:** `cd server && go test ./cmd/lessoncheck/ && go run ./cmd/lessoncheck ../content/lessons`
**Depends on:** T14, T15 · **Size:** M · **Files:** `server/cmd/lessoncheck/main.go`, `check.go`, `check_test.go`, `.github/workflows/ci.yml`

### [x] T17: Show a lesson
Build the page layout with the explanation, the title, and links to the previous and next lesson.
- [x] At 1,440 px, the explanation, Java and Go are next to each other, as in the spec's drawing.
- [x] Code in the explanation is highlighted, and raw HTML in lesson text isn't rendered.
- [x] The page title and headings match the lesson, and an unknown slug shows "not found".

**Verify:** `cd web && npm test -- --run`, and look at `/lessons/hello-go` in the browser.
**Depends on:** T15 · **Size:** M · **Files:** `web/src/pages/LessonPage.tsx`, `LessonPage.test.tsx`, `web/src/features/lesson/Explanation.tsx`, `LessonNavigation.tsx`

### [x] T18: Add the code editors
Show each language in a CodeMirror editor.
- [x] Java and Go code is highlighted and can be edited, and lines are numbered.
- [x] Lessons with several files show file tabs, and switching between them keeps edits.
- [x] Tab indents, and Escape followed by Tab leaves the editor.

**Verify:** `cd web && npm test -- --run`, and edit both programs in the browser.
**Depends on:** T17 · **Size:** M · **Files:** `web/src/features/editor/CodeEditor.tsx`, `FileTabs.tsx`, `CodePanel.tsx`, `CodePanel.test.tsx`

### [x] T19: Start the whole site with one command
Add the web app to the development Compose setup.
- [x] `docker compose -f compose.yaml -f compose.dev.yaml up --build` serves the site on `127.0.0.1`.
- [x] Changes to the web app and lessons appear without a restart.
- [x] `/api` reaches the api from the page, and streamed lines arrive one by one.

**Verify:** start from a clean checkout, following only `README.md`.
**Depends on:** T7, T13 · **Size:** M · **Files:** `compose.dev.yaml`, `deploy/web/Dockerfile.dev`, `web/vite.config.ts`, `README.md`

### [x] T20: Run code from the page
Connect the Run buttons and show the output below each editor.
- [x] The panel shows waiting, running and the result with its duration.
- [x] Compile errors, crashes, timeouts, memory limits, cut output, `429`, `503` and a lost connection each show a clear message.
- [x] Output appears as plain text, and a program that prints HTML proves it in a test.

**Verify:** `cd web && npm test -- --run`, and run lesson 1 in both languages in the browser.
**Depends on:** T18, T19 · **Size:** M · **Files:** `web/src/features/runner/runApi.ts`, `useRun.ts`, `OutputPanel.tsx`, `runApi.test.ts`, `OutputPanel.test.tsx`

### [x] T21: Run both languages together
Add **Run both** and the keyboard shortcut.
- [x] Each result appears as soon as it is ready, and one failing doesn't hide the other.
- [x] `Ctrl+Enter` or `Cmd+Enter` runs the focused editor.
- [x] A second click while a run is active does nothing, and leaving the page cancels it.

**Verify:** `cd web && npm test -- --run`
**Depends on:** T20 · **Size:** M · **Files:** `web/src/features/runner/RunBothButton.tsx`, `RunBothButton.test.tsx`, `useRun.ts`, `web/src/pages/LessonPage.tsx`

### [x] T22: Save edits and add Reset
Keep edited code in the browser, and let the learner go back to the original.
- [x] Edits are still there after a reload. Unedited lessons store nothing.
- [x] Reset asks for confirmation only when there are edits, and affects one language.
- [x] Everything else works when `localStorage` is blocked, full or damaged.

**Verify:** `cd web && npm test -- --run`
**Depends on:** T18 · **Size:** M · **Files:** `web/src/lib/storage.ts`, `storage.test.ts`, `web/src/features/editor/useSavedCode.ts`, `ResetButton.tsx`, `CodePanel.tsx`

### [x] T23: Add the home page and progress
List the lessons, remember finished ones, and offer to continue.
- [x] Lessons are grouped by section, and finished ones are marked.
- [x] The button says "Start" on the first visit, and later continues with the last lesson opened.
- [x] "Mark as done" can be undone, and the lesson menu shows the same marks.

**Verify:** `cd web && npm test -- --run`
**Depends on:** T17, T22 · **Size:** M · **Files:** `web/src/pages/HomePage.tsx`, `HomePage.test.tsx`, `web/src/features/progress/useProgress.ts`, `LessonMenu.tsx`, `DoneButton.tsx`

### [x] T24: Support small screens
Make the lesson page work below 1,024 px.
- [x] The explanation comes first, and Java and Go become two tabs.
- [x] Nothing scrolls sideways at 375 px except code.
- [x] Switching tabs keeps edits, output and active runs.

**Verify:** `cd web && npm test -- --run`, and use the page at 375, 768 and 1,440 px.
**Depends on:** T21, T22 · **Size:** S · **Files:** `web/src/pages/LessonPage.tsx`, `web/src/features/lesson/LessonLayout.tsx`

### [x] T25: Add light and dark themes
Follow the system until the visitor chooses.
- [x] The choice is remembered, and the page doesn't flash in the wrong theme while loading.
- [x] Text, editors and output meet WCAG AA contrast in both themes.

**Verify:** `cd web && npm test -- --run`, and check both themes in the browser.
**Depends on:** T20 · **Size:** M · **Files:** `web/src/features/theme/useTheme.ts`, `ThemeButton.tsx`, `ThemeButton.test.tsx`, `web/src/index.css`, `web/index.html`

### Criteria for every lesson

These apply to T15, T26–T29 and T40–T62. Each lesson is one folder in `content/lessons/`, and counts as size S.

- [ ] It has all four parts: the task, how Go does it (150 to 400 words), watch out for, and one to three things to try.
- [ ] Both programs solve the same task, are idiomatic, use only the standard library, and stay under about 60 lines.
- [ ] Every claim about Go has been checked against the official documentation, and the suggested changes have been tried.

**Verify:** `cd server && go run ./cmd/lessoncheck ../content/lessons`, then read and run the lesson in the browser.

### [x] T26: Lesson 7, slices compared with `ArrayList`
Task: keep a list of daily step counts, add days, and take the last week. Watch out for: slices that share memory, and forgetting to use what `append` returns.
**Depends on:** T16

### [x] T27: Lesson 9, structs and methods instead of classes
Task: a bank account with deposits and a printed statement. Watch out for: copies on assignment, and constructors that are ordinary functions.
**Depends on:** T16

### [x] T28: Lesson 17, errors instead of exceptions
Task: read an age from text and refuse impossible values. Watch out for: ignored errors, and using `panic` like `throw`.
**Depends on:** T16

### [x] T29: Lesson 21, goroutines and channels: a first look
Task: ask three slow weather stations at once and collect the answers. Java uses virtual threads. Watch out for: `main` ending early, and blocked channels.
**Depends on:** T16

### [x] T30: Test the site end to end
Cover the main journeys in a real browser, against the running development setup.
- [x] Open, edit, run, reset and finish a lesson, on desktop and phone sizes.
- [x] Automatic accessibility checks find no WCAG 2.2 AA violations on both pages in both themes.
- [x] One journey uses only the keyboard.

**Verify:** `cd web && npm run e2e`
**Depends on:** T21, T23, T24, T25 · **Size:** M · **Files:** `web/playwright.config.ts`, `web/e2e/lesson.spec.ts`, `home.spec.ts`, `accessibility.spec.ts`

### Checkpoint C: milestone M1 [You]
- [x] Every M1 criterion in the spec is met.
- [x] The owner has studied all five lessons and approved the format. Requested changes are in the spec and in all five lessons.
- [x] **Stop here until the owner approves.**

## Phase 4: Release pipeline

### [x] T31: Build the production web image
Serve the built site with nginx, and pass `/api` to the api.
- [x] Lesson addresses work after a reload, and lessons stay readable while the api is stopped.
- [x] Oversized requests and too many requests are refused, and streamed lines aren't held back.
- [x] A strict Content Security Policy is sent, and logs contain only shortened IP addresses.

**Verify:** build the image and run `deploy/test-stack.sh` against it.
**Depends on:** Checkpoint C · **Size:** M · **Files:** `deploy/web/Dockerfile`, `nginx.conf`, `security-headers.conf`, `deploy/test-stack.sh`

### [x] T32: Add the production Compose setup
Use prebuilt images, limits and one local port.
- [x] Only `127.0.0.1:3300` is open. The runners require gVisor.
- [x] Each service has a memory limit, a read-only system, no capabilities, health checks and log rotation.
- [x] It doesn't start without `IMAGE_TAG` and the runner secret.

**Verify:** build and start it locally, then run `deploy/test-stack.sh http://127.0.0.1:3300`.
**Depends on:** T31 · **Size:** S · **Files:** `compose.prod.yaml`, `.env.example`

### [x] T33: Test the production setup in CI
Run the end-to-end tests and the sandbox attacks on GitHub.
- [x] CI installs gVisor, builds the production images and runs the end-to-end tests against them.
- [x] The sandbox attacks run in their own job.
- [x] A failure keeps the container logs and the Playwright report.

**Verify:** CI is green for `dev`.
**Depends on:** T10, T30, T32 · **Size:** S · **Files:** `.github/workflows/ci.yml`, `.github/actions/setup-gvisor/action.yml`

### [x] T34: Write the release script
Release one commit on the VPS, and return to the previous one if it isn't healthy.
- [x] It accepts only a full commit SHA that is on `main`.
- [x] If the new version doesn't become healthy, the previous one runs again and the script fails.
- [x] Two releases can't run at the same time.

**Verify:** `deploy/test-deploy.sh` covers all three.
**Depends on:** T32 · **Size:** S · **Files:** `deploy/deploy.sh`, `deploy/test-deploy.sh`

### [x] T35: Release automatically from `main`
Add the workflow that builds, uploads and releases after CI passes on `main`.
- [x] It does nothing until `DEPLOY_ENABLED` is `true`.
- [x] Only commits that passed CI on `main` are released. An earlier one can be released by hand.
- [x] Only the release job, limited to `main`, can read the deployment secrets.

**Verify:** merging into `main` with the variable unset starts no release job. This was never seen, because the variable was already `true` at the first merge on 2026-12-27. That merge released the site.
**Depends on:** T33, T34 · **Size:** S · **Files:** `.github/workflows/deploy.yml`

### [x] T36: Measure the sandbox on the VPS [You]
Run the attacks and time real runs before more is built on top. This can be done any time after Checkpoint B, at a quiet time for the other sites.
- [x] All attacks are contained, and no other container restarts.
- [x] The times of 20 Java and 20 Go runs are recorded. 95% finish within 6 seconds.
- [x] Port 3300 and the network `10.213.78.0/28` are free.

**Verify:** the results are in `docs/decisions/001-sandbox.md`.
**Depends on:** T10, Checkpoint B · **Size:** S · **Files:** `tests/sandbox/check.sh`, `docs/decisions/001-sandbox.md`

### [x] T37: Prepare the VPS [You]
Write the deployment guide, and set up everything a first release needs.
- [x] The restricted deployment key answers anything but a commit SHA with an error, and opens no shell.
- [x] The VPS's nginx has the new site with HTTPS, and the other sites still work.
- [x] The GitHub environment `production` is limited to `main` and has its secrets. `main` requires CI.

**Verify:** follow `docs/deployment.md` from start to end. The domain then answers over HTTPS with an nginx error, because nothing is released yet.
**Depends on:** T34, T35, T36 · **Size:** S · **Files:** `docs/deployment.md`, `deploy/nginx/host-site.conf`

### Checkpoint D: ready to release
- [x] The sandbox is safe and fast enough on the VPS. If not, agree on a response before T38.
- [x] CI is green, and the release workflow is in place. The owner switched it on during T37, on 2026-12-27.

## Phase 5: Remaining lessons

### [x] T38: Write the lesson guide
Record what the first five lessons taught us, so the others stay consistent.
- [x] It explains the format, the tone, how to choose a task, and how to compare fairly with Java.
- [x] It includes a checklist and an empty template.

**Verify:** write T40 by following only the guide, and fix what was unclear.
**Depends on:** Checkpoint C, T36 · **Size:** S · **Files:** `docs/lesson-guide.md`

### [x] T39: Support test lessons
Add a fixed `test` command for lesson 28: `go test` for Go, and JUnit for Java.
- [x] A lesson chooses it with `mode: test` in its header, and the request with `"mode": "test"`. The spec is updated first.
- [x] A failing test ends as `runtime_error` and shows the test report.
- [x] JUnit is in the image, and nothing is downloaded during a run.

**Verify:** `cd server && go test -race ./... && ../tests/smoke.sh test-mode`
**Depends on:** T16, T20, Checkpoint C · **Size:** M · **Files:** `server/internal/job/job.go`, `server/internal/runner/commands.go`, `deploy/runner/Dockerfile`, `server/cmd/lessoncheck/check.go`, `web/src/features/lesson/lessons.ts`

The [criteria for every lesson](#criteria-for-every-lesson) apply to T40–T62. All depend on T38. The owner reviews each section. On 2026-12-27 the owner asked to continue without waiting for these reviews, so they can happen after the next section has started, and T38 no longer waits for T36.

### Basics

| Done | Task | Lesson | Must explain |
|---|---|---|---|
| [x] | T40 | 2. Types, conversions and zero values | No implicit conversions, and every variable has a value |
| [x] | T41 | 3. Constants and `iota` | Untyped constants, and `iota` compared with `enum` |
| [x] | T42 | 4. `if`, `switch` and `for` | One loop keyword, and no fall-through in `switch` |
| [x] | T43 | 5. Functions and multiple return values | Several results instead of a small result class |
| [x] | T44 | 6. Strings, bytes and runes | `len` counts bytes, and `range` gives runes |
| [x] | T45 | 8. Maps compared with `HashMap` | The "comma ok" form, and random order |

- [ ] **Review:** the owner has approved the Basics section.

### Go's way of modeling

| Done | Task | Lesson | Must explain |
|---|---|---|---|
| [x] | T46 | 10. Pointers | Java references compared with explicit pointers |
| [x] | T47 | 11. Value and pointer receivers | Which one to choose, and changes that get lost |
| [x] | T48 | 12. Interfaces without `implements` | Implicit implementation, and small interfaces |
| [x] | T49 | 13. Embedding instead of inheritance | Embedding isn't a subtype relationship |
| [x] | T50 | 14. Packages and visibility | Capital letters instead of `public`. Uses several files |
| [x] | T51 | 15. Generics | Constraints, and no type erasure as in Java |
| [x] | T52 | 16. Closures and function values | Captured variables can change, unlike in Java |

- [ ] **Review:** the owner has approved this section.

### Errors and cleanup

| Done | Task | Lesson | Must explain |
|---|---|---|---|
| [x] | T53 | 18. Wrapping and inspecting errors | `%w`, `errors.Is` and `errors.As` compared with causes |
| [x] | T54 | 19. `defer`, `panic` and `recover` | `defer` compared with `finally` and try-with-resources |
| [x] | T55 | 20. `nil` compared with `null` | Usable `nil` slices, and an interface that holds a `nil` pointer |

- [ ] **Review:** the owner has approved this section.

### Concurrency

| Done | Task | Lesson | Must explain |
|---|---|---|---|
| [x] | T56 | 22. Buffered channels, closing and `range` | Who closes a channel, compared with `BlockingQueue` |
| [x] | T57 | 23. `select` and timeouts | Waiting for several channels at once |
| [x] | T58 | 24. Mutexes and data races | `sync.Mutex` compared with `synchronized` |
| [x] | T59 | 25. `context` and cancellation | Passing cancellation on, compared with interruption |

- [ ] **Review:** the owner has approved this section.

### Toward a web service

| Done | Task | Lesson | Must explain |
|---|---|---|---|
| [x] | T60 | 26. JSON | Struct tags. Java has no JSON support in its standard library, and the lesson says so |
| [x] | T61 | 27. HTTP handlers | `net/http` compared with the JDK's `HttpServer`, called from the same program |
| [x] | T62 | 28. Testing | Table tests compared with parameterized JUnit tests. Also depends on T39 |

- [ ] **Review:** the owner has approved this section.

### Checkpoint E: all lessons
- [x] All 28 lessons pass the lesson check, and previous and next links work across sections.

## Phase 6: Launch

### [x] T63: Close accessibility and speed gaps
Check the finished site as a whole.
- [x] The automatic checks cover all 28 lessons and find no WCAG 2.2 AA violations.
- [x] Every feature works with the keyboard, and run results are announced to screen readers.
- [x] The home page doesn't load the editor or any lesson code.

**Verify:** `cd web && npm run e2e`, plus a keyboard walkthrough.
**Depends on:** Checkpoint E · **Size:** M · **Files:** `web/e2e/accessibility.spec.ts`, `web/src/App.tsx`, and components with findings

### [x] T64: Make the first release [You]
Merge `dev` into `main`. `deploy/setup-github.sh` has switched releases on before (T37).
- [x] The site works over HTTPS at `golang-for-java-developers.imans.dev`, without manual steps on the VPS.
- [x] Visitors get separate limits, so the address arrives correctly through both nginx servers.

**Verify:** `deploy/test-stack.sh https://golang-for-java-developers.imans.dev`
**Depends on:** T37, T63 · **Size:** S · **Files:** none

### [x] T65: Test the load and tune the limits [You]
Measure the real server with several visitors, at a quiet time.
- [x] With an empty line, 95% of runs of unedited lesson code finish within 6 seconds.
- [x] With 10 visitors at once, every request gets a result or a clear "busy" message.
- [x] The VPS's other sites keep responding, and changed limits are in the spec.

**Verify:** `deploy/load-test.py`, with the results in `docs/deployment.md`.
**Depends on:** T64 · **Size:** S · **Files:** `deploy/load-test.py`, `docs/deployment.md`

### [x] T66: Rehearse a rollback and check the launch criteria [You]
- [x] The previous version was released by hand, and then the newest again.
- [x] The off switch was tried. Lessons stayed readable, and the page explained why code can't run. (The owner used the switch on the live site. The page itself was checked on a local copy of the production stack.)
- [x] Every M2 criterion in the spec is ticked.

**Verify:** go through the M2 list in the spec.
**Depends on:** T65 · **Size:** S · **Files:** `docs/SPEC.md`, `docs/deployment.md`

### Checkpoint F: milestone M2, launched
- [x] The owner confirms the launch.

## Phase 7: URL shortener

### [x] T67: Write the URL shortener spec
Turn the spec's 8-step outline into a short spec of its own.
- [x] It settles the API, the database schema, the step format on the site, and which steps have a Run button.
- [x] It covers the M3 criteria of the main spec.
- [x] The owner has approved it.

The owner approved `docs/SPEC-url-shortener.md` on 2026-12-27.

**Verify:** the owner's approval.
**Depends on:** Checkpoint F · **Size:** S · **Files:** `docs/SPEC-url-shortener.md`

### Checkpoint G: plan milestone M3
- [x] Tasks for the 8 steps are added here after T67 is approved.

### [x] T68: Codes, URL checks and storage in memory
- [x] `NewCode` returns 7 letters and digits from `crypto/rand`, without favoring any of them.
- [x] Only `http` and `https` URLs with a host and at most 2,048 characters are accepted.
- [x] The store in memory passes the tests that every store must pass, also with `-race`.

**Verify:** `cd projects/url-shortener && go test -race ./...`
**Depends on:** T67 · **Size:** M · **Files:** `projects/url-shortener/internal/link/`, `internal/memory/`

### [x] T69: Routes, JSON and errors
- [x] All four routes answer as in the spec's table, including each error.
- [x] Errors are `application/problem+json`, and never contain internal details.
- [x] A code that is already taken is replaced, at most 5 times.

**Verify:** `go test -race ./...`
**Depends on:** T68 · **Size:** M · **Files:** `projects/url-shortener/internal/web/`

### [x] T70: Storage in PostgreSQL
- [x] It passes the same tests as the store in memory, against a real database.
- [x] Without `TEST_DATABASE_URL`, these tests are skipped with a message.
- [x] Counting is right when many visits arrive at once.

**Verify:** `TEST_DATABASE_URL=… go test -race ./internal/postgres`
**Depends on:** T68 · **Size:** S · **Files:** `projects/url-shortener/internal/postgres/`, `go.mod`

### [x] T71: Start, clean shutdown, Docker Compose and CI
- [x] `docker compose up` starts the app and its database, and a link still redirects after a restart of both.
- [x] `docker compose stop` ends the app within 10 seconds, and a running request is finished.
- [x] CI runs all tests with a database, and tries the whole app.

**Verify:** `projects/url-shortener/check.sh`
**Depends on:** T69, T70 · **Size:** M · **Files:** `projects/url-shortener/main.go`, `Dockerfile`, `compose.yaml`, `README.md`, `check.sh`, `.github/workflows/ci.yml`

### [x] T72: Spring code for comparison
- [x] A small Spring Boot project with Java 21 contains every piece that the steps show.
- [x] CI compiles it and runs its tests.

**Verify:** its Maven build
**Depends on:** T69 · **Size:** M · **Files:** `projects/url-shortener-spring/`, `.github/workflows/ci.yml`

### [x] T73: Project pages on the site
- [x] `/project/<step>` shows text and code blocks with a file name and a Copy button. The Spring block can be opened with the keyboard.
- [x] Code blocks come from the real files. A missing file or region stops the build.
- [x] Steps with a Run button use the lesson page. Steps have previous and next links and a "done" mark, and the home page lists them.

**Verify:** `cd web && npm test -- --run && npm run build`
**Depends on:** T71, T72 · **Size:** L · **Files:** `web/lessonsPlugin.ts`, `web/src/features/project/`, `web/src/pages/`, `web/src/App.tsx`

### [x] T74: Steps 1 to 4
- [x] Each step's code compiles, and does something new that the reader can try.
- [x] Steps 2 and 3 run on the site and pass the lesson check.

**Verify:** the check for steps, and following the text in an empty folder
**Depends on:** T73 · **Size:** M · **Files:** `content/project/01-…` to `04-…`

### [x] T75: Steps 5 to 8
- [x] As in T74. Steps 6 and 7 run on the site.
- [x] The text says why this app shouldn't be put on the internet as it is.

**Verify:** as in T74
**Depends on:** T74 · **Size:** M · **Files:** `content/project/05-…` to `08-…`

### [x] T76: Check the project as a whole
- [x] The accessibility and browser checks cover all eight steps.
- [x] The files after step 8 are the same as in `projects/url-shortener/`.

**Verify:** `cd web && npm run e2e`
**Depends on:** T75 · **Size:** S · **Files:** `web/e2e/`

### [ ] T77: Build the app by following the steps [You]
- [ ] The owner has built and run the app from the site's text alone.

**Verify:** the M3 list in the spec.
**Depends on:** T76 · **Size:** M · **Files:** corrections

### [x] T78: A better home page
- [x] The top compares Java and Go in four topics, and each one leads to its lesson.
- [x] Each lesson shows its counterpart in both languages. A test finds lessons without one.
- [x] It works from 320 px up, in both themes, with the keyboard, and passes the accessibility check.

**Verify:** `cd web && npm test -- --run && npm run e2e`
**Depends on:** T73 · **Size:** M · **Files:** `web/src/pages/HomePage.tsx`, `web/src/features/home/`

## Phase 8: Build a web app, stage 1 (M4)

Spec: [SPEC-web-app.md](../SPEC-web-app.md). Every chapter also follows the [lesson guide](../lesson-guide.md): its tone, checked claims, and tried suggestions.

### [x] T79: The spec
- [x] The owner has approved the spec for the web app course.

**Depends on:** T78 · **Size:** M · **Files:** `docs/SPEC-web-app.md`

### [x] T80: Read a course whose files change
- [x] Each chapter's files replace those of the chapters before it. Chapters can also delete files.
- [x] A text can show a whole file, or only its changed lines with their surroundings.
- [x] A wrong section, a file that didn't change, or one that isn't shown stops the build.

**Verify:** `cd web && npm test -- --run src/features/project`
**Depends on:** T79 · **Size:** M · **Files:** `web/projectPlugin.ts`, `web/src/features/project/`

### [x] T81: Chapter pages
- [x] `/web-app/<chapter>` shows text, changed lines and Spring, or the lesson page if a program runs here.
- [x] Added and removed lines are marked with signs and for screen readers, not only with color. A button copies the whole file.
- [x] The lesson menu shows the sections closed, except the current one.

**Verify:** `cd web && npm test -- --run src/pages src/features`
**Depends on:** T80 · **Size:** M · **Files:** `web/src/pages/`, `web/src/features/lesson/`, `web/src/features/progress/`

### [x] T82: The course on the home page
- [x] Written sections can be opened and show their progress. The others are listed as coming, without a link.
- [x] It works from 320 px up, in both themes and with the keyboard.

**Verify:** `cd web && npm test -- --run src/pages/HomePage.test.tsx`
**Depends on:** T81 · **Size:** S · **Files:** `web/src/pages/HomePage.tsx`, `web/src/features/home/`

### [x] T83: Follow the chapters like a reader
- [x] `projects/check-steps.sh` follows both projects, including commands and deleted files, and tests the code after every chapter.
- [x] It writes the result to `projects/pigura/`, or fails if that folder is different.

**Verify:** `projects/check-steps.sh`
**Depends on:** T80 · **Size:** S · **Files:** `projects/check-steps.sh`

### [x] T84: Section 1, First steps
- [x] Chapters 1 and 2. The first names and links the course that inspired the order of topics.

### [x] T85: Section 2, More pages
- [x] Chapters 3 to 6. Restarting works with `air`, without an entry in `go.mod`.

### [x] T86: Section 3, Routers
- [x] Chapters 7 to 9. The app uses chi, and tests cover all of its routes.

For T84 to T86:

**Verify:** `projects/check-steps.sh`, `go run ./cmd/lessoncheck ../content/web-app` in `server/`, and following the text by hand
**Depends on:** T82, T83 · **Size:** M each · **Files:** `content/web-app/`, `projects/pigura/`

### [x] T87: Spring code for sections 1 to 3
- [x] A small Spring project has a controller, a servlet, a filter and a test, and CI runs its tests.

**Verify:** its Maven build
**Depends on:** T79 · **Size:** S · **Files:** `projects/pigura-spring/`, `.github/workflows/ci.yml`

### [x] T88: Check stage 1 as a whole
- [x] The browser and accessibility checks cover the nine chapters, and CI runs everything above.

**Verify:** `cd web && npm run e2e`
**Depends on:** T84, T85, T86, T87 · **Size:** S · **Files:** `web/e2e/`, `.github/workflows/ci.yml`

### [x] T89: Review stage 1 [You]
- [x] The owner has approved the format of the nine chapters. No other chapter is written before that.

**Depends on:** T88 · **Size:** M · **Files:** corrections

## Phase 9: Build a web app, stage 2 (M4)

The format is the one of stage 1. No release without the owner's word.

### [x] T90: Section 4, chapter 10, Data in a page
- [x] A template shows a gallery with its photos, or says that there are none. Unknown galleries answer with `404`.
- [x] Both languages build the same page on the site. Thymeleaf is next to it.

### [x] T91: Section 4, chapter 11, Why templates escape text
- [x] The page for unknown addresses shows the address, and a test proves that a script in it stays text.
- [x] The programs on the site show what escaping by hand misses in a link.

**Depends on:** T90

### [x] T92: Section 4, chapter 12, All pages as templates
- [x] Every page is a complete HTML document from `templates/`. A missing template answers with `500` and shows no details.

**Depends on:** T91

For T90 to T92:

**Verify:** `projects/check-steps.sh`, `go run ./cmd/lessoncheck ../content/web-app` in `server/`, `mvn verify` in `projects/pigura-spring/`, the browser checks for the three chapters, and following the text by hand
**Size:** M each · **Files:** `content/web-app/`, `projects/pigura/`, `projects/pigura-spring/`

### [x] T93: Colors for HTML, and changes in moved files
- [x] HTML in chapters has colors, also the gaps of templates. Only chapters with HTML load them.
- [x] A text can show the changes of a file that moved to another folder.

**Verify:** `cd web && npm test -- --run src/features src/pages`
**Size:** S · **Files:** `web/src/features/lesson/`, `web/src/features/project/`

### [x] T94: Section 5, chapter 13, Packages for models, views and handlers
- [x] Models and handlers have packages of their own below `internal`. All pages stay the same.
- [x] The tests notice a changed template, also with Go's test cache.

**Depends on:** T93

### [x] T95: Section 5, chapter 14, The way of a request
- [x] The log shows the status and the duration, also for unknown pages and after a panic. A Spring filter is next to it.

**Depends on:** T94

For T94 and T95:

**Verify:** as for T90 to T92
**Size:** M each · **Files:** `content/web-app/`, `projects/pigura/`, `projects/pigura-spring/`

### [x] T96: Section 6, A package for views (chapters 15 and 16)
- [x] Visitors get a whole page or an error, never half a page.
- [x] The app reads all templates at the start, and doesn't start with a broken one.

**Depends on:** T95

### [x] T97: Section 7, Better views (chapters 17 to 19)
- [x] The program contains its templates and runs from any folder.
- [x] All pages share a layout with a navigation, and a design with Tailwind. The questions come from a list.
- [x] Tailwind runs in the browser for now, with a fixed version and a checksum. Chapter 64 replaces it with the standalone program.

**Depends on:** T96

### [x] T98: Section 8, The sign-up page (chapters 20 to 22)
- [x] A form reaches the app, and wrong input leads to messages next to the fields. The password never appears in an answer.
- [x] Handlers get a store for users, and tests replace it. The store has no passwords until section 11.
- [x] Spring has constructor injection and `@Valid` next to it.

**Depends on:** T97

### [x] T99: Check stage 2 as a whole
- [x] The checks of T90 pass for all chapters, and the app was used in a browser, also at 320 px.

**Depends on:** T98

For T96 to T99:

**Verify:** as for T90 to T92
**Size:** M each · **Files:** `content/web-app/`, `projects/pigura/`, `projects/pigura-spring/`

## Phase 10: Build a web app, stage 3 (M4)

The format is the one of stage 1. No release without the owner's word.

### [x] T100: Section 9, PostgreSQL (chapters 23 to 25)
- [x] The database starts with one command, and is reachable only from the own computer.
- [x] The table refuses missing, equal and capitalized email addresses. All SQL in the text was tried.

**Depends on:** T99

### [x] T101: Section 10, PostgreSQL from Go (chapters 26 to 28)
- [x] The app doesn't start without its database, and `/health` says whether it can work.
- [x] Each test with a database has a schema of its own. An attack with SQL injection fails, and the text shows it succeeding against unsafe code.
- [x] `cmd/users` lists the users. `JdbcClient` and Spring Data JPA are next to it.

**Depends on:** T100

### [x] T102: Section 11, Passwords (chapters 29 and 30)
- [x] The programs show why SHA-256 isn't enough, with the same output in both languages.
- [x] Pigura has functions for bcrypt, and a tool to try them. Spring accepts a hash from Go.

**Depends on:** T101

### [x] T103: Section 12, Users (chapters 31 to 33)
- [x] The table contains only hashes, and one test goes the whole way from the form to the table.
- [x] Signing in gives the same answer in the same time for an unknown address and a wrong password.

**Depends on:** T102

### [x] T104: Section 13, Cookies (chapters 34 to 36)
- [x] Cookies are `HttpOnly` and `SameSite=Lax`, and `Secure` with a setting.
- [x] A form on another site is refused. The attack in the text worked in a browser before, and not after.

**Depends on:** T103

### [x] T105: Section 14, Sessions (chapters 37 to 39)
- [x] The database contains only hashes of tokens. Sessions end after 30 days, with their user, and when somebody signs out.
- [x] The account page is only for signed-in users, and the browser doesn't keep it.

**Depends on:** T104

### [x] T106: Pigura in a browser
- [x] A browser test covers signing up, in and out, two attacks from other sites, and the accessibility of all pages, on desktop and phone.
- [x] CI runs it, and gives all chapters and the Spring code a database.

**Depends on:** T105

### [x] T107: Check stage 3 as a whole
- [x] The checks of T90 pass for all chapters.

**Depends on:** T106

For T100 to T107:

**Verify:** `projects/check-steps.sh` with `TEST_DATABASE_URL`, `npm run e2e:pigura`, and as for T90 to T92
**Size:** M each · **Files:** `content/web-app/`, `projects/pigura/`, `projects/pigura-spring/`, `web/e2e-pigura/`

## Phase 11: Build a web app, stage 4 (M4)

The format is the one of stage 1. No release without the owner's word.

### [x] T108: Section 15, More SQL (chapters 40 to 42)
- [x] The reader practices relations, joins and indexes in a schema apart from the app's tables. All SQL in the text was tried.
- [x] Pigura finds the user of a session with one query. JPA's relations and `JOIN FETCH` are next to it.

**Depends on:** T107

### [x] T109: Section 16, Migrations (chapters 43 and 44)
- [x] The tables come from numbered files. The app runs the missing ones at its start, and doesn't start if one fails.
- [x] A test goes back to an empty database, and forward again. The Spring code uses Flyway.

**Depends on:** T108

### [x] T110: Section 17, The current user (chapters 45 to 47)
- [x] Every page knows who is signed in. A program shows the difference between a context and a `ThreadLocal`.
- [x] All pages below `/account` need a user, and one button ends all sessions.

**Depends on:** T109

### [x] T111: Section 18, Email (chapters 48 and 49)
- [x] Emails go to a test mailbox on the own computer. Nobody can add headers to them.
- [x] The mail server and its password come from the environment, and `.env` isn't in Git. A silent server doesn't block the app.

**Depends on:** T110

### [x] T112: Section 19, Forgotten passwords (chapters 50 and 51)
- [x] The answer is the same for known and unknown addresses, and comes before the work.
- [x] A link works once, for one hour. The new password ends all sessions, and all steps happen or none.

**Depends on:** T111

### [x] T113: Section 20, Better errors (chapters 52 to 54)
- [x] A taken address is explained at the field, and messages after a redirect appear once.
- [x] Visitors never read an internal error. A number on the page leads to the line in the log.

**Depends on:** T112

### [x] T114: Test emails and resets in a browser
- [x] The browser test follows the link of a real email from the test mailbox, and signs out everywhere.
- [x] CI has a test mailbox for the chapters and for the browser test.

**Depends on:** T113

### [x] T115: Check stage 4 as a whole
- [x] The checks of T90 pass for all chapters.

**Depends on:** T114

For T108 to T115:

**Verify:** `projects/check-steps.sh` with the three `TEST_` variables, `npm run e2e:pigura`, and as for T90 to T92
**Size:** M each · **Files:** `content/web-app/`, `projects/pigura/`, `projects/pigura-spring/`, `web/e2e-pigura/`

## Phase 12: Build a web app, stage 5 (M4)

The format is the one of stage 1. No release without the owner's word.

### [x] T116: Section 21, Galleries (chapters 55 to 58)
- [x] Users create, rename, publish and delete galleries. A private one answers `404` to everybody else.
- [x] The text shows the attack on the gallery of another user. It worked before chapter 58, and not after, on every route.
- [x] `@PreAuthorize` is next to it, with a test.

**Depends on:** T115

### [x] T117: Section 22, Photos, reading (chapters 59 and 60)
- [x] Photos follow the rule of their gallery, also when somebody knows the address.
- [x] The attack with `..%2F` worked against chapter 59, and fails with `os.Root`. Links out of the folder fail too.

**Depends on:** T116

### [x] T118: Section 22, Photos, writing (chapters 61 and 62)
- [x] Several photos are saved together or not at all, with limits for a photo and for the request.
- [x] The content decides what a photo is. The app chooses the name, and deletes the files with their gallery.

**Depends on:** T117

### [x] T119: Galleries in a browser
- [x] The browser test goes from signing up to a published photo that a stranger sees, and to deleting it.
- [x] It tries wrong files, a file that is too big, and the gallery of somebody else. All pages are accessible.

**Depends on:** T118

### [x] T120: Check stage 5 as a whole
- [x] The checks of T90 pass for all chapters.

**Depends on:** T119

For T116 to T120:

**Verify:** `projects/check-steps.sh` with the three `TEST_` variables, `npm run e2e:pigura`, and as for T90 to T92
**Size:** M each · **Files:** `content/web-app/`, `projects/pigura/`, `projects/pigura-spring/`, `web/e2e-pigura/`

## Phase 13: Build a web app, stage 6 (M4)

The format is the one of stage 1. No release without the owner's word.

### [x] T121: Section 23, Ready for production (chapters 63 to 65)
- [x] The app names all wrong settings at once, and finishes requests and emails before it stops. `run` has a test.
- [x] The pages need no script. A Content Security Policy forbids all of them.
- [x] The image and nginx run with HTTPS. Uploads, forms and a replaced container work through nginx.

**Depends on:** T120

### [x] T122: Section 24, Deployment (chapters 66 to 68)
- [x] All commands were run on a fresh Ubuntu 26.04 in a virtual machine: preparing, certificate, deployment, `git push`, going back, renewal, backup and restoring.
- [x] Let's Encrypt was replaced by Pebble, its test server. **Not tested:** a real domain, a real certificate and a real mail provider.

**Depends on:** T121

### [x] T123: Section 25, OAuth (chapters 69 and 70)
- [x] The whole journey works with a provider of our own, with state and PKCE. Codes that are stolen or sent to others are worthless.
- [x] A connected account can sign in, and an unknown one can't. A new password removes the connection.
- [x] Spring Security's client is next to it, with a test. **Not tested:** GitHub itself, because that needs an account.

**Depends on:** T121

### [x] T124: Section 26, Photos from the web (chapters 71 and 72)
- [x] Downloads never reach private networks, also not through a name, a redirect or another way to write the number.
- [x] Three downloads run at once. The first error stops the others, and nothing is saved.

**Depends on:** T121

### [x] T125: The finished app in a browser and in production
- [x] The browser test connects an account, signs in with it, and tries to import from the own network.
- [x] `projects/check-production.sh` runs in CI.

**Depends on:** T122, T123, T124

### [x] T126: The home page without "Still to come"
- [x] All 26 sections have chapters, and a test demands it.

**Depends on:** T124

### [x] T127: Check stage 6 as a whole
- [x] The checks of T90 pass for all 72 chapters.

**Depends on:** T125, T126

For T121 to T127:

**Verify:** `projects/check-steps.sh` with the three `TEST_` variables, `projects/check-production.sh`, `npm run e2e:pigura`, and as for T90 to T92
**Size:** M each · **Files:** `content/web-app/`, `projects/`, `web/e2e-pigura/`, `web/src/`, `.github/workflows/ci.yml`

### [x] T128: Odd bytes in email addresses and photo names
- [x] A zero byte or invalid UTF-8 in an email address is a wrong login, and not an error of the server. The same check is in the form for a forgotten password.
- [x] Photo names with a zero byte, or with more than 255 bytes, are unknown names (404), also when somebody deletes a photo.

**Depends on:** T127
**Verify:** `projects/check-steps.sh` with the three `TEST_` variables
**Size:** S · **Files:** `content/web-app/` (chapters 33, 50 to 52, 59 to 62 and 70), `projects/pigura/`

### [x] T129: Footer links and panes of the site
- [x] In the footer, only the text of a link has a color on hover, and the button stays in the middle.
- [x] The explanation, Java, Go and the output can be resized with the mouse, a finger and the keyboard. The browser remembers the sizes.
- [x] No pane gets too small to use, and phones keep their layout.

**Depends on:** T128
**Verify:** `npm test`, `npx playwright test e2e/panes.spec.ts e2e/lesson.spec.ts`
**Size:** M · **Files:** `web/src/features/lesson/`, `web/src/features/editor/CodePanel.tsx`, `web/e2e/`

### [x] T130: Color schemes
- [x] A menu offers Gruvbox, Monokai Pro, Material Theme and Dracula next to the default colors, each in light and dark.
- [x] The choice is there before the page is drawn, on all pages and in other tabs. It also works while `localStorage` is blocked.
- [x] All text and code has a contrast of at least 4.5 to 1, also on marked lines. A test calculates it for each scheme.

**Depends on:** T129
**Verify:** `npm test`, `npx playwright test e2e/accessibility.spec.ts -g "the scheme"`
**Size:** M · **Files:** `web/src/palettes.css`, `web/src/features/theme/`, `web/public/theme.js`, `web/e2e/`

### [x] T131: Findings of a code review of Pigura
- [x] The log passes on all features of the server's writer, and every request has a time limit. Uploads get more time.
- [x] At most 100 jobs run in the background. An email that takes too long says so in its error.
- [x] Names, comments and input errors follow the usual Go style. The chapters explain the changes, and mention `log/slog` and packages by topic.

**Depends on:** T126
**Verify:** `projects/check-steps.sh`, `go test -race ./...` in `projects/pigura`, `npm run e2e:pigura`, `projects/check-production.sh`
**Size:** M · **Files:** `content/web-app/`, `projects/pigura/`

## Phase 14: Test a Go program, stage 1 (M5)

Requirements: [SPEC-testing.md](../SPEC-testing.md). The rules of the [lesson guide](../lesson-guide.md) apply to its chapters. No release without the owner's word.

### [x] T132: The spec
- [x] The owner has approved the spec for the testing course, with chapter 30 about races in the logic.
- [x] The main spec and the intent name the exception for bug hunts.

**Verify:** the sections are numbered 1 to 19 and the chapters 1 to 51, without gaps
**Depends on:** T131 · **Size:** S · **Files:** `docs/`

### [x] T133: The hunt command
- [x] `go run ./hunt <number>` runs the reader's tests with the correct code, the harmless change and each bug, and prints the result as in the spec.
- [x] Wrong tests for the correct code stop the hunt. So do tests that don't compile, no tests at all, and skipped tests, each with its own message.
- [x] A failed test, a panic and a test that runs longer than 10 seconds find a bug. A version that doesn't compile is reported as our mistake, and never as found.
- [x] No file of the reader changes, also when the command is interrupted.
- [x] CI runs its tests on Linux, macOS and Windows.

**Verify:** `cd projects/resi-workshop && go vet ./hunt && go test -race ./hunt`, with a small hunt in `testdata` for each case above
**Depends on:** T132 · **Size:** M · **Files:** `projects/resi-workshop/go.mod`, `projects/resi-workshop/hunt/`, `.github/workflows/ci.yml`

### [x] T134: Check every hunt
- [x] One test goes through all folders in `hunts/`. Our solution passes the correct code and the harmless change, and finds every bug.
- [x] It fails if a hunt has no solution, no harmless change, fewer than three or more than five bugs, or a bug without a hint. A test breaks the hunt in `testdata` in each of these ways.
- [x] Hunts run in parallel.

**Verify:** `cd projects/resi-workshop && go test ./...`
**Depends on:** T133 · **Size:** S · **Files:** `projects/resi-workshop/hunt/`

### [x] T135: Follow the testing chapters like a reader
- [x] `projects/check-steps.sh` also follows `content/testing`, and compares the result with `projects/resi/` or writes it there.
- [x] One argument chooses a single project, so CI can check the course in a job of its own. Without it, all are checked.
- [x] The results for the URL shortener and Pigura stay the same.

**Verify:** `projects/check-steps.sh`. It must fail after a change to a file in `projects/resi/`, and after a chapter's test is made to fail
**Depends on:** T132 · **Size:** S · **Files:** `projects/check-steps.sh`, `.github/workflows/ci.yml`

### [x] T136: Chapter pages with bug hunts
- [x] `/testing/<chapter>` shows the chapters, with the format and the lesson page of Pigura's. Progress and the lesson menu include them.
- [x] A chapter can end with "Bug hunt": the task, the command, and our solution in a closed block that the keyboard can open.
- [x] The last chapter of a section must have a hunt, and the others must not. A wrong section or a missing solution stops the build.

**Verify:** `cd web && npm run lint && npm run typecheck && npm test -- --run && npm run build`
**Depends on:** T134 · **Size:** M · **Files:** `web/vite.config.ts`, `web/src/App.tsx`, `web/src/features/project/`, `web/src/features/lesson/course.ts`, `web/src/features/progress/`

### [x] T137: The course on the home page
- [x] The course follows Pigura. Written sections can be opened and show their progress. The others are listed as coming, without a link.
- [x] It works from 320 px up, in all themes and with the keyboard.

**Verify:** `cd web && npm test -- --run src/pages/HomePage.test.tsx`
**Depends on:** T136 · **Size:** S · **Files:** `web/src/pages/HomePage.tsx`, `web/src/features/home/`

### [x] T138: Java code for sections 1 to 3
- [x] A small Maven project has the same checks with JUnit, AssertJ and `@ParameterizedTest`, a JaCoCo report, and a test that uses package-private access. CI runs it.

**Verify:** `cd projects/resi-java && mvn --batch-mode verify`
**Depends on:** T132 · **Size:** S · **Files:** `projects/resi-java/`, `.github/workflows/ci.yml`

### [x] T139: Section 1, First tests
- [x] Chapters 1 to 3, from a check in `main` to tests with useful messages. The first names and links the course that inspired the topics, and says how to get the hunts.
- [x] Chapters 1 and 2 run on the site.
- [x] Hunt 1 is about tests that can't fail or don't say why.
- [x] `TestHunts` in `projects/resi-workshop/hunt` no longer skips itself when there are no hunts.

### [x] T140: Section 2, Many cases
- [x] Chapters 4 to 6. The package checks complete tracking numbers, including the check digit, spaces and lowercase letters.
- [x] Chapters 4 and 5 run on the site. Chapter 6 shows a bug in a line that is fully covered.
- [x] Hunt 2 is about limits between cases.

### [x] T141: Section 3, Tests that explain
- [x] Chapters 7 and 8, with an example that `go test` checks, and tests in the package `parcel_test`.
- [x] Hunt 3 can be solved only through the public part of a package.

For T139 to T141:

- [x] Every test in the chapters has failed once for the reason that it names.
- [x] Every claim is checked, and every change in "Try it" was tried.

**Verify:** `projects/check-steps.sh`, `go run ./cmd/lessoncheck ../content/testing` in `server/` (also in CI), `go test ./...` in `projects/resi-workshop/`, and following the text by hand
**Depends on:** T134, T135, T137, T138, and the section before · **Size:** M each · **Files:** `content/testing/`, `projects/resi/`, `projects/resi-workshop/`

### [x] T142: Check stage 1 as a whole
- [x] The browser and accessibility checks cover the eight chapters and an opened solution, in both themes, on desktop and phone.
- [x] CI runs everything above. The job for the course takes less than 10 minutes.
- [x] `README.md` and the lesson guide explain the course, its hunts and their checks.

**Verify:** `cd web && npm run e2e`, and a green CI run
**Depends on:** T141 · **Size:** M · **Files:** `web/e2e/`, `.github/workflows/ci.yml`, `README.md`, `docs/lesson-guide.md`

### [x] T143: Review stage 1 [You]
- [x] The owner has read chapters 1 to 8, done the three hunts, and approved the format. No other chapter is written before that.

**Depends on:** T142 · **Size:** M · **Files:** corrections

## Phase 15: Test a Go program, stage 2 (M5)

The format is the one of stage 1. For T144 to T146, the two criteria and the checks of T139 to T141 apply too. No release without the owner's word.

### [x] T144: Section 4, Compare results
- [x] Chapters 9 to 11: addresses with slices and errors, and labels as golden files with a flag that updates them. `go-cmp` is added.
- [x] Chapter 9 runs on the site, with the standard library only.
- [x] Hunt 4 needs comparisons of whole results, and of what must stay unchanged.

### [x] T145: Section 5, Help for tests
- [x] Chapters 12 and 13: helpers, cleaning up, temporary folders, and a label whose cases show only what matters.
- [x] Hunt 5 works with files.

### [x] T146: Section 6, Unexpected input
- [x] Chapters 14 to 16: rules for random and for all input, fuzz tests and benchmarks. `Parse` no longer accepts letters that only become `RSI` in capitals.
- [x] Chapter 14 runs on the site.
- [x] Hunt 6 can be solved with a rule, and doesn't promise a format.

### [x] T147: Check stage 2 as a whole
- [x] The browser and accessibility checks cover the new chapters. CI passes, and the README says what is written.

**Depends on:** T144, T145, T146 · **Size:** S · **Files:** `README.md`, `docs/`

### [x] T148: Decide about a release [You]
- [x] The owner decided on 2027-01-01 to write part 2 first. Part 1 is on `dev` and not released.

**Depends on:** T147

## Phase 16: Test a Go program, stage 3 (M5)

Part 2, chapters 17 to 33. The two criteria and the checks of T139 to T141 apply to every section here too: each test has failed once for its reason, and each suggestion was tried.

### [x] T149: The made-up courier
- [x] `go run ./courier` in `projects/resi-workshop` answers as the spec says, and can be slow or busy on request. Its tests run in the hunts job on all three systems.

### [x] T150: Sections 7 and 8, A client and Stand-ins
- [x] Chapters 17 to 22 with hunts 7 and 8. The same tests run against the fake and the made-up courier, in CI too.
- [x] Java code with WireMock and Mockito, as in the spec's table.

**Depends on:** T149

### [x] T151: Sections 9 and 10, Recorded answers and Time
- [x] Chapters 23 to 27 with hunts 9 and 10. No recording in the finished project contains a key or a session, and a test checks it. Chapter 23 shows one with the sessions of the made-up courier, which end with it.
- [x] No test waits for real time.

**Depends on:** T150

### [x] T152: Sections 11 and 12, Several at once and The right tests at the right time
- [x] Chapters 28 to 33 with hunts 11 and 12. Hunt 11 needs no race detector, because that needs a C compiler on some systems.
- [x] The race in chapter 30 fails every time, not by luck.

**Depends on:** T151

### [x] T153: Check stage 3 as a whole
- [x] The browser and accessibility checks cover the new chapters. CI passes, and the README says what is written.

**Depends on:** T149 to T152

### [x] T154: Decide about a release [You]
- [x] The owner has decided whether parts 1 and 2 are released before part 3 is written.

**Depends on:** T153

The owner chose to write part 3 first, so nothing of the course is released yet.

## Phase 17: Test a Go program, stage 4 (M5)

Part 3, chapters 34 to 51. The two criteria and the checks of T139 to T141 apply to every section here too.

### [x] T155: The app without tests
- [x] `projects/resi-rescue` works with the made-up courier and a printer, and `check.sh` proves its six bugs.
- [x] A chapter can name a folder to copy. The site and `projects/check-steps.sh` know it, with tests.

### [x] T156: Sections 13 and 14, Take over the app and No more globals
- [x] Chapters 34 to 39 with hunts 13 and 14. The golden file stays the same while the code is rebuilt.

**Depends on:** T155

### [x] T157: Sections 15 and 16, The database and Pages
- [x] Chapters 40 to 45 with hunts 15 and 16. A test shows each of the bugs 1 to 4 before its repair.
- [x] Hunt 15 needs PostgreSQL. Without it, the command says so, and CI runs it with one.

**Depends on:** T156

### [x] T158: Sections 17 to 19, The courier and the clock, Other programs and The whole app
- [x] Chapters 46 to 51 with hunts 17 to 19, and bugs 5 and 6. The finished app has no global database, client or clock.
- [x] Spring code next to sections 14 to 19, which CI compiles and tests.

**Depends on:** T157

### [x] T159: Check the whole course
- [x] The browser and accessibility checks cover the new chapters. CI passes, and the README says what is written.

**Depends on:** T155 to T158

### [ ] T160: Read the course, and decide about its release [You]
- [ ] The owner has done the hunts of stage 1, built the program from the site's texts, and decided about the release.

**Depends on:** T159

### [x] T161: A short home page, and a page for each course
- [x] The home page shows the four courses with the visitor's progress, and lists no single lesson or chapter.
- [x] `/lessons`, `/project`, `/web-app` and `/testing` list everything that the home page listed before, and offer to start or continue that course.
- [x] The pages are accessible in both themes at 375, 768 and 1440 px, and nothing scrolls sideways at 320 px.

**Verify:** `cd web && npm test -- --run src/pages && npx playwright test home accessibility`
**Files:** `web/src/pages/HomePage.tsx`, `web/src/pages/OverviewPage.tsx`, `web/src/features/home/`

### [x] T162: Repair what a second review of the testing course found
- [x] The client never waits for longer than 30 seconds before its next try, and a test proves it.
- [x] Labels show grams below one kilogram. The fake courier and the store in memory behave like the real ones. Each of these has a test that failed before.
- [x] No test depends on the order of waiting goroutines, and `startShop` ends the shop before its database goes away.
- [x] Fuzzing in CI and in chapters 15 and 50 spends its time on new inputs, and the shop ends cleanly after `SIGTERM`.

**Verify:** `projects/check-steps.sh resi`, and `go test -race -shuffle=on ./...` in `projects/resi`

### [x] T163: Colors in every code block
- [x] Commands, scripts, SQL, YAML, JSON, CSS, Dockerfiles and settings have colors, in all lessons and chapters, without a new dependency. Output of programs and lists of files stay plain.
- [x] HTML also shows the names of attributes in color, and recorded pages and the changes after a gap are colored as HTML.
- [x] The colors are readable (WCAG AA) in all color schemes, and a test fails if a block in a project has a language without colors.

**Verify:** `cd web && npm test -- --run src/features`
**Files:** `web/src/features/lesson/simpleColors.ts`, `web/src/features/lesson/HighlightedCode.tsx`
