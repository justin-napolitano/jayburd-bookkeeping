#!/usr/bin/env bash
# Owner-approved, backward-compatible full release. Never roll back SQL.
set -euo pipefail
project=jayburd-bookkeeping-dev
region=us-central1
repo=justin-napolitano/jayburd-bookkeeping
[[ "$CLOUDSDK_CORE_PROJECT" == "$project" && "$GITHUB_SHA" =~ ^[a-f0-9]{40}$ && "$GITHUB_RUN_ID" =~ ^[1-9][0-9]+$ ]] || exit 1
[[ "${GITHUB_ACTIONS:-}" == true && "${GITHUB_EVENT_NAME:-}" == workflow_dispatch && "${GITHUB_REF:-}" == refs/heads/main ]] || exit 1
images="$RUNNER_TEMP/images.json"
# Recheck source freshness at each irreversible transition.
fresh() {
  [[ "$(gh api "repos/$repo/commits/main" --jq .sha)" == "$GITHUB_SHA" ]] || exit 1
  node scripts/production-image-build.mjs target deploy/production-build-target.json "$TARGET_SHA256" >/dev/null
}
# Keep gcloud output restricted to non-sensitive rollout metadata.
run() { gcloud run "$@" --project "$project" --region "$region" --quiet; }
image() { jq -er ".$1" "$images"; }
# Reject split traffic, tagged routes and updates already in flight.
current() {
  run services describe "jayburd-prod-$1" --format='json(status.traffic,status.conditions,status.latestReadyRevisionName,status.latestCreatedRevisionName,spec.template.spec.containers[0].image)' |
    jq -er --arg expected "${2:-}" '.status | select(.latestCreatedRevisionName == $expected or ($expected == "" and .latestReadyRevisionName == .traffic[0].revisionName))
      | select(any(.conditions[]; .type=="Ready" and .status=="True"))
      | select((.traffic|length)==1 and .traffic[0].percent==100 and .traffic[0].tag==null)
      | .traffic[0].revisionName | select(type=="string" and length>0)'
}
# Use a named revision to avoid implicitly following a subsequent rollout.
shift_traffic() {
  run services update-traffic "jayburd-prod-$1" --to-revisions="$2=100" >/dev/null &&
    [[ "$(current "$1")" == "$2" ]]
}
# Restore previous routing on failed smoke, signal, or partial promotion.
cleanup() {
  local result=$?
  trap - EXIT INT TERM
  if (( result != 0 )); then
    if [[ "$web_moved" == yes ]]; then shift_traffic web "$old_web" || echo '::error::Gateway rollback needs attention'; fi
    if [[ "$api_moved" == yes ]]; then shift_traffic api "$old_api" || echo '::error::API rollback needs attention'; fi
  fi
  exit "$result"
}
# A candidate must pass startup probes without receiving production traffic.
stage() {
  local name="jayburd-prod-$1" suffix="r$GITHUB_RUN_ID" digest ready
  digest=$(image "$1")
  run services update "$name" --image="$digest" --revision-suffix="$suffix" --no-traffic >/dev/null
  ready=$(run services describe "$name" --format='value(status.latestCreatedRevisionName)')
  run revisions describe "$name-$suffix" --format='json(status.conditions,status.imageDigest)' |
    jq -e --arg digest "$digest" '.status | .imageDigest==$digest and any(.conditions[]; .type=="Ready" and .status=="True")' >/dev/null || exit 1
  [[ "$ready" == "$name-$suffix" && "$(current "$1" "$name-$suffix")" == "$2" ]] || exit 1
  [[ "$(run services describe "$name" --format='value(spec.template.spec.containers[0].image)')" == "$digest" ]] || exit 1
}
# Override only the current execution. The stored job stays expired and status-only.
migrate() {
  run jobs execute jayburd-prod-migrate --wait --args="-action=$1,-instance=$project:$region:jayburd-dev,-environment=production,-database=bookkeeping_prod,-approval-expires-at=$expiry" >/dev/null
}
fresh
for component in api web worker migrate; do
  ref=$(image "$component")
  [[ "$ref" =~ ^us-central1-docker\.pkg\.dev/jayburd-bookkeeping-dev/jayburd-prod/$component@sha256:[a-f0-9]{64}$ ]] || exit 1
  [[ "$(gcloud artifacts docker images describe "$ref" --format='value(image_summary.digest)')" == "${ref##*@}" ]] || exit 1
done
old_api=$(current api)
old_web=$(current web)
echo "Prior traffic $old_api $old_web"
expiry=$(node -e 'console.log(new Date(Math.min(Date.now()+900000,Date.parse(require("./deploy/production-build-target.json").expiresAt))).toISOString().replace(/\.\d+Z$/, "Z"))')
fresh
run jobs update jayburd-prod-migrate --image="$(image migrate)" >/dev/null
# Only a clean v57 ledger is compatible with this unattended policy.
migrate status
migrate up
migrate status
stage api "$old_api"
stage web "$old_web"
fresh
[[ "$(current api "jayburd-prod-api-r$GITHUB_RUN_ID")" == "$old_api" && "$(current web "jayburd-prod-web-r$GITHUB_RUN_ID")" == "$old_web" ]] || exit 1
api_moved=no
web_moved=no
trap cleanup EXIT
trap 'exit 130' INT TERM
api_moved=yes
shift_traffic api "jayburd-prod-api-r$GITHUB_RUN_ID" || exit 1
web_moved=yes
shift_traffic web "jayburd-prod-web-r$GITHUB_RUN_ID" || exit 1
[[ "$(curl -4 -sS --retry 2 --max-time 15 --output /dev/null --write-out '%{http_code}' https://jayburd-prod-web-9088794002.us-central1.run.app/api/auth-config)" == 200 ]] || exit 1
echo "Verified API and gateway r$GITHUB_RUN_ID at $GITHUB_SHA"
