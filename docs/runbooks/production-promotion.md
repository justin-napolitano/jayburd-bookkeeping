<!-- stage-runbook: true -->
# Owner-dispatched production promotion (#547)

Owner request, 2026-12-11. Scope is the API and HTTPS gateway on a full
release. Worker deployment, database reversal, visibility changes, bank access
and category backfill remain separate. Use the existing repository visibility. The owner controls publication.
Private dispatch requires available private runner capacity.

## Decision and evidence

Reviewed these Google Cloud manuals on 2026-12-11 at section level.

- [Deployment pipelines, GitHub Actions attribute mapping](https://cloud.google.com/iam/docs/workload-identity-federation-with-deployment-pipelines)
  identifies numeric repository and owner claims. Use separate deploy trust
  pinned to the reusable workflow, caller, owner, ref and exact release.
- [Cloud Run rollouts, gradual rollout with gcloud](https://cloud.google.com/run/docs/rollouts-rollbacks-traffic-migration)
  supports no-traffic deployment and named revision traffic assignment.
  Record both previous revisions and restore them in reverse order on failure.
- [Execute jobs, execution overrides](https://cloud.google.com/run/docs/execute/jobs)
  describes per-execution arguments. Keep the stored migration job inert.
  An expired or incompatible schema requires a separate migration review.

A single combined publisher and deployer would give image builds access to
runtime configuration. Separate jobs and identities keep publication independent.
Only compatible schema 57 releases can promote unattended. A new schema needs
review of worker quiescence, failure recovery and compatibility before widening
this guard. #547 tracks acceptance, including hosted testing and rollback.

## Status and boundary

Opt in with `bash scripts/start-production-promotion.sh REVIEWED_MAIN_SHA TARGET_SHA256`
from a clean reviewed checkout using the personal owner profiles. The command
applies the dedicated Terraform root and dispatches a full build. It needs
Terraform 1.15.7, gh, gcloud and Node. Default publication stays build-only.
New impersonations expire after 90 minutes. Issued tokens can outlive this
deadline. Applying the root with release=null removes both bindings. GitHub
Actions must be available. The launcher accepts owner-selected public or
private visibility and never changes it. Public workflows and their logs are
visible to others. Restore privacy separately after the last job when needed.

## Stage ledger

1. Verify commit, target, owner, availability and current repository visibility.
2. Run tests, publish the four qualified images and recompute receipts.
3. Confirm clean 57 before idempotent migration and verify status again.
4. Stage API and gateway without traffic. Check readiness and digests.
5. Shift traffic by revision and check the anonymous auth configuration.
   The prior revisions are in the log. On a lost runner, inspect actual traffic
   and use those revisions if recovery is necessary.

## Current evidence

Synthetic cases cover altered artifacts, source drift, registry mismatch,
migration error, staging failure, failed smoke with traffic restoration and
successful promotion. Terraform tests exercise disabled and bounded federation.

## Remaining work

Confirm the first hosted promotion. An interrupted runner cannot guarantee
cleanup. The deploy identity can update code running as the three named service
accounts. Never authorize unreviewed source. No accounting effect is implied.

## PR handoff

Refs #547. No application code or SQL changes. Require both infrastructure and
Seed validation. Keep the current #544 rollout separate from this new workflow.

Zero-traffic evidence from #546 showed that the latest ready service pointer
can remain on the prior revision. Check the candidate revision directly for
Ready and the exact digest while verifying that the previous revision retains
all traffic. The synthetic rollout models distinct created and serving names.
