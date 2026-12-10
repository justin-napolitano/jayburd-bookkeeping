<!-- stage-runbook: true -->
# Pending-history catch-up — 526

## Status and boundary

Owner requests actual60-day PostgreSQL collection under516. Known failed delivery
was quarantined; normal owner recovery now completed generation4 at04:48:07Z.
No reset/relink or privileged data repair. SQL51 reservation
LINEAGE526-20261210 released in65 after managed delivery. Source branch
fix/526-pending-history from f240425; actual handoff ops/526-migration-release.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Diagnosis | User status3/2/quarantined. Selected static SQL error context: complete_sync line16/P2604, pending-parent validation; no financial rows or provider payloads read |
| Design | Preserve scoped original pending reference; distinguish known link from unresolved parent. Never fabricate a missing pending amount/record |
| Implementation | Forward51 retains immutable scoped reference/hold, preserves known-parent link semantics; historical migrations1–50/checksums unchanged |
| Local gates | make check/test/build, migration-test/ledger-test, acquisition, sync-state and sync-dispatch PASS; cached exact digest Docker images used after registry EOF |
| Catch-up proof | Missing/nonpending parent, literal exact amount/date/state oracle, replay without fetch, late actual parent without history rewrite, reused-parent atomic rollback, runtime table denial, evidence immutability and guarded down refusal PASS |
| Integration | Updated with released IPv4 CLI/main; only bibliography conflict resolved, retaining both source records within the context budget. SQL51 unchanged |
| Review/merge | PR527 merged a59f2dc after focused949cd31 review/all affected local gates. Hosted PR jobs were still pending and explicitly disclosed; no bypass flag. Canonical Production qualification remains before managed apply |
| Subsequent PR gates | All five exact949cd31 PR checks subsequently PASS, including validate25m55s; not claimed passed before merge |
| Build | Owner/main/manual48470161714 attempt1 all seven jobs PASS. Four receipts regenerated against exact source/actor/workflow/target and independent registry digests matched; builder pool/provider disabled verified |
| Backup | Fresh managed1796875781491 SUCCESSFUL04:11:12Z, before schema51; no dump or rows inspected |
| Managed51 | Qualified migrate98589e8b image: up2f6pw succeeded04:43:11Z; default restored to status. Independent statuscv4c4 succeeded04:44:33Z, validating clean51 and all embedded checksums |
| Privacy | All running/queued Actions completed; repository restored private, builder pool/provider disabled. API/worker images and source/runtime expiry unchanged |
| Handoff | Owner explicit known-failure request recover526-20261210 completed: requested4/completed4, queued=false, delivery succeeded, no errors/lease, last_completed_at2026-12-10T04:48:07.134186Z |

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

Qualified source target: `a59f2dc5b8bbf99958a1b6567f626b40b4f3b33c`.
Build: https://github.com/justin-napolitano/jayburd-bookkeeping/actions/runs/48470161714 .
Repository temporarily public under owner's prior until-workflow-complete mandate.
Initially no hosted PR jobs appeared while the repository was private and the base
conflicted; the public window and resolved base preceded successful checks.
Clean native owner CLI rebuilt at a59f2dc, modified=false, retaining --ipv4.
Existing API/workers still use the previously qualified f240425 images; this
repair needs a compatible forward migration, not another frontend deployment.

Qualified image prefix: `us-central1-docker.pkg.dev/jayburd-bookkeeping-dev/jayburd-prod/`.

| Component | Verified digest | Use |
| --- | --- | --- |
| migrate | sha256:98589e8b9197a563543b63ee67a5cc96559317dfd3721c8330333d5fd33452fb | Actual managed51 up/status |
| api | sha256:287ede1688f57abe5680d012b353e644a0f406f30ebbbca065de694738df7c35 | Candidate only |
| web | sha256:af4671a3a538ba950028a9ca643ecf3b0d0c0dcfa7cfbe95db416613ac0eccc4 | Candidate only |
| worker | sha256:6068375514bbdecb83229eef26eee13b732fe6a4d26bb8b2874d93935e9e4346 | Candidate only |

Full execution names: `jayburd-prod-migrate-2f6pw`,
`jayburd-prod-migrate-cv4c4`. Dedicated existing migrator identity, one task,
up/status-only arguments target bookkeeping_prod on the existing shared
jayburd-bookkeeping-dev:us-central1:jayburd-dev instance, finite06:00Z operator
deadline. No down/ad hoc SQL/data fix. A nested SDK readback lacked local auth-DB
write access; standalone normal SDK reads matched all four registry digests.
GitHub account drift to corporate was detected before artifact work and failed
closed; personal account restored. No corporate write was made by that attempt.

## Remaining work

Owner recovery and actual fresh completion are confirmed. Parent516 retains
bounded actual count/date/60-day coverage/gap evidence and a subsequent incremental
catch-up receipt. This status alone is not independent financial-value equality or
60-day completeness. Preserve expiry2026-12-11T03:48:22Z.
No direct product SQL repair.
Follow-up528 owns sanitized quarantine diagnostics and bounded collection evidence.

## PR handoff

Refs526/516, Portfolio Tasks personal-infra22. No frontend/API contract change
or new provider operation; compatible existing complete_sync transport remains.
Migration rollback must preserve records and cannot erase evidence.
