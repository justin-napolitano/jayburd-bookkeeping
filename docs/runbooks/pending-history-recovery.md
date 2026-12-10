<!-- stage-runbook: true -->
# Pending-history catch-up — 526

## Status and boundary

Owner requests actual60-day PostgreSQL collection under516. Known failed delivery
is quarantined; no reset/relink or privileged data repair. Sole SQL51 reservation
LINEAGE526-20261210 in65. Branch fix/526-pending-history from f240425.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Diagnosis | User status3/2/quarantined. Selected static SQL error context: complete_sync line16/P2604, pending-parent validation; no financial rows or provider payloads read |
| Design | Preserve scoped original pending reference; distinguish known link from unresolved parent. Never fabricate a missing pending amount/record |
| Implementation | Forward51 retains immutable scoped reference/hold, preserves known-parent link semantics; historical migrations1–50/checksums unchanged |
| Local gates | make check/test/build, migration-test/ledger-test, acquisition, sync-state and sync-dispatch PASS; cached exact digest Docker images used after registry EOF |
| Catch-up proof | Missing/nonpending parent, literal exact amount/date/state oracle, replay without fetch, late actual parent without history rewrite, reused-parent atomic rollback, runtime table denial, evidence immutability and guarded down refusal PASS |
| Integration | Updated with released IPv4 CLI/main; only bibliography conflict resolved, retaining both source records within the context budget. SQL51 unchanged |

## Current evidence

[Plaid Transaction states](https://plaid.com/docs/transactions/transactions-data/),
Pending and posted transactions section reviewed2026-12-10. Vendor facts:
pending/posted IDs differ, transitions span pages, pending evidence is short-lived;
details can differ, so equal amount/name is not identity. The source does not
guarantee this application's retained database contains every referenced parent.
Inference: missing or nonpending retained parent must be explicit unresolved
evidence, not an invented link or a reason to lose the entire delta. Exact live
parent variant remains uninspected; error context identifies the combined guard.

Decision526: add immutable same-namespace pending-reference evidence for each
new nonnull claim, unique by booked child and parent external ID. Resolve actual
links only to retained pending revisions; otherwise hold the unposted review item
and keep its original fields. Existing posted journals/anchors stay unchanged.
Late actual parent evidence can form a genuine link on a later source update;
the earlier unresolved reference remains immutable and a hold is never auto-cleared.
Self/contradictory/reused lineage still rejects atomically. Unknown reference
retains no fabricated financial fact. All publication and checkpoint changes
remain one serializable transaction with current scope/fence checks.

Alternatives: dropping the field loses provenance; resetting/relinking loses
stable history; blocking all source collection couples availability to an absent
transient artifact. Selected evidence separates collection from accounting
eligibility. Full normative ISO text is not newly reviewed. Existing STD01–05
Plaid2020-09-14/non-ISO JSON mapping and ISO4217 currency/exact decimal/date rules
remain unchanged. Internal evidence relation has no registered ISO20022 message;
no conformance assertion. Audit export/ISO21378 mapping is unchanged/deferred.

## Remaining work

Qualify exact source, apply
managed forward51 and independent status, then existing owner sync request may
recover only known failed/abandoned delivery. Preserve expiry2026-12-11T03:48:22Z.
Actual completion/coverage remain unproved; no direct product SQL repair.

## PR handoff

Refs526/516, Portfolio Tasks personal-infra22. No frontend/API contract change
or new provider operation; compatible existing complete_sync transport remains.
Migration rollback must preserve records and cannot erase evidence.
