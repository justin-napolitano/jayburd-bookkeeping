# Provider category evidence — 542

Accepted implementation direction, owner 2026-12-11: collect Plaid PFC evidence
and transfer it through the existing authorized API to the external analytics
stack. Do not apply categories, rules or accounting entries in this collector.

## Decision, standards and sources

This extends the local analytics-transfer profile, not an ISO 20022 bank message.
It carries vendor classification/provenance, no payment instruction or amount;
ISO 4217 identifiers and financial semantics remain in the unchanged transaction
record. ISO 21378:2019 audit provenance is relevant, but full normative text is
unread and no conformance claim is made. Existing standards.md and
analytics-transfer.md apply to the unchanged financial fields.

Reviewed on 2026-12-11: Plaid Transactions API, `/transactions/sync` options and
`personal_finance_category` schema; PFC migration guide, migration and historical
backfill sections. Sources: https://plaid.com/docs/api/products/transactions/
and https://plaid.com/docs/transactions/pfc-migration/ . Full relevant public
sections reviewed. They establish optional primary/detailed/confidence/version
metadata, explicit v2 selection and re-fetching for historical taxonomy. They do
not establish that every transaction has categories, or authorize resetting a
bank cursor. PostgreSQL17 isolation/locking sources in analytics-transfer.md
support using the existing transactional source head for committed metadata.

Alternative: rewrite financial transfer payloads. Rejected because accepted
identities are immutable and old consumers must continue working. A separate
service/database/feed scheduler is unnecessary. The existing source order can
carry metadata without changing old financial bytes.

## Compatibility and mapping

`analytics-transfer-v1` remains supported and never returns the new kind.
`analytics-transfer-v2` additionally returns `provider_category` records. Their
identity is `observation_id:pfc:metadata_revision`; `observation_revision` names
the independently immutable financial revision on which evidence was observed.
Payload retains entity/book/source/observation IDs, metadata revision, observed
time (`recorded_at`), acquisition set/page and source-page SHA256, source profile,
booked date and `personal_finance_category`. The latter uses the existing sidecar
profile: presence, version, primary, detailed, confidence, unavailable_reason.
Null, omitted, incomplete and unsupported metadata stay explicit; never infer a
version or confidence score. These are Plaid evidence, not ledger classifications.

Category-only changes append to the same committed per-source order and wake
the existing outbox. V2 cursors bind the profile; v1 cursor bytes remain valid
only for v1. Inventory includes retained category revisions even outside its
financial date window, so metadata is not silently lost at snapshot handover.
V2 target bootstrap scans changes from zero using a separate checkpoint namespace;
it reuses accepted identical financial facts without rewriting them. Every page
rechecks the existing workload grant/current owner authority.

Only already retained category sidecars are seeded by forward56. Existing raw
provider artifacts are not agent-readable input. Future changes capture evidence
from normal sync responses with explicit PFCv2 options. Historical evidence not
previously retained requires a separately proven bounded runtime re-fetch; no
provider cursor reset or claim of historic completeness is authorized here.

## Acceptance and rollout

Named synthetic tests must prove unchanged v1 payload hashes/cursors, v2 metadata
identity, category-only delta/outside-window delivery, source authorization,
rollback/commit ordering, immutable target conflict rejection and repeated target
acceptance. Unknown/null PFC tests remain applicable. Deploy source migration/API
before selecting v2 externally; enable evidence capture only on the consumer.
Paid Refresh/Enrich products, new polling and journals are excluded.
