# Decision 001: How visitors' code runs

Date: 2026-12-27
Status: passed on the development computer and on the VPS. The owner accepted the remaining risks (Checkpoint B).

## The decision

Visitors' programs run in containers with gVisor. The containers wait for work and fetch it from the api. Each one runs one program, exits, and is replaced by a clean one. No part of the system can control Docker.

## The layers

An attacker has to get through all of these to reach the server:

| Layer | What it does |
|---|---|
| Input rules | Only source files with safe names. The commands are fixed |
| Separation inside the container | A program has its own network, process list and user. It sees only itself and a helper without secrets |
| Container | Ordinary user, no rights, read-only system, no host folders, limits for memory, CPU and processes |
| gVisor | Programs talk to gVisor's kernel, not to the server's Linux kernel |
| Network | The runners' network has no way to the internet, the server or other containers |

The runner's secret is also removed from everything that other processes could read. With the separation switched off on purpose, the attacks still didn't find it.

## Limits

| Limit | What the visitor sees |
|---|---|
| 15 seconds, including compilation | `timeout` |
| 400 MB for the program and its files | `memory_limit` |
| 64 KB of output | `runtime_error` with `truncated: true` |
| 128 processes and threads for the whole container | Usually `unavailable`, after about 7 seconds |

The supervisor stops programs at 400 MB, because at 512 MB the whole container ends without an explanation. A program that takes memory extremely fast could still get there first. Then the visitor sees `unavailable`.

## Results

`tests/sandbox/check.sh` on the development computer, with Linux 7.2.15 and gVisor `release-20261226.0`:

| Attack | Result |
|---|---|
| Internet, name lookup, metadata address, private networks | Unreachable |
| 15 open addresses of the computer and its other containers | Unreachable |
| The api, from inside a program | Unreachable |
| Docker socket, disks, home folders, writing to the image | Impossible |
| Finding the supervisor or its secret, also from another layer of namespaces | Not found |
| Forging a result, or killing the helper | Only ends the attacker's own program |
| Floods of memory, files, output, threads and processes, and endless loops | Stopped by their limits |
| The next run after each attack | Worked, and found nothing of the one before |
| Another api on the same computer during the attacks | 69 requests, none failed, slowest 2 ms |

To check that the attacks can succeed, the separation was removed on purpose. The test failed at once: the program saw the supervisor and reached the api.

## What the VPS showed

The owner ran the same checks there on 2026-12-27, with Linux 7.0.0-44 and gVisor `release-20261224.0`:

- **Attacks:** all were contained, and no other container restarted. 46 addresses of the server and its containers were unreachable from inside.
- **Another site during the attacks:** `design-patterns.imans.dev` answered all 348 requests. The middle time rose from 19 to 31 ms, and the slowest took 108 ms.
- **Free for this project:** port 3300 and the network `10.213.78.0/28`.

`deploy/load-test.py --own` then timed 20 runs of each language, one after another. All succeeded:

| Language | Middle | 95% within | Slowest | Limit for 95% |
|---|---|---|---|---|
| Java | 3.0 s | 4.6 s | 5.3 s | 6 s |
| Go | 1.7 s | 2.7 s | 2.8 s | 6 s |

That is fast enough for one visitor at a time. Several visitors at once are measured in T65, after the first release.

## Risks that remain

- **A flaw in gVisor.** Someone who breaks out of gVisor would be an ordinary user without rights on the server's Linux kernel, and a second flaw there could give them the whole VPS, including the other sites. This is unlikely, but no sandbox excludes it. Keep gVisor, Docker and Linux updated, and repeat the check after each update.
- **A full line.** One program runs at a time. Someone with many addresses can keep the line full, and others then see a "busy" message. The lessons stay readable, and the other sites are protected by the CPU limit.
- **CPU time.** A visitor can use one of the two CPUs for up to 15 seconds per run. T65 measures what that means for the other sites.
- **The reviewer wrote the code.** Claude wrote both the sandbox and the attacks. A review by someone else would find things that neither covers.

If something goes wrong, `API_RUNS=off` stops all runs, and the lessons stay online.

## Origin

The design, the separation, the system call list and many of the attacks come from `learn-go-with-tests-interactives`. This project removed live programs and typed input, and added Java, the memory watch and the clearer messages.
