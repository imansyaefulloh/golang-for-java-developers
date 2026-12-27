#!/bin/bash
# Attacks the sandbox on this computer. It starts its own copy of the api and the
# runners, and removes it again. No other container is changed.
#
# On a server, name one or more of its sites. They are watched meanwhile, to see
# whether they stay reachable and fast:
#   tests/sandbox/check.sh https://one-site.example https://another.example
#
# Needs Docker with gVisor, and curl for watching. Takes about two minutes, and
# longer the first time.
set -euo pipefail
cd "$(dirname "$0")"

stop() { echo "STOP: $*" >&2; exit 2; }

docker info >/dev/null 2>&1 || stop "Docker doesn't answer. Is your user allowed to use it?"
docker info --format '{{range $name, $_ := .Runtimes}}{{println $name}}{{end}}' | grep -qx runsc || stop "Docker doesn't know gVisor (runsc)."
[ -z "$(docker ps -aq --filter label=com.docker.compose.project=gfj-attack)" ] || stop "A check is already running, or was interrupted. Remove it with: docker compose -p gfj-attack down"
[ "$(awk '/^(MemAvailable|SwapFree)/ {sum += $2} END {print int(sum / 1024)}' /proc/meminfo)" -ge 1500 ] || stop "Less than 1.5 GB of memory is available."
[ "$(df -Pm . | awk 'NR == 2 {print $4}')" -ge 6000 ] || stop "Less than 6 GB of disk is free."
for url in "$@"; do
  curl -sS -o /dev/null -m 10 "$url" || stop "$url doesn't answer, so it can't be watched."
done

work="$(mktemp -d)"
watchers=()
clean() {
  for pid in "${watchers[@]}"; do kill "$pid" 2>/dev/null || true; done
  rm -rf "$work"
}
trap clean EXIT
trap 'exit 130' INT TERM

# The attacks are written in Go. A server without Go builds them in a container.
if command -v go >/dev/null; then
  go test -c -o "$work/attacks" .
else
  docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp -e CGO_ENABLED=0 -v "$PWD:/src:ro" -v "$work:/out" -w /src \
    golang:1.27.5-trixie go test -c -o /out/attacks .
fi

# Name, start time and restarts of every container that runs now. Runners of other
# courses are left out, because they restart after every job.
others="$(docker ps -q)"
state() {
  [ -z "$others" ] || docker inspect --format '{{.Name}} {{.State.StartedAt}} {{.RestartCount}}' $others 2>&1 | grep -v -- '-runner-[0-9]' | sort || true
}
state >"$work/before"

echo before >"$work/phase"
number=0
for url in "$@"; do
  number=$((number + 1))
  while :; do
    phase="$(cat "$work/phase")"
    echo "$phase $(curl -s -o /dev/null -m 10 -w '%{http_code} %{time_total}' "$url" || true)" >>"$work/times$number"
    sleep 1
  done &
  watchers+=($!)
done
[ $# -eq 0 ] || { echo "Watching your sites for 15 seconds first"; sleep 15; }

echo "Attacking the sandbox"
echo attack >"$work/phase"
result=0
"$work/attacks" -test.v -test.timeout 10m >"$work/log" 2>&1 || result=1
state >"$work/after"

uname -r
runsc --version 2>/dev/null | head -1 || true
grep -E '^ *--- |addresses of this|sandbox_test.go:[0-9]+: (result|unavailable)' "$work/log" | cut -c1-200 || true
[ "$result" -eq 0 ] || { echo "=== Details"; grep -vE 'INFO (request|job)' "$work/log" | tail -80 | cut -c1-500; }

number=0
for url in "$@"; do
  number=$((number + 1))
  echo "Site $number:"
  for phase in before attack; do
    { grep "^$phase " "$work/times$number" || true; } | sort -n -k3 | awk -v phase="$phase" '
      $2 == "000" || $2 >= 500 { failed++ }
      { times[NR] = $3 }
      END { if (NR) printf "  %-7s %3d requests, %d failed, middle %.0f ms, slowest %.0f ms\n", phase, NR, failed, times[int((NR + 1) / 2)] * 1000, times[NR] * 1000 }'
  done
done
if ! diff "$work/before" "$work/after"; then
  echo "Other containers changed or restarted meanwhile."
  result=1
fi
if [ "$result" -eq 0 ]; then echo "PASSED: every attack was contained"; else echo "NOT PASSED"; fi
exit "$result"
