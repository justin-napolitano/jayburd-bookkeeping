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

## Run from the owner CLI

After production migration 57 and its matching API revision are active, build
the CLI from the merged release with `make cli` and use `bin/jayburd`.

```sh
bin/jayburd --profile production --ipv4 auth login --email YOUR_EMAIL
bin/jayburd --profile production --ipv4 use --entity ENTITY_ID --book BOOK_ID --stream STREAM_ID
bin/jayburd --profile production --ipv4 sync category-backfill --days 60 --through YYYY-MM-DD
```

Choose the existing source once with `use`, or supply all three scope flags
directly. Omit `--through` to end the window yesterday in UTC. Save the end date
if you want to repeat the same window.

A completed response reports how many transactions Plaid returned, how many
matched a current revision, how many matches had a category, and how many new
category records were inserted. An insertion count of zero can be a successful
repeat. Compare the other counts to see whether Plaid supplied evidence. When
the command exits nonzero, inspect the response. For an unsettled source use
`sync status` and retry after the pending sync completes. If a response was
lost, repeat the same window. Publication skips previously retained categories.

After the analytics transfer reconciles, verify the result in the private
BigQuery dataset. Filter the aggregate to the intended source.

```sql
SELECT
  COUNT(*) AS transactions,
  COUNTIF(personal_finance_category.primary IS NOT NULL) AS with_plaid_category
FROM `jnap-portfolio-tasks.jayburd_raw.transactions_enriched_v1`
WHERE source_account_id = @source_account_id
  AND booked_date BETWEEN @starts_on AND @through_date
```

Bind the source ID and dates as strings. The date window is inclusive.

## CLI release boundary

Issue 544 follow-up. The owner CLI sends authenticated POSTs through the
existing HTTPS gateway. The first category backfill release needs a full
build including the gateway route, matching API and migration 57. The route
accepts a bounded 512-byte JSON body under the selected stream. Query
parameters, extra suffixes, content encoding and caller idempotency keys
are rejected. No dashboard action is required.

The manual Production workflow defaults to the full image set. Leave
`backend_only` false until the gateway supports this route. For subsequent
releases with an unchanged, compatible gateway, the explicit backend option
builds API, migrator and worker only. It retains the database and CLI
checks, runtime tests and image scans. Pull requests and full builds retain
browser checks. The hosted runner must provide the Chromium system libraries.
The pinned Playwright installer downloads the browser without refreshing
all third-party APT sources.

Offline schema 2 manifests for migration 57 use `prepare-full` (four images)
or `prepare-backend` (three images). Use schema 2 for the proof bundle and
keep the existing per-image receipt format. Legacy schema 1 remains bound
to migration 35. No proof authorizes deployment or owner sign-in.

Local evidence includes TestCategoryBackfillCLI, TestCategoryHistoryPublication,
the gateway regression suite and offline build-proof tests. No live access.
