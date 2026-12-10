<!-- stage-runbook: true -->
# CLI coverage evidence — 528

## Status and boundary

Owner requested implementation/deployment after actual generation4 completed.
Branch feat/528-sync-coverage from a59f2dc; sole SQL52 claim COVERAGE528-20261210.
Portfolio Tasks personal-infra22;516 owns actual60-day evidence. No frontend polish.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Resume | Existing source51/CLI delivered; owner generation4 complete04:48:07Z; no duplicate implementation |
| Decision | Reviewed provider GET filters/date/pagination and snapshot limitations; sync-coverage contract before implementation |
| Implementation | Implemented scoped read aggregates, explicit bounded provider comparison, diagnostic metadata and CLI controls |
| Local proof | Managed migration format/seals and synthetic52 up/down/up pass; full restricted connection-state suite passes; current-generation Production credential reader proof passes after generation advance |
| Transport | New coverage service/pagination/HTTP/API/CLI/profile tests pass; web check,784 unit tests and production build pass |

## Current evidence

See [contract/source/applicability](../contracts/sync-coverage.md). Original
connection/Item/credential/cursor/history and finite source/runtime expiry
2026-12-11T03:48:22Z are preserved. Provider calls occur only in the deployed
application under explicit current owner command; agent/test artifacts contain
synthetic data or sanitized aggregate outcomes. No ad hoc production SQL.

`make check build` passed. New service tests prove offline defaults, exact huge
amounts/lexeme equivalence, pagination, changed snapshots, stale pins, expired
runtime and no unverified comparison. Real restricted PostgreSQL tests prove
counts, missing/extra/mismatch results, unchanged cursor/generations/source count,
zero journals, direct table denial and revoked source denial. Real SQL/envelope
test proves current-stream credential read after Item generation advances and
denies stale pins/wrong configured key before unwrap. Disposable proofs reused
already cached exact pinned public image digests; no claim of a fresh pull.

Local `make test` and browser gates cannot complete because localhost listeners
are denied in this session; existing tests fail at socket bind rather than
application assertions. The composed runner also hit an IPv6 dependency-download
socket failure before application tests. Scripted migration/ledger runners also encounter
Docker Hub EOF/credential-helper restrictions. Equivalent52 up/down/up and the
complete connection-state suite ran explicitly in a task-owned internal Docker
network. Canonical hosted full suites remain mandatory before production release;
no gate is skipped or weakened. Existing migrations1–51 hashes are unchanged.

## Remaining work

Implement/prove synthetic SQL/transport/CLI/gateway/API contracts; qualify source
and managed52/API/gateway release. Normal owner coverage/provider comparison and
subsequent incremental receipt are required before actual516 coverage acceptance.

## PR handoff

Refs528/516; personal-infra22. Existing1–51 SQL immutable. No categorization,
journal, warehouse, new provider product, source reset or indefinite authority.
