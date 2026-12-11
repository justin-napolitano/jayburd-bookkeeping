# API analytics transfer — 534

Owner-approved direction 2026-12-10, personal-infra36: source API → external
Singer → BigQuery; source-change CloudEvents plus daily reconciliation. No15-minute
polling, database exports, new accounting entries or collector SQL access.

## Decision and evidence

Scope: original banking.source_observation/revision streams, one explicit source
per transfer grant. Native private-registry collections are a different contract.
Go verifies identity; restricted SQL owns source authorization and cursor semantics.
Reuse the existing acquisition publisher's scheduled outbox relay, not an extra
transaction-data polling scheduler. Publish network calls only after SQL commit.
The relay rechecks its existing acquisition sync-delivery binding, restricted
publisher login, current service memberships and enabled connection worker on
both notification reads and acknowledgement (forward55 corrects composition).

Reviewed PostgreSQL17 transaction isolation and explicit-lock sections establish
MVCC visibility and transaction-duration row locks. Inference: a per-source head
row incremented in the inserting transaction serializes committed change numbers;
sequence allocation or timestamps alone can skip late commits. This small retained
source-change/outbox index is not another ledger or analytical event store.
Alternative managed database export was rejected by the owner; UI activity drills
exclude lifecycle facts and cannot be treated as a complete feed.

## Financial profile

Local JSON profile analytics-transfer-v1, not a registered ISO20022 exchange or
ISO21378 audit-conformance claim. Applies existing standards.md applicability:
ISO4217 identifiers, immutable currency-version/minor-unit/source-release metadata;
original amount and lexeme are decimal strings, direction is inflow/outflow/zero;
booked_date is a source calendar date, recorded_at is revision publication time.
Keep observation/revision/previous revision and explicit booked/pending/removed
states; no invented balance, classification, valuation or manual journal.
Internal wake-up CloudEvents1.0.2 carries identifiers/watermarks only and does not
map to a bank financial instruction. Full normative ISO text remains unread.

## Workload grants

Normal verified owner MFA authorizes/revokes through CLI/API. Only the original
source creator with current source read/import membership may delegate this first
profile. The collector's Google signed token must match configured API audience,
accounts.google.com issuer, verified service-account email and immutable numeric
subject in the nonexpired/nonrevoked source grant. No email-as-identity mapping,
caller actor field, owner impersonation, credentials file or database grant.
Grants are immutable except revocation. New expiry/identity requires a new grant.
Every page rechecks owner/source authority and current grant state before data.

## Changes and inventory

Append one immutable change row per source observation revision, plus source
metadata revisions. A head-row upsert allocates its sequence under a transaction
row lock; rollback leaves neither head increment nor change/notification intent.
Initial migration seeds already committed history deterministically. Reads pin a
committed head and page immutable changes up to it, so concurrent commits appear
in the next delta, never between an acknowledged cursor and its true source data.

Inventory takes a 1–60day inclusive source-date window and picks each observation's
latest revision at the pinned head. It includes all states. Delta ignores booking
dates and includes changes/removals outside prior windows. Opaque cursor binds
grant, mode, selectors, through-head and last row. Complete page returns the next
delta checkpoint; only the external target can acknowledge it after durable write.
Reconciliation uses inventory plus delta to bring the target to a compatible
watermark; incomplete pages never authorize target deletion.

## Acceptance

Named synthetic transfer tests must cover exact amounts/currencies, source grants,
cross-source/expired/revoked identity, cursor scope/tampering/future head, backfill
handover, concurrent commit ordering, rollback, empty/paginated feeds, source
removal/date movement, public/helper/table denials and outbox publish replay.
Source stages and unresolved hosted qualification remain in analytics-transfer
runbook. Synthetic evidence alone never approves a live migration or transfer.

## Sources reviewed

- PostgreSQL17 manual §§13.2,13.3 (MVCC/row-lock lifetime): https://www.postgresql.org/docs/17/transaction-iso.html and https://www.postgresql.org/docs/17/explicit-locking.html
- CloudEvents1.0.2 spec, required context and source/id uniqueness: https://github.com/cloudevents/spec/blob/v1.0.2/cloudevents/spec.md
- Google Cloud Run service-to-service, per-service identity and signed audience token: https://docs.cloud.google.com/run/docs/authenticating/service-to-service
- Singer0.3 SCHEMA/RECORD/STATE: https://hub.meltano.com/singer/spec/
- Existing source-activity-api.md, identity-setup.md and standards.md; full local
  contract sections reviewed, no claim of normative ISO field-level conformance.
