<!-- stage-runbook: true -->
# CLI source approval and synchronization — 519

## Status and boundary

Implemented for review on `feat/516-cli-renewal`, from main `0dab217`.
Owner requested CLI/API acquisition controls. No live approval, database,
provider, credential or deployment changes were made. Portfolio Tasks
coordination is [personal-infra22](https://github.com/justin-napolitano/personal-infra/issues/22);
actual Production collection remains [516](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/516).

## Stage ledger

| Stage | Outcome |
| --- | --- |
| Scope | Existing password/TOTP identity; one-stream Item approval renewal, source controls/status; no UI redesign |
| Evidence | Production API/workers still carry November 3 deadlines; existing reconnect cannot renew them |
| Contract | Finite current-owner renewal and persisted recovery; forward migration 50 reserved as sole SQL writer in 65 |
| Implementation | Go CLI, authenticated API, gateway allowlist, generated types and immutable SQL approval receipts |
| Verification | Core, SQL and application gates passed with synthetic data; hosted identity/provider/collection not exercised |
| Handoff | Source review and compatible release remain necessary; no claim of active ingestion |
| Deployment request | Owner requested deployment; initial hosted frontend failed dependency audit, while its build and browser stages passed |
| Dependency repair | Next16.4.5, websocket-driver0.8.3 and ws8.23.2; locked install/audit report zero vulnerabilities; core/web/composed regression passed; no gate suppression |
| Hosted gate repair | Format closed SQL map; pin accounting rollback to49→48→49 before migrating fully to50, preserving historical proof; automatic-accounting and migration suites passed |

## Current evidence

Local checks completed December 9, 2026:

- `make check test build`: passed, including Go vet/race tests, migration seals,
  script checks and the new `bin/jayburd` executable.
- `make migration-test ledger-test`: passed on disposable PostgreSQL; existing
  migration 1–49 hashes are unchanged. Down migration 50 refuses recorded approvals.
- `bash scripts/test-connection-state.sh`: passed with real restricted logins.
  Renewal/replay/concurrent replay preserve cursor, credential and imported
  observation identity; exactly one approval/receipt/demand commits. Stale,
  oversized-duration, past, revoked connect/source, disabled owner/worker,
  disconnected, bank-reauthorization, foreign-owner and multi-stream cases deny.
  Renewal without resume preserves paused state/revision/demand; revoked replay
  denies and evidence cannot be deleted.
- CLI synthetic HTTP tests verify password/TOTP request fields, refresh, local
  logout, owner-only session files, fixed destinations, bounded responses,
  sanitized errors, durable lost-response recovery, concurrent plan reservation,
  cross-owner recovery denial and refresh subject continuity. The API verifies
  actual identity; decoding JWT claims locally only binds saved work to a subject.
- `make web-check web-test`: passed; generated API types match, 44 files / 778 tests.
  The gateway allowlist explicitly tests renewal forwarding, required key and
  rejection of wrong methods/queries.
- `make web-build`: passed on retry. Initial build stopped with an existing
  Next.js security-upgrade recommendation; no dependency upgrade was included.
- `make web-browser`: 104 tests passed after installing the locked public Chromium
  executable in an isolated temporary cache (initial invocation lacked it).
- `make app-integration`: passed existing browser → production Next bridge → Go
  HTTP → real synthetic PostgreSQL composition. This regression gate does not
  exercise the new CLI against real Identity Platform or a live provider.
- Focused diff review covered original-owner scope, current revocation checks,
  replay equality, finite deadlines, fencing, identity binding and private state.
  Separate PR review remains pending.

Deployment follow-up: initial hosted Seed48422473025 passed frontend build,
browser and image checks but failed the final dependency audit. Minimal patch
selection and advisory limits are in
[IS03](../research/image-security-sources.md#is03--cli-deployment-dependency-gate-2026-12-09).
Fresh locked install and `npm audit --audit-level=high` report zero vulnerabilities.
After the patches, `make check test build`, `make web-check web-test web-build
web-browser` (778 unit /104 browser) and `make app-integration` passed again.
No audit ignore, threshold reduction, source reset or production mutation was used.
Exact new-head hosted checks remain required before merge/deployment.
The initial run also exposed SQL-map gofmt drift and a historical accounting
test assuming the latest migration was49. Formatting is corrected; the test now
explicitly exercises49 down/up before applying all current migrations. The real
restricted automatic-accounting and complete migration suites pass with this
repair. Migration SQL/checksums are unchanged by these CI fixes.

Go checks used official Go 1.27.4 with verified public dependency checksums; the
repository's Go minimum and CI toolchain remain unchanged. Docker proofs used
only task-owned disposable resources and a checked nonoverlapping internal subnet;
no shared networks or databases were pruned. Browser public binaries/dependencies
were temporary local test tools. No secret or personal financial input was used.

First-party MFA/refresh references and prior source/identity contracts are linked
from [the contract](../contracts/cli-source-approval.md). The old manifest stores
an effective consent deadline combining local and any earlier provider cutoff;
it does not retain a distinct historical bank-expiry field. This endpoint records
new **local owner processing permission**, never evidence that bank consent was
renewed. Known bank-reauthorization state is rejected; actual bank authorization
must still be valid for provider calls. Review this distinction before release.

## Remaining work

Review and merge the source change; apply forward migration 50 through managed
migration tooling and deploy compatible API/gateway artifacts. Separately renew
the reviewed runtime approval under 516. Then the owner runs normal CLI login,
selects the existing source and explicitly renews/resumes its finite permission.
Never substitute privileged SQL, another identity or a new Item for this flow.

Record actual dated coverage/count/gap and subsequent incremental-update evidence
before accepting the 60-day ingestion target. Production artifacts/runtime remain
untouched. Reporting and categorization stay outside this milestone under 517.

## PR handoff

[519](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/519) under 516;
Portfolio Tasks personal-infra22. See [CLI usage](../cli.md) and the approval
contract. Migration 50 becomes immutable after merge; rollback must preserve
recorded approvals. No new journal, category or BigQuery export effect is created.
SQL writer reservation `CLI519-20261209` remains held until reviewed handoff.
