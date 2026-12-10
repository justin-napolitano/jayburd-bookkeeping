<!-- stage-runbook: true -->
# CLI Production deployment — 516 / 519

## Status and boundary

Owner requested deployment December 9 and confirmed December 10, 2026.
PR520 and521 merged after all five checks; exact source main is
`dc20aeba98f6097983d77e15e8cf3cc78a614b64`. Operations branch
`ops/516-cli-rollout` records the actual release. Portfolio Tasks coordination
remains personal-infra22. No live source approval, bank credential, cursor,
financial data, schema, runtime, worker or scheduler has changed during preflight.
The first build watcher restored and independently verified the existing
Production builder pool/provider disabled after the rejected web image.

## Stage ledger

| Stage | Outcome |
| --- | --- |
| Readback | Production builder pool/provider disabled; provider condition still pins owner/repository/main/manual Production workflow |
| Source | PR520 and521 merged after all five exact-head checks; minimal dependency/formatting/rollback-test repairs qualified |
| Candidate | Existing project/number/registry; finite build-only deadline December12 at23:00UTC; current request recorded on337 |
| First publication | Production48453649251/attempt1: all validation and API/worker/migrator passed; web rejected inherited BusyBox CVE-2026-140044. No application rollout; temporary builder pool/provider verified disabled |
| Runtime repair | Require BusyBox/aliases1.37.0-r32 using existing APK patch mechanism; core check/test/build passed, exact web-container proof running; base/app code and severity gate unchanged |
| Local qualification | Exact target/hash validation and `make check test build` passed on source including PR520 repairs; staged runbook guard required |

## Current evidence

Production build: https://github.com/justin-napolitano/jayburd-bookkeeping/actions/runs/48453649251 .
Its web rejection and selected vendor fix are recorded in
[IS04](../research/image-security-sources.md#is04--production-busybox-runtime-gate-2026-12-10).
Actor/triggering owner, manual/main source and exact target were checked separately.
The CLI binary was rebuilt locally from this clean source; Go build metadata
reports revision dc20aeba98f6097983d77e15e8cf3cc78a614b64, modified=false.

Preflight: SQL instance RUNNABLE, automated backup1796796000000 successful,
PITR enabled with seven-day logs. Fresh managed pre-release backup1796869425971
completed at02:25:17Z; no dump/export or financial row was read. Existing API
00006-882 and web00005-pt6 remain sole100% revisions. Selected service identity,
arguments, probes/resources/concurrency/timeouts were saved privately for
image-only comparison; source approval and operator runtime deadlines stay expired.


Exact `deploy/production-build-target.json` SHA256:
`cd7992f5c2c8be9c04220c732195533894d6db36f90628350232c83a1ad085c2`.
The owner request is recorded at
[337 deployment follow-up](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/337#issuecomment-7568417121).
This expires the build target on December12; it is not consent to bank data access
or a source/runtime approval extension. No existing check is suppressed.
Source repair commits select patched dependencies, correct gofmt and retain the
historical accounting migration49 rollback proof before current-schema tests.
The first isolated metadata-checkout test attempt could not bind loopback;
the subsequent complete run passed. Go1.27.4 was the local temporary toolchain;
canonical Go1.26.11 hosted qualification passed in the exact-source workflow.

Use the existing Production-only build workflow. Independently verify exact
source, run/attempt, scans, runtime tests and digests before rollout. The existing
builder opt-in must be limited to publication and restored disabled afterward.
No new IAM roles, projects, databases or instance resizing are included.

## Remaining work

Finish and independently qualify exact Production candidates. Deploy managed migration50 before compatible
API/gateway; verify schema and readiness using redacted supported tooling. Keep
operator runtime renewal and normal owner CLI login/source approval separate from
deployment. Actual transaction collection and 60-day coverage remain516 work.

## PR handoff

Refs516/519/520 and Portfolio Tasks personal-infra22. Target validation is not
publication or deployment. Application migration50 preserves audit rows and its
down migration refuses recorded approvals. No down migration is a rollback step.
