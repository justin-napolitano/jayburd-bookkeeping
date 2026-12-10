# Source coverage and provider comparison — 528

Decision528,2026-12-10: implement owner-requested CLI/API collection evidence under
516. PostgreSQL and the original cursor remain authoritative. No manual SQL,
new Item, refresh/relink, financial posting, categorization or warehouse work.

## Evidence and applicability

Selected first-party [Plaid Transactions API](https://plaid.com/docs/api/products/transactions/)
transactions/get request/response/pagination sections reviewed2026-12-10:
account_ids filters, inclusive date bounds, count<=500/offset/total_transactions,
and data as of the provider's last successful update. This is available Item
history, not an institution completeness warranty. GET does not return removed
transactions; compare current nonremoved source observations. Never set
days_requested, initialize a product or call refresh. Only an already initialized
stream with a completed sync, active original-owner consent/current permissions
and finite operator approval may compare. Two equal complete scans detect
observed changes but cannot prove an atomic provider snapshot or detect all ABA
changes; bank_history_guaranteed stays false, including an empty result.

Reuse the existing Plaid2020-09-14 decoder/ISO4217 installed currency history and
exact decimal mapping. This is not a registered ISO20022 exchange; no conformance
claim or new financial-value normalization. SQL compares explicit
id/state/date/currency/amount/direction/pending-lineage fields, not lexical decimal
format, enrichment/category/name equality or institution-independent completeness.
ISO21378 exports are unchanged. Relevant public sources only, no new normative
ISO text reviewed. Bibliography points here; existing standards/ingestion contracts
retain their applicability and limits.

## Boundary and protocol

POST /v1/entities/{entity}/books/{book}/connections/streams/{stream}/coverage
is a no-store read with exact JSON {start_date,end_date,verify_provider}. No
Idempotency-Key, caller actor, revision, credential or provider rows accepted.
Dates are inclusive,1–90 UTC calendar days, at most730 days old, not future.
CLI sync coverage --days60 defaults to the60 complete UTC dates ending yesterday;
--through YYYY-MM-DD overrides the last date. --verify-provider explicitly enables
bounded read-only provider comparison. Default coverage reads aggregates only.

Forward52 adds restricted owner/source-authorized functions, no stored financial
snapshot/table. Context returns internal routing/credential/reference pins only
to the service; only its public object reaches the client. Short serializable
transactions release locks before provider/KMS I/O. Active current original-owner
scope, environment, namespace, worker and expiry are rechecked before every
provider page and at comparison. Pins include Item/stream/binding/source revisions,
requested/completed generations and currency catalog hash. Changes discard results.
Coverage credential access uses current stream authority; it never reuses an old
enrollment attempt's stale generation or a worker acquisition lease.

Each provider scan is <=1000 unique transactions/2MiB and uses <=2 pages of500;
an advertised larger result returns limit_exceeded without truncation or match.
Foreign account/Item, dates outside the window, duplicate identities, inconsistent
totals, empty intermediate pages, malformed/oversized/unsupported data reject.
Two scans must have identical core projections, independent of order/amount lexeme.
No authenticated writes or provider calls are automatically retried. Whole request
deadline is12s within the existing15s API/gateway budgets; unavailable comparison
returns truthful aggregates after current authorization is checked again.

SQL validates the normalized provider rows with the existing ingestion validator,
then compares them to only this stream's current nonremoved namespace revisions.
Missing/extra/core-field mismatch counts are separate; output contains no IDs,
amounts, descriptions, raw payloads, credentials, cursor or hashes of rows.
Stored counts/date bounds/duplicate identity count and the latest two completed
batch metadata are aggregate evidence, never proof that no bank activity was lost.
Delivery terminal codes/decoder codes are closed sanitized metadata, not SQL text.

## Acceptance

Synthetic tests: real restricted PostgreSQL current-source/cross-owner/disabled/
expired/revoked/stale pins, exact huge/decimal/currency/date/current-state comparisons,
missing/extra/mismatch/empty windows, same namespace and no raw result leakage;
injected transport verifies bounded complete pagination/repeated snapshot change,
foreign identity, no redirects/refresh/new products and no secret diagnostics.
CLI parser and saved-mutation recovery remain covered. Existing sync request/status
commands provide the subsequent accepted/completed generation receipt; coverage
does not request a sync or extend approval.
Gateway/OpenAPI/types and existing browser/API/SQL suites qualify transport changes.
Then managed52 up/status and compatible API/gateway release, normal owner CLI
coverage verification plus a subsequent incremental request/status receipt.

Use matched_available_provider data as the evidence scope; never turn counts,
earliest/latest dates, HISTORICAL_UPDATE_COMPLETE or HTTP204 into guaranteed
institutional history. Report absent/unstable/unavailable/limited evidence plainly.

## Cold-start outer budget correction — 530

Owner verification2026-12-10 showed gateway504 at20s while API returned200 in7.09s;
platform startup records show gateway14.4s and API5.3s cold starts. The reviewed
[Cloud Run request-timeout reference](https://docs.cloud.google.com/run/docs/configuring/request-timeout)
(Timeout period / Set and update request timeout, Dec10) documents platform504
and new revisions for config changes. Keep existing comparison12s, bridge12s and
API15s execution budgets; allow45s at the outer Production gateway and60s in the
native client for cold startup plus response delivery. This is transport/error
recovery only, no financial mapping or ISO applicability change. See
[530 measured evidence and proof](../runbooks/cli-timeouts.md). Successful API200
alone is not acceptance of a provider match or institutional completeness.
