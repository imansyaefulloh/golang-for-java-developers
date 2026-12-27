#!/usr/bin/env python3
"""Measures how fast lesson programs run, for one visitor or for many at once.

  deploy/load-test.py                          20 Java and 20 Go runs, one at a time
  deploy/load-test.py --visitors 10            10 visitors who press "Run both" three times
  deploy/load-test.py --watch https://a.site   also checks that another site keeps responding

It uses the released site on this computer. With --own, it starts a separate copy of
the api and the runners instead, and removes it again. That needs no release.
Run it at a quiet time, on the server itself: it pretends to be several visitors,
which the site only accepts from the server's own network.
"""

import argparse
import collections
import json
import pathlib
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parent.parent
SECONDS_ALLOWED = 6


def programs(language, ending):
    """All lesson programs in one language, as requests."""
    for folder in sorted((ROOT / "content/lessons").glob(f"*/{language}")):
        files = [
            {"path": str(path.relative_to(folder)), "content": path.read_text()}
            for path in sorted(folder.rglob(f"*{ending}"))
        ]
        request = {"language": language, "files": files}
        # Test lessons say so in their header.
        if "\nmode: test" in (folder.parent / "lesson.md").read_text().split("\n---", 1)[0]:
            request["mode"] = "test"
        yield json.dumps(request).encode()


def run(base, body, visitor):
    """Runs one program. Returns what happened, and after how many seconds."""
    request = urllib.request.Request(
        f"{base}/api/runs", body, {"Content-Type": "application/json", "X-Forwarded-For": visitor}
    )
    start = time.monotonic()
    try:
        with urllib.request.urlopen(request, timeout=60) as answer:
            last = json.loads(answer.read().splitlines()[-1])
        outcome = last["status"] if last["event"] == "result" else "busy (unavailable)"
    except urllib.error.HTTPError as error:
        outcome = f"busy ({error.code})" if error.code in (429, 503) else f"HTTP {error.code}"
    except Exception as error:  # Anything else is a failure to report, not a reason to stop.
        outcome = f"failed: {error}"
    return outcome, time.monotonic() - start


def ready_runners(base):
    with urllib.request.urlopen(f"{base}/api/health", timeout=10) as answer:
        return json.load(answer)["readyRunners"]


def wait_until_quiet(base, runners):
    for _ in range(60):
        if ready_runners(base) >= runners:
            return
        time.sleep(1)
    sys.exit("The runners don't become ready.")


def summary(times):
    times = sorted(times)
    at = lambda share: times[max(0, -(-len(times) * share // 100) - 1)]
    return f"middle {at(50):.1f} s, 95% within {at(95):.1f} s, slowest {times[-1]:.1f} s", at(95)


def one_visitor(base, count):
    passed = True
    for language, ending in (("java", ".java"), ("go", ".go")):
        bodies, times, outcomes = list(programs(language, ending)), [], collections.Counter()
        for number in range(count):
            wait_until_quiet(base, 2)  # "With an empty line"
            outcome, seconds = run(base, bodies[number % len(bodies)], f"198.51.100.{number + 1}")
            outcomes[outcome] += 1
            times.append(seconds)
        text, slow = summary(times)
        print(f"{language}: {text}, {dict(outcomes)}")
        passed = passed and set(outcomes) == {"success"} and slow <= SECONDS_ALLOWED
    return passed


def many_visitors(base, visitors, rounds=3):
    java, go = list(programs("java", ".java")), list(programs("go", ".go"))
    wait_until_quiet(base, 4)
    results = []

    def visit(number):
        for turn in range(rounds):
            both = [
                threading.Thread(target=lambda body=body: results.append(run(base, body, f"203.0.113.{number + 1}")))
                for body in (java[(number + turn) % len(java)], go[(number + turn) % len(go)])
            ]
            for thread in both:
                thread.start()
            for thread in both:
                thread.join()
            time.sleep(5)  # Reading the output

    people = [threading.Thread(target=visit, args=(number,)) for number in range(visitors)]
    for person in people:
        person.start()
    for person in people:
        person.join()
    outcomes = collections.Counter(outcome for outcome, _ in results)
    print(f"{visitors} visitors, {len(results)} runs: {dict(outcomes)}")
    finished = [seconds for outcome, seconds in results if outcome == "success"]
    if finished:
        print(f"finished runs: {summary(finished)[0]}")
    return bool(finished) and all(outcome == "success" or outcome.startswith("busy") for outcome in outcomes)


def watch(url, seen, stop):
    while not stop.wait(1):
        start = time.monotonic()
        try:
            urllib.request.urlopen(url, timeout=10).read()
            seen.append(time.monotonic() - start)
        except Exception:
            seen.append(None)


def main():
    options = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    options.add_argument("--url", default="http://127.0.0.1:3300")
    options.add_argument("--own", action="store_true")
    options.add_argument("--visitors", type=int, default=1)
    options.add_argument("--runs", type=int, default=20)
    options.add_argument("--watch", action="append", default=[], metavar="URL")
    options = options.parse_args()

    base, own = options.url, None
    if options.own:
        base = "http://127.0.0.1:3399"
        own = ["env", "RUNNER_SECRET=only-for-this-test", "RUNNERS_NET=10.213.80", "docker", "compose", "-p", "gfj-attack"]
        own += ["-f", "compose.yaml", "-f", "tests/sandbox/compose.yaml"]
        subprocess.run([*own, "up", "--detach", "--build", "--wait", "--quiet-pull"], cwd=ROOT, check=True, capture_output=True)
    stop, sites = threading.Event(), {url: [] for url in options.watch}
    for url, seen in sites.items():
        threading.Thread(target=watch, args=(url, seen, stop), daemon=True).start()
    try:
        passed = one_visitor(base, options.runs) if options.visitors == 1 else many_visitors(base, options.visitors)
    finally:
        stop.set()
        if own:
            subprocess.run([*own, "down"], cwd=ROOT, check=True, capture_output=True)
    for url, seen in sites.items():
        times = [seconds for seconds in seen if seconds is not None]
        print(f"{url}: {len(seen)} requests, {len(seen) - len(times)} failed" + (f", {summary(times)[0]}" if times else ""))
        passed = passed and len(times) == len(seen)
    print("PASSED" if passed else "NOT PASSED")
    sys.exit(not passed)


if __name__ == "__main__":
    main()
