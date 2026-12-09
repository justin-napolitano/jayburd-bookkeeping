# ADR 0007: Operational ingestion and external analytics

## Decision and status

Owner-selected direction, 2026-12-09. Execute [516](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/516)
first; [517](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/517)
owns the separate analytics delivery. This accepts the architecture and priorities,
not a claim that the expired Production activation has been renewed.

Jayburd owns bank connection lifecycle, authorized acquisition, reliable incremental
sync, retained transaction evidence, books, and their PostgreSQL write integrity.
BigQuery owns derived categorization, analytical models and reporting outside the
Jayburd application. Warehouse availability must never gate transaction ingestion.
PostgreSQL remains authoritative; do not add application-side dual writes.

The immediate acceptance target is the last **60 days** for the existing authorized
checking account, followed by ongoing updates. Freeze explicit business-date
boundaries and timezone at execution. For an as-of date of 2026-12-09, the last
60 completed calendar days are `[2026-10-10, 2026-12-09)`; this example is not a
renewable authorization or a claim of observed coverage.

## Data responsibilities

| PostgreSQL / Jayburd | BigQuery / separate analytics |
| --- | --- |
| Stable source and account IDs; authorized scope and book membership | Allowlisted, scoped projection with stable source/revision/book keys |
| Exact original amount/currency, source dates, pending/booked/removed state | Exact copies of approved fields; explicit decimal/type mapping |
| Immutable source revisions, provenance, durable checkpoints and receipts | Revision-aware categories, rule/model versions, confidence and provenance |
| Book entries and their existing integrity, authority and recovery rules | Spending reports, aggregations and analytical views |

Analytical labels must not rewrite source descriptions, dates, amounts or immutable
book entries. A category is a derived result tied to a source revision. Any future
write-back affecting books is a separate explicit command and reviewed contract.
Provider-supplied category metadata may remain source evidence; retaining it is not
running Jayburd's own categorization engine.

## Scope and migration boundaries

- Resume the existing Item/account/cursor after current authority and credential
  checks. Do not relink or reset it merely to change the acceptance window.
- Request 60 days at initialization of any separately authorized new Item through
  a reviewed supported configuration. Existing Items may return older data. The
  60-day target is not a retention purge or a license to skip delta pages; keep
  required changes/removals and preserve prior approved evidence.
- Storing source transactions requires no categories, journal creation, reports,
  new bank products, or new frontend. Retain normal secure bank reauthorization
  and small operational status/recovery controls when needed.
- Freeze additional in-app reporting/categorization features as an ingestion
  dependency. Existing code, migrations, labels, books, journals and recovery
  remain preserved. A later dependency-reviewed change can retire their surfaces;
  this document neither removes them nor toggles deployed financial runners.
- Export only a reviewed operational read model, not credential references,
  raw provider envelopes or unrestricted tables. Review destination, access,
  retention, deletions, exact money types and scope before exporting real records.
- A restartable scheduled projection is a candidate for the small workload;
  managed PostgreSQL CDC/Datastream is an alternative. Compare cost, delay,
  backfill and change/removal semantics before selecting either. No warehouse
  resource, scheduler, database grant or billed service is created here.

## Evidence and current execution boundary

The actual Production receipt in [375](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/375)
must be read with the corresponding [mandate337](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/337):
one checking stream previously published 187 observations/review rows and zero
journals. The finite activation expired 2026-11-03T04:00:00Z. This is historical
ingestion proof, not today's database count, independently reconciled values, or
permission to pretend the worker is still active. The issue is the authoritative
receipt if a specific historical comment link changes.

The current workspace cannot perform a fresh gcloud readback: the SDK fails when
accessing its writable authentication database outside the allowed workspace.
No credentials are copied and no substitute identity or SQL session is used.
Restore the supported owner execution context before runtime mutation. Actual
activation must pin the existing account, finite expiry, interval and current
resource versions. The owner's request authorizes progressing this goal; it does
not make a missing concrete activation artifact or expired scope current.

## Sources, alternatives and standards

Selected sections read 2026-12-09:

1. Plaid, [Introduction to Transactions](https://plaid.com/docs/transactions/),
   “How much transaction history is available” and “Integration overview”.
   `days_requested` applies to initialization; existing Items accumulate history;
   sync persists cursors, traverses every page and restarts a mutated update loop.
   These sections establish provider behavior, not guaranteed bank coverage or
   permission to renew an Item. The project inference is to preserve the existing
   cursor and measure a separate 60-day acceptance window.
2. Google Cloud, [Datastream overview](https://docs.cloud.google.com/datastream/docs/overview),
   overview and experience elements. PostgreSQL-to-BigQuery replication and
   backfill/CDC are supported mechanisms. This does not establish workload cost,
   app-specific type fidelity, grants or privacy approval. Compared with scheduled
   exports, managed CDC may reduce ongoing replication code but adds a separately
   operated service and source/destination configuration. Transport remains open.
3. Existing [schema ownership](0004-schema-ownership.md),
   [provider runtime](../contracts/provider-runtime-boundaries.md) and
   [artifact policy](../contracts/artifact-backed-accounting.md) remain in force.

This is an architecture/ownership decision, not a new financial message or export
schema. Existing ISO 4217 currency/version and date/exact-money contracts remain
unchanged. The future analytical exchange requires its own mapping and applicable
standards assessment before implementation; no new ISO conformance is asserted.

## Acceptance and revisit conditions

516 requires fresh runtime readback, authorized complete paginated import,
redacted per-account/date coverage and gap checks, replay without duplication,
and a demonstrated ongoing update/catch-up. No journal or category is required.
An empty response or provider historical-complete flag alone does not prove coverage.

517 requires a synthetic independent projection parity test, revision/removal
propagation, crash/replay/watermark recovery, exact currency/amount tests and scope
isolation before real export. BigQuery downtime must not prevent a committed
PostgreSQL source import. Revisit transport when measured latency or volume changes;
do not broaden data scope or reactivate retired UI work to solve an ingestion gap.
