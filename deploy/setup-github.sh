#!/bin/bash
# Prepares GitHub for releases: who may release, the server's access, and the
# rules for main. Run it once, on your own computer. Running it again is safe.
# Usage: deploy/setup-github.sh [private deploy key, ~/deploy_key by default]
set -euo pipefail

REPO=imansyaefulloh/golang-for-java-developers
HOST=golang-for-java-developers.imans.dev
DEPLOY_USER=deploy-golang
# The server's identity. On the server: ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
FINGERPRINT=SHA256:aYgnOMKghjujIEyC9N1wJf8KxxGGAinH9cRJZPigQTg
KEY="${1:-$HOME/deploy_key}"

fail() {
  echo "$1" >&2
  exit 1
}

[ -r "$KEY" ] || fail "There is no deploy key at $KEY"
gh auth status >/dev/null 2>&1 || fail "Log in first: gh auth login"

known="$(mktemp)"
trap 'rm -f "$known"' EXIT
ssh-keyscan -t ed25519 "$HOST" 2>/dev/null >"$known"
[ "$(ssh-keygen -lf "$known" | cut -d' ' -f2)" = "$FINGERPRINT" ] || fail "$HOST isn't the expected server. Nothing was changed."
answer="$(ssh -n -o BatchMode=yes -o IdentitiesOnly=yes -o "UserKnownHostsFile=$known" -i "$KEY" "$DEPLOY_USER@$HOST" 2>&1 || true)"
[[ "$answer" == *"Expected a full 40-character commit SHA"* ]] || fail "The key doesn't start the release script. Nothing was changed. The server said: $answer"
echo "ok  the key works"

# First, so no other branch can ever read the secrets.
gh api --silent --method PUT "repos/$REPO/environments/production" --input - <<'JSON'
{"deployment_branch_policy": {"protected_branches": false, "custom_branch_policies": true}}
JSON
policies="repos/$REPO/environments/production/deployment-branch-policies"
branches="$(gh api "$policies" --jq '[.branch_policies[].name] | join(" ")')"
[ -n "$branches" ] || gh api --silent --method POST "$policies" -f name=main -f type=branch
branches="$(gh api "$policies" --jq '[.branch_policies[].name] | join(" ")')"
[ "$branches" = main ] || fail "The environment allows these branches, not only main: $branches"
echo "ok  only main can release"

gh secret set DEPLOY_SSH_KEY --env production --repo "$REPO" <"$KEY"
gh secret set DEPLOY_HOST --env production --repo "$REPO" --body "$HOST"
gh secret set DEPLOY_USER --env production --repo "$REPO" --body "$DEPLOY_USER"
gh secret set DEPLOY_KNOWN_HOSTS --env production --repo "$REPO" <"$known"
echo "ok  GitHub can reach the server"

if [ -z "$(gh api "repos/$REPO/rulesets" --jq '.[] | select(.name == "Protect main") | .id')" ]; then
  gh api --silent --method POST "repos/$REPO/rulesets" --input - <<'JSON'
{
  "name": "Protect main",
  "target": "branch",
  "enforcement": "active",
  "conditions": {"ref_name": {"include": ["refs/heads/main"], "exclude": []}},
  "rules": [
    {"type": "deletion"},
    {"type": "non_fast_forward"},
    {"type": "pull_request", "parameters": {
      "required_approving_review_count": 0,
      "dismiss_stale_reviews_on_push": false,
      "require_code_owner_review": false,
      "require_last_push_approval": false,
      "required_review_thread_resolution": false
    }},
    {"type": "required_status_checks", "parameters": {
      "strict_required_status_checks_policy": false,
      "required_status_checks": [
        {"context": "web", "integration_id": 15368},
        {"context": "server", "integration_id": 15368},
        {"context": "compose", "integration_id": 15368},
        {"context": "sandbox", "integration_id": 15368},
        {"context": "e2e (1)", "integration_id": 15368},
        {"context": "e2e (2)", "integration_id": 15368},
        {"context": "e2e (3)", "integration_id": 15368}
      ]
    }}
  ]
}
JSON
fi
echo "ok  main needs a pull request and green checks"

# Last, because from now on a merge into main releases the site.
gh variable set DEPLOY_ENABLED --repo "$REPO" --body true
echo "ok  releases are on"
echo
echo "Finished. Merging dev into main now releases the site."
echo "The key is no longer needed here: rm $KEY $KEY.pub"
