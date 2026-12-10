<!-- stage-runbook: true -->
# CLI Production deployment — 516 / 519

## Status and boundary

Owner requested deployment December 9 and confirmed December 10, 2026.
PR520 and521 merged after all five checks; PR522 supplies the qualified runtime
repair. Deployed source main is `f24042566b1e0f87cb81eabfd1518ab0c9eb5e9e`. Operations branch
`ops/516-cli-rollout` records the actual release. Portfolio Tasks coordination
remains personal-infra22. No live source approval, bank credential, cursor, financial record, worker or
scheduler change was made. Managed migration50 and independent clean-schema/checksum
verification succeeded; qualified API and gateway revisions each serve100% traffic.
Both publication windows are closed. The corrected-run watcher initially could
not verify its immediate cleanup readback; separate subsequent metadata reads
confirmed both existing builder pool/provider disabled=true.

## Stage ledger

| Stage | Outcome |
| --- | --- |
| Readback | Production builder pool/provider disabled; provider condition still pins owner/repository/main/manual Production workflow |
| Source | PR520 and521 merged after all five exact-head checks; minimal dependency/formatting/rollback-test repairs qualified |
| Candidate | Existing project/number/registry; finite build-only deadline December12 at23:00UTC; current request recorded on337 |
| First publication | Production48453649251/attempt1: all validation and API/worker/migrator passed; web rejected inherited BusyBox CVE-2026-140044. No application rollout; temporary builder pool/provider verified disabled |
| Runtime repair | PR522 mergedf240425; all five PR checks subsequently passed. Hosted image proof installs all three BusyBox aliases1.37.0-r32; local proof blocked by Docker TLS trust, no bypass |
| Qualified publication | Corrected Production48458634564/attempt1 passed all seven jobs; four receipts independently regenerated, trusted run/source/actor/job steps checked and registry digests independently matched |
| Migration | Restricted up execution jayburd-prod-migrate-64lzj succeeded03:17:40Z; default restored to read-only status with finite06:00Z deadline. Independent status execution jayburd-prod-migrate-zj9zt succeeded03:20:43Z, validating clean50 and all embedded up/down checksums |
| Rollout | API and web cli516-48458634564 revisions independently verified latest-created/latest-ready, exact immutable/resolved images, sole desired/observed100% traffic and healthy service/revision conditions |
| Transport | Numeric public host root/auth-config200; anonymous workspace/collection/renewal401; direct private API readiness403. Synthetic renewal IDs, no credentials or financial rows |
| Local qualification | Exact target/hash validation and `make check test build` passed on source including PR520 repairs; staged runbook guard required |

## Current evidence

Qualified Production build: https://github.com/justin-napolitano/jayburd-bookkeeping/actions/runs/48458634564 .
All seven jobs succeeded. The first build48453649251 web rejection and selected vendor fix are recorded in
[IS04](../research/image-security-sources.md#is04--production-busybox-runtime-gate-2026-12-10).
Actor/triggering owner, manual/main source and exact target were checked separately.
The CLI binary was rebuilt locally from this clean source; Go build metadata
reports revision f24042566b1e0f87cb81eabfd1518ab0c9eb5e9e, modified=false.

Live API revision: `jayburd-prod-api-cli516-48458634564`.
Live gateway revision: `jayburd-prod-web-cli516-48458634564`.
Public origin: https://jayburd-prod-web-9088794002.us-central1.run.app .
Registry prefix: `us-central1-docker.pkg.dev/jayburd-bookkeeping-dev/jayburd-prod/`.

| Image | Qualified immutable digest | Deployment |
| --- | --- | --- |
| api | sha256:0a4ba8430bf334452a1f99f43b101b86627a4a67970a00876ed743d881f90195 | Live100% |
| web | sha256:82e1e667bc0ba99a20192986c87c07ab785c6dc8a90714932af8ac70ce5e57bc | Live100% |
| migrate | sha256:bb8f2dc5ce6d81e119bb2f33033c888785fe4efbc56240b0a46f474e4e1755fc | Managed up, then independent status |
| worker | sha256:0c5b308ff77f9bddb8fa2349e3a7c11e17c7980f5532128f2cc2fb2aeea6a465 | Candidate only; existing workers unchanged |

Preflight: SQL instance RUNNABLE, automated backup1796796000000 successful,
PITR enabled with seven-day logs. Fresh managed pre-release backup1796869425971
completed at02:25:17Z; no dump/export or financial row was read. Selected service
identity, arguments, probes/resources/concurrency/timeouts matched saved baselines
before promotion. This comparison does not assert equality of all environment
values. Source approval and operator runtime deadlines stay expired.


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

Deployment is complete. Normal owner CLI login/source selection and explicit
finite source approval, plus separately scoped operator runtime activation, remain
before collection. Do not request passwords/TOTP in chat or substitute browser
cookies/admin SQL. Existing Item/credentials/cursor/history are preserved.
Actual transaction collection, dated60-day coverage and subsequent incremental
update acceptance remain516 work; deployment does not prove any of them.

## PR handoff

Refs516/519/520 and Portfolio Tasks personal-infra22. Target validation is not
publication or deployment. Application migration50 preserves audit rows and its
down migration refuses recorded approvals. No down migration is a rollback step.
