<!-- stage-runbook: true -->
# CLI coverage evidence — 528

## Status and boundary

Implemented in PR529 and merged b5cd963; managed52/API/gateway deployed
December10. Release receipts below distinguish deployment from actual owner data
acceptance. Original SQL52 claim COVERAGE528-20261210; source52 is now immutable.
Portfolio Tasks personal-infra22;516 owns actual60-day evidence. No frontend polish.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Resume | Existing source51/CLI delivered; owner generation4 complete04:48:07Z; no duplicate implementation |
| Decision | Reviewed provider GET filters/date/pagination and snapshot limitations; sync-coverage contract before implementation |
| Implementation | Implemented scoped read aggregates, explicit bounded provider comparison, diagnostic metadata and CLI controls |
| Local proof | Managed migration format/seals and synthetic52 up/down/up pass; full restricted connection-state suite passes; current-generation Production credential reader proof passes after generation advance |
| Transport | New coverage service/pagination/HTTP/API/CLI/profile tests pass; web check,784 unit tests and production build pass |
| Hosted | PR529 all5 checks pass; Production48478443575 attempt1 all7 jobs pass05:36:19Z on b5cd963 |
| Managed52 | Fresh backup1796913471919 successful14:39:23Z; up hvwmk14:41:03Z, independent status rktl6 clean52/all checksums14:42:23Z |
| Rollout | API/web coverage528-1210 independently healthy at sole100% traffic; selected nonimage settings unchanged |
| Owner CLI | Installed clean b5cd963 native CLI at the existing jayburd-cli-deploy/bin/jayburd path; owner Terminal verification remains |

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
network. Those same full suites subsequently passed in the canonical hosted workflow;
no gate is skipped or weakened. Existing migrations1–51 hashes are unchanged.

## Remaining work

Normal owner coverage/provider comparison and a subsequent incremental/replay
receipt remain required for actual516 acceptance. The agent's normal scoped
CLI read returned only session unavailable; no owner data or provider comparison
was read and no alternate identity/token/session-file path was used. Owner runs
`jayburd --ipv4 sync coverage --days 60 --verify-provider` in their Terminal.
Matched means available-provider core facts agree, never institutional history.
Broader528 diagnostic reason/next-action work remains separately reviewable.

## PR handoff

Refs528/516; personal-infra22. Existing1–51 SQL immutable. No categorization,
journal, warehouse, new provider product, source reset or indefinite authority.

## Deployed release receipt

Production workflow [48478443575](https://github.com/justin-napolitano/jayburd-bookkeeping/actions/runs/48478443575)
binds b5cd963, target hash cd7992f5c2c8be9c04220c732195533894d6db36f90628350232c83a1ad085c2.
All candidate/binding receipts were independently regenerated and matched; exact
registry digests were read back. Candidate-only receipts were not treated as
rollout authorization. Deployed immutable digests:

- API: `sha256:964776b58882c4f20902bd1e791163f67808b3e27d5529cdd4862f4fa7da75ab`.
- Gateway: `sha256:ebb046e99aa05468d1afedf4fbf19ab5c6d3a75548e377f4ebc53d3c35785783`.
- Migrator: `sha256:c49c1eeaaf6348ab873cee41c35e968e9f1cff7346676bc80fd1a9948f5a81d5`.

Worker candidate8810410 qualified but was not deployed; existing acquisition and
signed-receiver images stay compatible. Up execution `jayburd-prod-migrate-hvwmk`
and independent status `jayburd-prod-migrate-rktl6` used the exact image, production
bookkeeping_prod database, dedicated migrator identity, one task/zero retries and
660s timeout. Default job is status; finite operator expiry16:00Z. Existing
source/API/worker bank approval remains2026-12-11T03:48:22Z. No source/cursor reset,
relink, source-approval extension, financial-row inspection or ad hoc SQL.

API `jayburd-prod-api-coverage528-1210` and gateway
`jayburd-prod-web-coverage528-1210` have exact desired/resolved digests, unique sole
100% desired/observed traffic and all required service/revision health conditions.
Identity/arguments/probes/resources/ports/concurrency/timeouts match baseline;
min0/max1, throttling and session settings are preserved. Anonymous root/config
200, workspace/new coverage401, direct private API403. These are boundary smokes,
not authenticated data acceptance. Native CLI built with official Go1.27.4 on
clean b5cd963, VCS modified=false; hosted backend qualification used Go1.26.11.

The build finished05:36Z; immediate rollout was missed when the watcher later
recorded GitHub timeouts and GCP token-refresh network failures, including cleanup.
On checking again14:36Z, root independently disabled builder pool/provider and
verified both disabled=true14:37Z, then resumed the managed rollout after a fresh
backup. All Actions are terminal and the repository is private again; final
readbacks verified both builder controls still disabled. The old05:23 backup
was not reused as the fresh14:39 release backup. Portfolio task evidence remains
[personal-infra22](https://github.com/justin-napolitano/personal-infra/issues/22);
actual owner collection evidence remains516.
