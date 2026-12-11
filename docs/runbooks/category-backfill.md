<!-- stage-runbook: true -->
# Category backfill

## Status and boundary

Issue 544. Bounded historical evidence for the existing authorized account.
Forward 57 reserved. No live backfill has run.

## Stage ledger

- Reviewed the existing scoped history reader and provider taxonomy options.
- Recorded the matching and retained provenance contract.

## Current evidence

The deployed sync captures future response categories. The deployed transfer
can carry historical metadata once it is retained. Disposable PostgreSQL
accepted schema 1–57. The composed history test proved mismatch exclusion,
category publication, idempotent replay, stale pin rejection and unchanged
financial revisions, journals and bank cursor. The existing v2 integration
proof also passed against schema 57.

## Remaining work

Qualify the history scan, SQL publication and operator path before deploying.
Run a 60-day scoped backfill and verify aggregate populated categories in BigQuery.

## PR handoff

Preserve the existing authorization deadline and cursor. Use fictional inputs in tests.
