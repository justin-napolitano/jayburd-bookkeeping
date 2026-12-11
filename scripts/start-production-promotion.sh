#!/usr/bin/env bash
# Start one explicitly selected full release. No long-lived GitHub/cloud keys.
set -euo pipefail
cd "$(dirname "$0")/.."
repo=justin-napolitano/jayburd-bookkeeping
sha=${1:?supply reviewed main SHA}
hash=${2:?supply reviewed target SHA256}
test "$#" = 2
test "$(gh api user --jq .id)" = 55423093
test "$(gh api "repos/$repo/commits/main" --jq .sha)" = "$sha"
test "$(git rev-parse HEAD)" = "$sha"
test -z "$(git status --porcelain)"
# Visibility is owner-controlled. No repository administration token is needed.
visibility=$(gh repo view "$repo" --json visibility --jq .visibility)
case "$visibility" in
  PRIVATE|PUBLIC) echo "Using existing repository visibility $visibility" ;;
  *) exit 1 ;;
esac
test -n "$(gcloud auth list --filter=status:ACTIVE --format='value(account)')"
test -z "$(gh run list -R "$repo" -w build-production-images.yml --limit 20 --json status --jq '.[]|select(.status!="completed")|.status')"
node scripts/production-image-build.mjs target deploy/production-build-target.json "$hash" >/dev/null
expiry=$(node -e 'const d=Date.parse(require("./deploy/production-build-target.json").expiresAt);if(d<Date.now()+5400000)process.exit(1); console.log(new Date(Date.now()+5400000).toISOString().slice(0,19)+"Z")')
# Use an isolated root, locked provider and the production foundation backend.
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
cp infra/gcp/production-promotion/{main.tf,versions.tf,variables.tf,outputs.tf,.terraform.lock.hcl} "$root"
GOOGLE_OAUTH_ACCESS_TOKEN=$(gcloud auth print-access-token)
export GOOGLE_OAUTH_ACCESS_TOKEN
terraform -chdir="$root" init -input=false -lockfile=readonly
terraform -chdir="$root" apply -input=false -auto-approve -var="release={sha=\"$sha\", expires=\"$expiry\"}"
unset GOOGLE_OAUTH_ACCESS_TOKEN
test "$(gh api "repos/$repo/commits/main" --jq .sha)" = "$sha"
gh workflow run build-production-images.yml -R "$repo" --ref main -f promote=true -f backend_only=false -f "target_sha256=$hash"
echo "Release dispatched. New impersonation grants expire at $expiry."
