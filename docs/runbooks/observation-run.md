<!-- stage-runbook: true -->
# Sixty-day monitored sync — 532

## Status and boundary

In progress on feat/532-observation-run from a821ec5; owner explicitly authorized
60-day operation to2027-02-08T16:11:54Z. Historical516 accepted and closed; no
re-import needed. Portfolio personal-infra22, sole forward53 OBS532-20261210.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Scope | Existing account/Item/cursor, finite60day maximum and original owner approval |
| Decision | observation-run contract, explicit one-stream publisher opt-in/daily catch-up and sanitized health |
| Monitoring | Google counter/PromQL; console-only pending explicit email preference; new root4 tests pass |
| Synthetic SQL | Migrations1–53 up; connection-state suite passes including Production60day renewal, replay/current authority/cursor invariants |
| Catch-up | Real restricted SQL/consumer/provider proof passes: daily once, unchanged-source identity, pause/expiry/revocation/foreign login denial |
| Local checks | make check/build pass; syncdispatch/worker/API runtime tests pass; full socket tests require hosted CI because local bind is denied |
| Infrastructure | Observation4/runtime11/acquisition11 mocked plans pass |
| Runtime sockets | Complete ownercli/workerruntime/webhookhost tests pass in isolated Linux containers; no inherited owner auth or external network |
| Release | PR533 opened by justin-napolitano; full hosted Seed and Infrastructure checks pending |
| Cloud monitoring | Metric jayburd_observation_health created; alertPolicies/18059785865453589762 created disabled with server-validated PromQL; no notification channels. Enable only after live heartbeat/source activation proof |
| Quarantine | Real restricted SQL reports unknown outcomes as quarantined, excludes explicitly recovered terminal history, and preserves immutable receipts |
| Reversibility | Disposable template53 down/up passes; merged1–52 unchanged |
| Year boundary | Discovered installed reference end2027-01-01; approved observation contract now appends only immutable USD/840/2 coverage through Feb8 from the same pinned SIX release. Rollover fixture passes exact replay/anchor/conflict/overlap/date/precision/role denials with zero journals/policies; final migration1–53 up and daily catch-up pass |
| CI repair | Final36f1f44 frontend/infrastructure passed; validate failed Go formatting on source_approval_integration_test.go. Corrected; pending next exact-source qualification |
| Delta metric review | Monitoring totals nonnegative DELTA samples with sum_over_time, including constant per-minute counts; rejects cumulative increase formulation. Revalidate disabled cloud policy before enabling |
| Ingestion delay | Both log-metric windows10 minutes per Google guidance; persistent delayed unhealthy events remain visible |
| Exact grants | CI reached observer privilege audit; register only observation_catchup/observation_health in the publisher allowlist. Observer and all direct-table/reference-install privileges remain denied |
| Fixture correction | Connection runner has API/sync logins only: publisher reference-install denial now checks its effective PostgreSQL group ACL, retaining actual API/sync denial sessions. Renewal/rollover checks passed before this fixture-only failure |

## Current evidence

API/publisher/sync/receiver healthy, existing mandate ends2026-12-11T03:48:22Z.
No60-day activation claimed yet. Original source/credentials/cursor preserved.
Existing1–52 immutable; no owner state/credential files or actual financial rows read.

## Remaining work

Implement and prove53, source/runtime/CLI caps, explicit stream scheduling/health,
monitoring resources and end-gated alerts; qualify/merge/deploy/apply managed53;
normal owner activation and exact bounded readback before run is active.

## PR handoff

Refs532,375,58,528. User authorizes60-day run and monitoring, not indefinite access,
new provider products, extra accounts, bank reauthentication bypass or data export.
