#!/bin/bash
# Sends real programs to a running api and checks the answers.
# Usage: tests/smoke.sh [address]
set -u

API="${1:-http://127.0.0.1:3301}"
ROUNDS=5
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

for round in $(seq "$ROUNDS"); do
  expect "Java, round $round" '"status":"success","stdout":"Java 42\n"' "$(send "$JAVA")"
  expect "Go, round $round" '"status":"success","stdout":"Go 42\n"' "$(send "$GO")"
done
expect "compile error" '"status":"compile_error"' "$(send "$BROKEN")"
expect "bad request" '"status":400' "$(send '{}')"
exit $failed
