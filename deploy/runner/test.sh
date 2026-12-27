#!/bin/bash
# Checks that the runner image can compile and run both languages under the
# restrictions of production, with Docker's default runtime and with gVisor.
# Usage: deploy/runner/test.sh [image]
set -u

IMAGE="${1:-gfj-runner:local}"
HERE="$(cd "$(dirname "$0")" && pwd)"
MAX_GO_COMPILE_MS=5000

# The supervisor will do the same: copy the files, link the build cache into a
# writable folder, compile, and run.
JAVA='cp -r /src/java /tmp/job && cd /tmp/job && mkdir /tmp/out &&
  javac -d /tmp/out Main.java bank/Account.java &&
  java -XX:+UseSerialGC -XX:TieredStopAtLevel=1 -Xmx256m -cp /tmp/out Main'
GO='cp -r /src/go /tmp/job && cd /tmp/job && mkdir /tmp/out && cp -rs /opt/cache /tmp/cache &&
  printf "module program\n\ngo 1.27\n" >go.mod && start=$(date +%s%N) &&
  GOCACHE=/tmp/cache go build -o /tmp/out/program . &&
  echo "compile_ms $((($(date +%s%N) - start) / 1000000))" && /tmp/out/program'

# sandboxed <runtime> <shell command>
sandboxed() {
  timeout 30 docker run --rm --runtime "$1" --network none --read-only \
    --tmpfs /tmp:size=400m,mode=1777,exec,nosuid,nodev \
    --cap-drop ALL --security-opt no-new-privileges \
    --cpus 1 --memory 512m --memory-swap 512m --pids-limit 128 \
    -v "$HERE/testdata:/src:ro" --entrypoint sh "$IMAGE" -c "$2" 2>&1
}

# expect <name> <wanted text> <output>
expect() {
  case "$3" in
    *"$2"*) echo "ok    $1" ;;
    *) printf 'FAIL  %s: wanted "%s", got:\n%s\n' "$1" "$2" "$3"; return 1 ;;
  esac
}

check_runtime() {
  local failed=0 output ms
  expect "$1: ordinary user" "uid=65532" "$(sandboxed "$1" id)" || failed=1
  expect "$1: read-only system" "Read-only file system" "$(sandboxed "$1" 'touch /var/tmp/x')" || failed=1
  expect "$1: Java" "Java works: 42 → ✓" "$(sandboxed "$1" "$JAVA")" || failed=1
  output="$(sandboxed "$1" "$GO")"
  expect "$1: Go" 'Go works: {"balance":42,"status":200} → ✓' "$output" || failed=1
  ms="$(sed -n 's/^compile_ms //p' <<<"$output")"
  if [ "${ms:-999999}" -le "$MAX_GO_COMPILE_MS" ]; then
    echo "ok    $1: Go compiled in $ms ms"
  else
    echo "FAIL  $1: Go took ${ms:-unknown} ms to compile, more than $MAX_GO_COMPILE_MS"
    failed=1
  fi
  return $failed
}

failed=0
runtimes=(runc)
if docker info --format '{{range $name, $_ := .Runtimes}}{{println $name}}{{end}}' | grep -qx runsc; then
  runtimes+=(runsc)
else
  echo "FAIL  gVisor (runsc) is not installed in Docker"
  failed=1
fi
for runtime in "${runtimes[@]}"; do
  check_runtime "$runtime" || failed=1
done
exit $failed
