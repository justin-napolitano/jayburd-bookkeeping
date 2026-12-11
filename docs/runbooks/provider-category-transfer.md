<!-- stage-runbook: true -->
# Provider category transfer — 542

## Status and boundary

Export implementation in progress. Existing bank collection and v1
analytics transfer stay active. This branch contains only 542; CLI work remains
in its separate worktree. No provider credentials or personal records inspected.

## Stage ledger

- 2026-12-11: verified source main5fc073b, existing sidecar48 and transfer54/55;
  owner approved capture/export. Forward56 reserved under COLLECTOR537-20261211.
- Recorded compatibility/standards decision before SQL changes.
- Owner explicitly approved temporary public repositories and deployment after
  the billing gate.543/63 checks restarted; restore private after rollout.

## Current evidence

Source review establishes an unenabled capture path and an omitted export path.
Synthetic PG17 fresh1–56 install, empty56 down/up and restricted transfer suite
pass. TestCategory56Transfer composes acquisition→retained sidecar→v1/v2 API and
proves category-only/outside-window changes, identity, no financial rewrite,
cross-profile cursor denial and current-source revocation. Existing Category48
retention/recovery/unknown metadata tests pass. External18 synthetic tests pass.
Pinned Terraform1.15.7 clean-copy Production acquisition mocks:13 pass,
including consumer-only provider evidence selection. External Terraform mocks:2
pass. No Terraform apply or owner backend/state/variable files were used.

`make check build` pass. Native socket tests hit host bind EPERM; the complete
`go test -race ./...` passes in isolated Linux Go1.27.2 (not the pinned release
toolchain). Generated OpenAPI/typecheck,791 web tests and production compilation
pass. Shared local node_modules caused standalone tracing warnings; this is not
a deployable frontend artifact. Required hosted migration/ledger/browser gates
and pinned production build remain separate.

Production same-image capture revision jayburd-prod-acquisition-sync-pfc542-1211
is Ready/ConfigurationsReady/RoutesReady with100% traffic at18:34:50Z.
Image b0343fdee62e0eeffcf1b000c3bd9457f6a761158778fc32aea0054e1f2218cd,
same sync service account and all16 prior args; only automatic-categories=true
added. Deadline remains2027-02-08T16:11:54Z. Production API has no automatic
category flag, so collector capture does not enable its classification worker.
Local manual sync could not authenticate (session unavailable); no credentials
were inspected and no owner impersonation attempted. No SQL56/export-v2
release or populated production BigQuery category claim yet.

## Remaining work

Source PR543 and external personal-infra PR63 are open. Initial Actions runs
were refused before startup for billing. Owner-approved public visibility now
allows the required checks to run. First infrastructure execution found a
Terraform formatter difference; the test file now uses pinned1.15.7 formatting.
No failing-check merge or managed release bypass.
Source IaC now exposes runtime.provider_categories to preserve capture selection
on future reviewed deployments. Qualify/review/release56 and external-v2 once
Actions runs. Historical uncaptured transactions need bounded runtime backfill proof.

## PR handoff

Links issue542 and parent537. Restore repository private after release; merged migrations immutable
and February8 authorization deadline unchanged. No accepted financial fact rewrite,
provider cursor reset, paid product or accounting mutation.
