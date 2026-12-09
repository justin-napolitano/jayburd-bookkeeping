<!-- stage-runbook: true -->
# Sixty-day ingestion and analytics separation

## Status and boundary

2026-12-09: owner direction recorded; actual Production resumption pending.
[516](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/516) owns the
60-day PostgreSQL import; [517](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/517)
owns external BigQuery reporting/categorization. This branch is documentation only.
No cloud/provider/database writes, financial records or credentials are involved.

## Stage ledger

| Stage | Outcome |
| --- | --- |
| Reconstruct | Main0dab217; 514 deployed dev automation, separate Production history in375/337. Actual187-row Production import found; activation expired November3. |
| Narrow | Owner selected60 days, PostgreSQL for transactions/books, BigQuery for analytics. Existing delivered features are preserved and no longer gate ingestion. |
| Record | Issues516/517 and ADR0007 capture responsibilities, bounded acceptance and sequencing. |
| Inspect runtime | Read-only gcloud describe failed before metadata: authentication DB access outside writable workspace. No SDK credential copying or identity bypass. |
| Activate/import | Not executed; fresh runtime/authorization and concrete finite activation metadata required. |

## Current evidence

Historical Production count187 is not a fresh query and not complete coverage proof.
Plaid initialization/history and Google Datastream overview selected sections were
read; exact sources and alternatives are in [ADR0007](../decisions/0007-ingestion-and-analytics-boundary.md).
No data model or numeric mapping was invented. No migration is needed for this
documentation change. Documentation links/diff and stage-runbook guard are checked
before commit; no application code changed, so application tests are not rerun.

## Remaining work

1. Restore supported owner cloud execution context and obtain redacted readback of
   the existing Production API/workers/schedules, current authorization and sync
   state. Keep dev/Sandbox out of the real-account proof.
2. Pin current account, dated60-day window/timezone and finite activation expiry;
   renew bank access through normal owner sign-in only if required. Resume cursor.
3. Run supported acquisition; verify all pages, stored source rows/revisions,
   coverage/gaps and retry behavior through bounded non-payload tooling.
4. Demonstrate a subsequent update and visible last-success/error/catch-up state.
5. Separately review and implement the BigQuery read model/transport. Existing
   reporting/categorization deprecation follows dependency review and replacement.

## PR handoff

Branch `plan/60-day-ingestion-bigquery`, issues516/517. Documentation only; no
runtime flags, posted history, labels, grants, schedules or production consent
changed. Do not mark516 complete on merge. Actual ingestion evidence must follow.
