<!-- stage-runbook: true -->
# Production CLI sync activation — 516

## Status and boundary

Owner completed verified CLI password/TOTP login and24h renewal/resume of the
existing single Personal checking stream. Requested3/completed2, prior completion
November3. This branch records actual operator activation, not new source work.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Owner | Current approval through2026-12-11T03:48:22Z, current item generation3, queued demand; no relink/reset |
| Qualification | f240425 Production build48458634564 seven jobs PASS; four receipts regenerated again before activation |
| Preflight | Existing per-minute Scheduler ENABLED/status14, queue RUNNING/concurrency1/dispatch1/second/retries5. API/publisher/consumer/receiver runtime deadline expired November3 |
| Quiescence | Existing Scheduler and queue explicitly paused during service rollout |
| Staging | Four imported zero-traffic revisions independently match exact image/resolved digest, arguments, command and identity |
| Promotion | API/publisher/consumer/receiver sync516-1210 revisions latest-created/latest-ready, each sole desired/observed100% traffic and healthy service/revision conditions |
| Dispatch | Queue RUNNING, Scheduler ENABLED, explicit normal dispatch requested; request metadata shows publisher200 at03:52:57Z then consumer204 at03:52:57Z/2.55s on exact new revisions |

## Current evidence

Metadata-only operation manifest SHA256
`10501e7abc493614d41c72197732fc81148c06dd27244f06459404a99a4f1752`.
Owner/operator scope is [516 activation](https://github.com/justin-napolitano/jayburd-bookkeeping/issues/516#issuecomment-7574350302).
API keeps qualified image0a4ba843; existing publisher/consumer/signed receiver use
qualified worker0c5b308f. Only runtime deadlines and those worker image references
change; original identities, args, binding, static versions, keys and cursor remain.
Finite operator expiry equals source approval2026-12-11T03:48:22Z.

Acceptance interval:60 elapsed UTC days
`[2026-10-11T03:48:22Z,2026-12-10T03:48:22Z)`.
This is a coverage target, not retention or permission to discard older pages.
No SQL/IAM/new resources, direct provider requests, credential inspection,
raw transaction records, categorization or journals are part of this operation.
The first flags-file invocation omitted flag-name prefixes and failed parsing
without service mutation; corrected files retain the same operation manifest.

## Remaining work

Owner CLI status must show completed generation3 or later with a new
successful completion. Dated coverage/count/gap and subsequent update evidence
remain separate acceptance; runtime readiness does not prove data ingestion.

## PR handoff

Refs516/519 and Portfolio Tasks personal-infra22. No SQL migration or financial
semantics change. Source CLI fix524 remains a separate review; source deployment
used the already qualified f240425 images. Do not extend the finite expiry silently.
