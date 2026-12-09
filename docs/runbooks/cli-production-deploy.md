<!-- stage-runbook: true -->
# CLI Production deployment — 516 / 519

## Status and boundary

Owner requested deployment December 9, 2026. Release branch
`release/516-cli-deploy` prepares the existing Production image build target.
Application work is PR520; dependency audit repair remains part of that review.
Portfolio Tasks coordination remains personal-infra22. No live source approval,
bank credential, cursor, data, schema, runtime, worker or scheduler has changed.

## Stage ledger

| Stage | Outcome |
| --- | --- |
| Readback | Production builder pool/provider disabled; provider condition still pins owner/repository/main/manual Production workflow |
| Source | PR520 still under hosted checks; frontend failed old dependency audit despite passing build/browser stages |
| Candidate | Existing project/number/registry; finite build-only deadline December12 at23:00UTC; current request recorded on337 |
| Publication | Pending reviewed source/metadata and hosted validation; no published images claimed |
| Local qualification | Exact target/hash validation and `make check test build` passed on source including PR520 repairs; staged runbook guard required |

## Current evidence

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
canonical Go1.26.11 hosted qualification remains pending.

Use the existing Production-only build workflow. Independently verify exact
source, run/attempt, scans, runtime tests and digests before rollout. The existing
builder opt-in must be limited to publication and restored disabled afterward.
No new IAM roles, projects, databases or instance resizing are included.

## Remaining work

Finish PR520 dependency repair/hosted checks, merge qualified source/target, then
publish exact Production candidates. Deploy managed migration50 before compatible
API/gateway; verify schema and readiness using redacted supported tooling. Keep
operator runtime renewal and normal owner CLI login/source approval separate from
deployment. Actual transaction collection and 60-day coverage remain516 work.

## PR handoff

Refs516/519/520 and Portfolio Tasks personal-infra22. Target validation is not
publication or deployment. Application migration50 preserves audit rows and its
down migration refuses recorded approvals. No down migration is a rollback step.
