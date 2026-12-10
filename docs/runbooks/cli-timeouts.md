<!-- stage-runbook: true -->
# CLI cold-start correction — 530

## Status and boundary

Owner verification exposed a gateway504 while API coverage returned200. Dedicated
fix/530-cold-start-timeout from b5cd963; no SQL writer/migration. Portfolio Tasks
personal-infra22, parent516/528. Only transport budgets and CLI read diagnostics.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Diagnosis | Gateway request15:27:48.969 ended504 at19.998662783s; API request15:28:03.522 returned200 at7.093463015s |
| Cold startup | Gateway started15:27:49.006, ready15:28:03.391; API started15:28:03.569, ready15:28:08.866 |
| Runtime correction | Same qualified ebb046e gateway image; new gateway530-1210 healthy sole100% traffic with45s outer timeout |
| Source | Production Terraform45s, native CLI60s, sanitized status-bearing read errors; mutation recovery identity unchanged |

## Current evidence

[Cloud Run request timeout](https://docs.cloud.google.com/run/docs/configuring/request-timeout),
Timeout period / Set and update request timeout, reviewed2026-12-10: platform
returns504 at its request deadline; configuration changes create a new revision.
Gateway20s was less than this measured combined cold path. Source-first chosen
correction is gateway45s and CLI60s, preserving min0/max1 (no warm-instance spend).
Bridge12s, API15s and comparison12s remain bounded; this actual API request
completed successfully in7.09s. API200 is not proof of provider match or coverage.
No response bodies, bank values, raw SQL errors, provider payloads or credential
files were read. Only closed request/platform metadata and startup system logs.
ISO/financial mappings and provider permissions unchanged; applicability remains
[coverage contract](../contracts/sync-coverage.md), not a new financial message.

Live revision jayburd-prod-web-gateway530-1210 uses exact existing qualified image
sha256:ebb046e99aa05468d1afedf4fbf19ab5c6d3a75548e377f4ebc53d3c35785783.
Staged with no traffic, compared to528 baseline allowing only timeout20→45,
then promoted exactly. Identity/arguments/probes/resources/concurrency match.
API, worker, source/cursor and original finite bank deadline2026-12-11T03:48:22Z
unchanged. No source reset/relink, ad hoc SQL, journal or categorization.

## Remaining work

Local `make check build` passed; all11 mocked Production runtime Terraform tests
passed. The complete native CLI suite passed in a task-owned no-network Linux
container, including real IPv4/TLS/redirect, password/TOTP/session, saved-request
replay, cross-owner denial, coverage and new timeout/read-error cases. Focused
host tests also pass. Full local `make test` was attempted; existing localhost
listener tests remain blocked by this session, without suppressing any gate.
Personally commit/review source, install CLI and record hosted checks. Owner repeats normal
coverage command; actual available-provider match and incremental/replay remain516.

## PR handoff

Refs530/528/516. Configuration correction reuses the already qualified image;
no new application image or SQL release is needed. Live outcome remains owner-only
until normal CLI evidence is available. Unknown outcomes never auto-retry mutations.
