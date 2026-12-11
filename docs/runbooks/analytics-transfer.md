<!-- stage-runbook: true -->
# API analytics transfer — 534

## Status and boundary

Branch starts at main3705384; sole forward54 claim TRANSFER534-20261210 in65.
Owner authorizes API transfer/events and daily external reconciliation. No15min
polling, database dump, source reset or accounting mutation. Source534 and
personal-infra36 track delivery; observation532 remains independent.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Claim | Fresh main3705384 and released53 reservation; dedicated branch/worktree |
| Contract | analytics-transfer.md defines scoped OIDC, committed cursors, mappings and notification boundary |
| Implementation | SQL54, API, normal owner grant/revoke CLI, gateway and publisher relay present; optional production flags default off |
| Source proof | Isolated PG17: lifecycle/pinned pagination, rollback, actual restricted roles, revocation, publisher retry/concurrent-head and commit ordering passed |
| Migration proof | Fresh1–54 install and isolated54 down/up passed; old1–53 unchanged |
| External proof | Twelve fake-boundary tap/target/recovery tests; two mocked Terraform plans passed; no live BigQuery acceptance |

## Current evidence

Full Go unit suite and full race suite passed in network-isolated Linux Go1.26.11
(CGO disabled unit run; CGO enabled Debian race run). Native socket restrictions
were avoided by running tests inside an isolated container. An earlier Alpine
builder hit TLS trust failure; verification was not disabled.
Generated OpenAPI check, web typecheck/build and791 tests passed.104 browser tests
could not start because host port3100 bind returned EPERM; no browser pass claim.
Source/publisher allowlist regression suites use the same isolated synthetic DB.
Both source-registry and observer suites passed. make check and make build passed.
Production runtime/acquisition Terraform mocks:12+12 passed; external mocks:2.

The full migration-test entrypoint stopped before SQL because Docker's credential
helper returned OSStatus-50 during its public-image pull. Targeted native Docker
commands did install1–54 and reverse/reapply54; this does not replace the full
migration/ledger/app integration gates. Real data and owner credentials were not
used in any test. The external worker receives only its own workload identity.

## Remaining work

Finish required full migration, ledger, composed API/browser and race gates in a
qualified runner; review exact source and deployable artifacts. Deploy54/API/web/
publisher via managed release, authorize the exact source through normal CLI,
then deploy the private target with schedules off. Qualify60day API→BigQuery
counts/hashes and replay before activating events/daily. Assistant inbox delivery
remains personal-infra33. Nothing here extends bank consent or declares bank
history complete. No new runtime, grant, migration or financial transfer deployed.

## PR handoff

Refs534,517 and personal-infra36. Source implementation and external PR38 remain
separate from live acceptance. Safe receipts contain only counts/cursors/status.
Release the source writer claim at handoff; never edit released migration SQL.

## Verification continuation — 2026-12-11

Hosted Seed48673260531 at595122e independently passes frontend104 browser tests,
all application-integration journeys, full migration/ledger/provider/observer/
registry gates and formatting. Local runner limitations no longer block those
checks. Validate failed only reachable dependency vulnerabilities (7052,7051,7049,
7039,7037). Apply minimum Go1.26.12 and x/net0.64.0 security refresh with its
declared x-module requirements; IS04 in image-security-sources.md records
primary evidence and digest provenance. Add analytics-transfer-test to normal
CI so the new restricted-source proof is continuously checked. Full exact-head
CI/scan/release verification is pending; no live changes or grants yet.

Hosted baa40e3 passed frontend/application and all validation steps through the
existing observer suite. The newly added transfer runner hit the official PG
entrypoint's temporary Unix-socket server before it restarted. Match established
runners by waiting on127.0.0.1 TCP and explicitly failing readiness timeout; no
product SQL/auth assertion changed. Give the bounded transfer proof its own job
so this regression is reported independently of the full validation chain.
Local shell syntax check and exact-head hosted rerun required.
