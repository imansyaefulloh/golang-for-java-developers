#!/bin/sh
# Tests deploy.sh with stand-ins for git, docker and curl. Nothing real is released.
set -u

SCRIPT="$(cd "$(dirname "$0")" && pwd)/deploy.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
FAILED=0
OLD=1111111111111111111111111111111111111111
NEW=2222222222222222222222222222222222222222
OLDER=3333333333333333333333333333333333333333

mkdir "$WORK/bin" "$WORK/app" "$WORK/app/deploy"
cp "$SCRIPT" "$WORK/app/deploy/deploy.sh"

# Every stand-in writes down how it was called. $BROKEN is the version that doesn't
# start, and $NO_RUNNERS the one that starts, but can't run code.
cat >"$WORK/bin/git" <<'SH'
#!/bin/sh
echo "git $*" >>"$CALLS"
case "$*" in
  *merge-base*) [ "${NOT_ON_MAIN:-}" != 1 ] ;;
  *fetch*) sleep "${SLOW:-0}" ;;
esac
SH
cat >"$WORK/bin/docker" <<'SH'
#!/bin/sh
echo "docker[$IMAGE_TAG] $*" >>"$CALLS"
case "$*" in
  *"image ls"*) for tag in $TAGS; do echo "ghcr.io/x/api:$tag"; done ;;
  *pull*) [ "${PULL_FAILS:-}" != 1 ] ;;
  *" up "*) echo "$IMAGE_TAG" >"$RUNNING"; [ "${BROKEN:-}" != "$IMAGE_TAG" ] ;;
esac
SH
cat >"$WORK/bin/curl" <<'SH'
#!/bin/sh
runners=4
[ "${NO_RUNNERS:-}" != "$(cat "$RUNNING")" ] || runners=0
echo "{\"status\":\"ok\",\"runs\":\"${RUNS:-on}\",\"readyRunners\":$runners}"
SH
chmod +x "$WORK/bin/"*

deploy() {
  : >"$WORK/calls"
  env PATH="$WORK/bin:$PATH" CALLS="$WORK/calls" RUNNING="$WORK/running" TAGS="$OLDER $OLD $NEW" HEALTH_ATTEMPTS=1 "$@" \
    >"$WORK/out" 2>&1
  CODE=$?
}
check() {
  if eval "$2"; then echo "ok    $1"; else
    echo "FAIL  $1 (exit $CODE)"; sed 's/^/      /' "$WORK/out" "$WORK/calls"; FAILED=1
  fi
}
line() { grep -n "$1" "$WORK/calls" | head -n 1 | cut -d: -f1; }
running() { [ "$(cat "$WORK/running")" = "$1" ] && [ "$(cat "$WORK/app/.deployed")" = "$1" ]; }
D="$WORK/app/deploy/deploy.sh"

for bad in "" "abc" "main" "abc; rm -rf /" "$NEW extra" "$(printf '%s\n%s' $NEW $NEW)" "--help" "2222222222222222222222222222222222222222Z" "../../etc"; do
  deploy "$D" "$bad"
  check "refuses \"$(echo "$bad" | tr '\n' ' ')\" without running anything" '[ $CODE -ne 0 ] && [ ! -s "$WORK/calls" ]'
done

deploy SSH_ORIGINAL_COMMAND="bash -i" "$D"
check "refuses another command sent over SSH" '[ $CODE -ne 0 ] && [ ! -s "$WORK/calls" ]'

deploy BROKEN=$OLD "$D" $OLD
check "a broken first release isn't recorded" '[ $CODE -ne 0 ] && [ ! -e "$WORK/app/.deployed" ]'

deploy "$D" $OLD
check "the first release succeeds and is recorded" '[ $CODE -eq 0 ] && running $OLD'
check "images are downloaded before anything starts" '[ "$(line pull)" -lt "$(line " up ")" ]'

deploy SSH_ORIGINAL_COMMAND=$NEW "$D"
check "accepts a version sent over SSH" '[ $CODE -eq 0 ] && running $NEW'
check "keeps the images of the new and the previous version only" \
  'grep -q "image rm .*:$OLDER" "$WORK/calls" && ! grep -qE "image rm .*:($OLD|$NEW)" "$WORK/calls"'

deploy BROKEN=$OLD "$D" $OLD
check "a version that doesn't start fails, and the previous one runs again" '[ $CODE -ne 0 ] && running $NEW'
check "a failed release removes no images" '! grep -q "image rm" "$WORK/calls"'

deploy NO_RUNNERS=$OLD "$D" $OLD
check "a version that can't run code fails, and the previous one runs again" '[ $CODE -ne 0 ] && running $NEW'

deploy NO_RUNNERS=$OLD RUNS=off "$D" $OLD
check "without runs, runners aren't needed" '[ $CODE -eq 0 ] && running $OLD'

deploy PULL_FAILS=1 "$D" $NEW
check "a failed download leaves the running version alone" '[ $CODE -ne 0 ] && ! grep -q " up " "$WORK/calls" && running $OLD'

deploy NOT_ON_MAIN=1 "$D" $NEW
check "refuses a commit that isn't on main" '[ $CODE -ne 0 ] && ! grep -q docker "$WORK/calls"'

env PATH="$WORK/bin:$PATH" CALLS=/dev/null RUNNING="$WORK/running" TAGS= SLOW=3 HEALTH_ATTEMPTS=1 "$D" $NEW >/dev/null 2>&1 &
sleep 1
deploy "$D" $OLDER
check "refuses a second release at the same time" '[ $CODE -ne 0 ] && grep -q "Another release" "$WORK/out" && [ ! -s "$WORK/calls" ]'
wait
check "the first of the two succeeds" 'running $NEW'

exit $FAILED
