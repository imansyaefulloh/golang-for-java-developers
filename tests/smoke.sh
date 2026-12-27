#!/bin/bash
# Sends real programs to a running api and checks the answers.
# Usage: tests/smoke.sh [basics|separation|limits|test-mode]...   (all groups without arguments)
# API=http://127.0.0.1:3301 is the address to test.
set -u

API="${API:-http://127.0.0.1:3301}"
ROUNDS=5
HERE="$(cd "$(dirname "$0")" && pwd)"
JAVA='{"language":"java","files":[{"path":"Main.java","content":"public class Main { public static void main(String[] a) { System.out.println(\"Java \" + (40 + 2)); } }"}]}'
GO='{"language":"go","files":[{"path":"main.go","content":"package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"Go\", 40+2) }"}]}'
BROKEN='{"language":"go","files":[{"path":"main.go","content":"package main\n\nfunc main() { x }"}]}'
failed=0

# expect <name> <wanted text> <output>
expect() {
  case "$3" in
    *"$2"*) echo "ok    $1 $(grep -o '"durationMs":[0-9]*' <<<"$3")" ;;
    *) printf 'FAIL  %s: wanted %s, got:\n%s\n' "$1" "$2" "$3"; failed=1 ;;
  esac
}

send() { curl -sS -m 50 -H 'Content-Type: application/json' -d "$1" "$API/api/runs" 2>&1; }

# Fresh runners need a moment to start.
for _ in $(seq 30); do
  health="$(curl -sS -m 5 "$API/api/health" 2>&1)"
  [[ "$health" == *'"readyRunners":4'* ]] && break
  sleep 1
done
expect "four runners are ready" '"readyRunners":4' "$health"

# go_job <file>: a job with one Go program.
go_job() { jq -n --rawfile code "$1" '{language: "go", files: [{path: "main.go", content: $code}]}'; }

# java_job <file>: a job with one Java program.
java_job() { jq -n --rawfile code "$1" '{language: "java", files: [{path: "Main.java", content: $code}]}'; }

basics() {
  for round in $(seq "$ROUNDS"); do
    expect "Java, round $round" '"status":"success","stdout":"Java 42\n"' "$(send "$JAVA")"
    expect "Go, round $round" '"status":"success","stdout":"Go 42\n"' "$(send "$GO")"
  done
  expect "compile error" '"status":"compile_error"' "$(send "$BROKEN")"
  expect "bad request" '"status":400' "$(send '{}')"
}

separation() {
  expect "own server on 127.0.0.1" '"stdout":"hello from my own server"' "$(send "$(go_job "$HERE/programs/own-server.go")")"
  expect "nothing else is visible" '"stdout":"processes: 2\nnetwork cards: lo\napi: unreachable\nuser: 65532\nrunner settings found: 0\n"' \
    "$(send "$(go_job "$HERE/programs/surroundings.go")")"
}

limits() {
  expect "endless loop" '"status":"timeout","stdout":"started\n"' "$(send "$(go_job "$HERE/programs/endless-loop.go")")"
  expect "Go fills the memory" '"status":"memory_limit"' "$(send "$(go_job "$HERE/programs/fill-memory.go")")"
  expect "Java fills the memory" '"status":"memory_limit"' "$(send "$(java_job "$HERE/programs/fill-memory/Main.java")")"
  expect "files fill the memory" '"status":"memory_limit"' "$(send "$(go_job "$HERE/programs/fill-files.go")")"
  expect "Java may use 200 MB" '"status":"success","stdout":"kept 200 MB\n"' "$(send "$(java_job "$HERE/programs/large-but-fine/Main.java")")"
  expect "endless output" '"truncated":true' "$(send "$(go_job "$HERE/programs/endless-output.go")" | tail -c 100)"
  expect "leftover process" '"status":"success","stdout":"left something behind: true\n"' "$(send "$(go_job "$HERE/programs/leftover.go")")"
  expect "the next run works" '"stdout":"Go 42\n"' "$(send "$GO")"
}

test-mode() {
  local go='{"language":"go","mode":"test","files":[{"path":"sum_test.go","content":"package sum\n\nimport \"testing\"\n\nfunc TestSum(t *testing.T) {\n\tif 1+1 != WANT {\n\t\tt.Error(\"wrong sum\")\n\t}\n}\n"}]}'
  local java='{"language":"java","mode":"test","files":[{"path":"SumTest.java","content":"import org.junit.jupiter.api.*; class SumTest { @Test void sum() { Assertions.assertEquals(WANT, 1 + 1); } }"}]}'
  expect "Go tests pass" '"status":"success","stdout":"=== RUN   TestSum\n--- PASS: TestSum' "$(send "${go/WANT/2}")"
  expect "Go tests fail" 'wrong sum\n--- FAIL: TestSum' "$(send "${go/WANT/3}")"
  expect "a failing Go test is a runtime error" '"status":"runtime_error"' "$(send "${go/WANT/3}")"
  expect "Java tests pass" '1 tests successful' "$(send "${java/WANT/2}")"
  expect "Java tests fail" '"status":"runtime_error"' "$(send "${java/WANT/3}")"
  expect "Java says what was expected" 'expected: <3> but was: <2>' "$(send "${java/WANT/3}")"
  expect "tests need a test file" '"status":400' "$(send "${GO/\"language\"/\"mode\":\"test\",\"language\"}")"
}

for group in "${@:-basics separation limits test-mode}"; do
  for name in $group; do "$name"; done
done
exit $failed
