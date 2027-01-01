# Implementation Plan: Golang for Java Developers — V1

Source spec: [../SPEC.md](../SPEC.md)
Task list: [todo.md](todo.md)
Status: approved on 2026-12-27

## Overview

89 tasks in eight phases. The first two phases prove that code from strangers can run safely, because everything else depends on it. Then comes the lesson page with five lessons, which completes milestone M1. After the owner approves the lesson format, the release pipeline is built and the other 23 lessons are written. The URL shortener gets its own spec and tasks after launch.

| Phase | Tasks | Result | Milestone |
|---|---|---|---|
| 1. First run | T1–T7 | Java and Go run through the API on your computer | M1 |
| 2. Safe runs | T8–T12 | Hostile code is contained, and visitors are limited | M1 |
| 3. Lesson page | T13–T30 | Five lessons, with everything the page needs | M1 |
| 4. Release pipeline | T31–T37 | The VPS is measured and ready for automatic releases | M2 |
| 5. Remaining lessons | T38–T62 | All 28 lessons | M2 |
| 6. Launch | T63–T66 | The site is public | M2 |
| 7. URL shortener | T67–T77 | An approved spec, then a task list of its own | M3 |
| 8. Web app, stage 1 | T79–T89 | Chapters 1 to 9 of the second project, then a review by the owner | M4 |
| 9. Web app, stage 2 | T90–T99 | Sections 4 to 8 of the second project: styled pages and a sign-up form | M4 |
| 10. Web app, stage 3 | T100–T107 | Sections 9 to 14 of the second project: PostgreSQL, passwords, users and sessions | M4 |
| 11. Web app, stage 4 | T108–T115 | Sections 15 to 20 of the second project: joins, migrations, emails, forgotten passwords and errors | M4 |
| 12. Web app, stage 5 | T116–T120 | Sections 21 and 22 of the second project: galleries and photos | M4 |
| 13. Web app, stage 6 | T121–T127 | Sections 23 to 26 of the second project: production, deployment, OAuth and photos from the web | M4 |
| 14. Testing course, stage 1 | T132–T143 | The bug hunts and chapters 1 to 8 of the third project, then a review by the owner | M5 |
| 15. Testing course, stage 2 | T144–T148 | Chapters 9 to 16 with three hunts, which complete the first part | M5 |
| 16. Testing course, stage 3 | T149–T154 | The made-up courier, and chapters 17 to 33 with six hunts, which complete the second part | M5 |
| 17. Testing course, stage 4 | T155–T160 | An app without tests, and chapters 34 to 51 with seven hunts, which complete the course | M5 |

## Dependencies

```
T1 repository
├── T2 job rules ── T4 queue ──┬── T5 supervisor ──┐
├── T3 runner image ───────────┘                   ├── T7 dev Compose
│                    T4 ── T6 run API ─────────────┘      │
│                                                         ├── T8 ── T9 ── T10 attacks ── T36 VPS test
│                                                         └── T11, T12
└── T13 web app ──┬── T14 CI
                  ├── T15 lesson format ──┬── T16 lesson check ── T26–T29 four lessons
                  │                       └── T17 page ── T18 editors ──┐
                  └── T19 web in Compose (with T7) ─────────────────────┴── T20 run ── T21–T25
                                                                                         │
                            Checkpoint C: the owner approves the lesson format <── T30 ──┘
                              ├── T31–T35 release pipeline ── T37 VPS setup ──┐
                              └── T38 guide ── T40–T62 lessons ───────────────┴── T63–T66 launch ── T67
```

## Decisions

1. **Risk first.** The sandbox comes before the interface. If it can't be made safe, the rest of the plan changes.
2. **Reuse, then remove.** The runner, queue and attack tests start from `learn-go-with-tests-interactives`. CI and deployment start from `learn-design-pattern-with-java`. Each adapted part loses what this project doesn't need, such as live programs, WebSockets and race-detector builds. Neither source project is changed.
3. **The run API is the contract.** Its messages are defined in the spec. After T2, backend and frontend work can go on separately.
4. **One lesson is one task.** Each has the same criteria, listed once in the task list. That keeps branches small and reviews short.
5. **Five lessons, then stop.** No other lesson is written before checkpoint C.
6. **Deployment is built before launch but stays off.** `DEPLOY_ENABLED` is set only in T64.

## Branches

1. Start from an up-to-date `dev`: `git switch dev && git switch -c feature/t05-runner-supervisor`.
2. Commit in small steps. Tick the task in `todo.md` on the same branch.
3. When every criterion is met and all checks pass, merge into `dev` with `git merge --no-ff`, then delete the branch.
4. From T14 on, CI must also pass for `dev`.
5. The owner merges `dev` into `main`. From T64 on, that releases the site.

Pushing to GitHub needs the owner's go-ahead. One standing approval, such as "push `dev` and feature branches", is enough.

## What the owner does

| Task | What is needed |
|---|---|
| T1 | Create the public GitHub repository and push |
| Checkpoint C | Study the five lessons and approve the format |
| T36 | Run the sandbox test on the VPS |
| T37 | Prepare the VPS, the DNS record and the GitHub secrets |
| After each lesson section | Review the lessons |
| T64–T66 | Release, watch the load test, and confirm the launch |

## What can run at the same time

- T2 and T3
- After Checkpoint A: phase 2 and T13–T18
- T26–T29, and lessons within a section
- Phase 4 and phase 5, after Checkpoint C and T36

Tasks that change the same files must not run at the same time. That applies especially to T8 and T9 (runner) and T20 to T25 (lesson page).

## Risks

| Risk | Impact | Response |
|---|---|---|
| Visitors' code escapes the sandbox | High | Attacks in T10, repeated in CI (T33) and on the VPS (T36). An off switch in T12 |
| Java is too slow on the VPS | High | T36 comes before the remaining lessons. If 95% of runs take longer than 6 seconds, agree on a response before T38 |
| Running out of memory kills the whole container, so the visitor gets no explanation | Medium | In T9, the supervisor stops the program shortly before the container's limit. Losing the runner is the fallback, reported as `unavailable` |
| Four runners aren't enough, because each stays for ten seconds | Medium | T65 measures it with 10 visitors. Waiting runners need little memory, so more can be added |
| Several sites run code on the same two CPUs | Medium | One run at a time, CPU limits, and T65 watches the other sites |
| Adapted code brings hidden assumptions along | Medium | Move the tests with the code, and remove unused parts in the same task |
| A mistake on `main` goes live immediately | Medium | CI before each release, automatic return to the previous version, and a rehearsal in T66 |
| Writing 23 lessons stalls the project | Medium | One section at a time. Every finished lesson is already useful on `dev` |

## Open Questions

None block T1. The URL shortener's details are settled in T67.
