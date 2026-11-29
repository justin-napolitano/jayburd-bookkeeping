<!-- stage-runbook: true -->
# Hosted synthetic automatic accounting rollout —514

## Status and boundary

Deployed2026-11-29; runtime, managed migration and anonymous transport accepted.
Repository privacy restored. The stage history below records preparation/recovery;
the final deployment section owns the observed runtime evidence and limitations.

Owner explicitly directed deploying the tested application, approved normal merge,
and authorized public repository visibility until release workflows finish. Restore
private afterward. GitHub514/65 own the single-operator release lane through
2026-11-29T23:00Z after renewal. This is the existing jayburd-bookkeeping-dev service, synthetic
acceptance only. No real-data/provider calls, consent/IAM/billing changes, worker
or scheduler rollout, ad hoc SQL, down/force/reset, or edits to merged migrations.

## Stage ledger

| Stage | Observed evidence |
| --- | --- |
| Source | Exact71ed59d has all five checks PASS, including restricted accounting SQL and full Next/Go/SQL synthetic posting/recovery/remount proof. Owner approved merge; PR510 normally merged as0dab2170a2e8c346111f4a0ca5176fc6d4d75765. |
| Privacy/workflow | Public/Pages-off readback verified after explicit owner authorization. Earlier private Actions preflight45653189072 failed before steps with the billing/spending annotation; no billing setting changed. |
| Build | Trusted main Build images45653953770 attempt1 at0dab217 passed all three reusable gates. API/web/migrate/worker jobs building in parallel. Require all four exact runtime/scan/inventory/publication jobs before any candidate rollout. |
| Existing runtime | APIas-43158591303-activate and webrules-43543189976: intended latestCreated/latestReady, sole100 traffic and all3service health conditions true. Selected configuration constraints API145/145, web78/78, migrator30/30PASS. |
| Backup | Fresh on-demand pre49 backup1795624391290 SUCCESSFUL, description binds514/build45653953770, ended2026-11-25T16:34:43.161Z. Earlier automated1795586400000 also successful. Metadata only; no restore rehearsal claim. Recheck before forward migration. |
| Schema preflight | Existing immutable migrator7a70083f default status executionjayburd-dev-migrate-rgdld succeeded. Exact image/action/role/task/retry/completion metadata verified through migrationReceipt. This proves clean48 and exact embedded96 artifact hashes in one read-only snapshot. |

## Current evidence

Retain selected public metadata only; no environment values, credentials, provider
payloads, private financial rows, state or plans. Independently bind candidate
images to source/run/attempt/architecture/runtime/scans/inventory before mutation.
Refresh baseline immediately before each operation; unknown outcomes are observed,
never blindly replayed.

Use the existing managed migrator: current image/status first proves clean48 and
its embedded hashes. Set the qualified candidate image with status default, execute
up once through an explicit per-execution argument override, then execute ordinary
status to prove clean49 and all embedded artifacts. The job default stays read-only
throughout. Candidate status cannot preflight48 because latest embedded49 is required.
Never reuse the expired automatic-category manifest/SQL47–48 operator profile.

Stage/promote API and web using immutable digests, explicit revision suffixes and
configuration-preserving updates. First retain a schema49-compatible runner-off
API anchor; then expose accounting settings and deliberately enable its runner.
All per-book policies start absent/off and require an owner-reviewed saved mapping.
Existing policy/source/current-authority fences still apply. Preserve all other
arguments, identity, origins, secret references, resources, probes, scaling and
network settings. Do not route a no-traffic worker-enabled stage under an assumption
that background processing is traffic-gated.

Require exact selected configuration comparisons, intended sole desired/observed
traffic, service and direct revision health. Anonymous transport checks are separate
from normal verified-owner synthetic policy/posting acceptance. Report the real
hosted outcome and limitations, not source tests as hosted acceptance.

## Resume history and release evidence

2026-11-29 resume: owner says try again. Main remains0dab217 and repository is
public under the existing release authorization. The interrupted Nov25 step had
updated the migrator job to candidate/up but had not executed it: latest execution
remained the earlier successful old-image status. Restored original7a70083f/status
default before resuming. Fresh selected API145/web78/migrator30 constraints PASS.
Old build scans exceed24h, so fresh trusted Build46265182470 attempt1 runs on the
same source; old build qualification is historical, not current release acceptance.
Fresh old-image status and new pre49 backup requested. New dated evidence/helpers
live under .codinglab_artifacts/jayburd-deployment-514-20261129; do not mix runs.
Renewed root514/65 operator lease through2026-11-29T23:00Z.

Operational refinement reviewed2026-11-29: the Nov25 interruption demonstrates
that changing the job default to up can leave it armed without an execution.
Prefer a candidate-image/status default and one explicit per-execution up args
override, followed by ordinary status. Current [gcloud execute reference](https://docs.cloud.google.com/sdk/gcloud/reference/run/jobs/execute#--args)
and installed help state that args select execution-specific input values. This
supports the mechanism; actual selected execution/default readback must prove it.
First exercise an old-image offline verify override (no instance, so no connector)
to verify existing permissions and resolved execution metadata. No new IAM grant,
environment override or SQL path is introduced. The generic migrationReceipt
still requires the actual immutable image/up-or-status args/identity/task/timeout/
retry/completion fields. Unknown outcomes are observed, never replayed blindly.

Nov29 actual override preflight PASS: old-image executionjayburd-dev-migrate-tdf8f
resolved args exactly[-action=verify], succeeded once with the same image/identity,
taskCount1, retries0 and660s timeout; full selected job configuration stayed equal
to the original status-only baseline. This is recorded as offline verification,
not schema proof. Separate fresh status882sx and backup1795957364845 passed.

Nov29 managed49 execution: fresh Build46265182470 passed all7jobs and independent
four-image/source/amd64/runtime/scan/inventory verification (all HIGH0/CRITICAL0).
Fresh API/web/migrator baseline and backup were rechecked. Candidate migrator
5e761586 retained status default; exactly one per-execution UP78z9k succeeded,
and full selected job configuration remained candidate/status afterward. Ordinary
status executionkqcxj succeeded with its exact image/action/identity receipt verified,
proving clean49 and all98 embedded artifacts. No down/force/reset, provider/IAM/
billing or per-book policy operation occurred. APIsettings-on/runner-off staging
is in progress before any runner activation or new web promotion.

## Final deployment —2026-11-29

Deployment and anonymous transport acceptance PASS. Source is merged0dab217;
[fresh Build46265182470](https://github.com/justin-napolitano/jayburd-bookkeeping/actions/runs/46265182470)
attempt1 passed all7jobs with independent four-image receipts/provenance/runtime/
scan/inventory verification. All four scans have HIGH0/CRITICAL0. Worker remains
an evidence image only; no worker or schedule was updated.

| Component | Exact deployed identity |
| --- | --- |
| API | jayburd-dev-api-aa-46265182470-on; sha256:ebec145f5800fad7ad56ba8d524f36bec03fb9295614c16d5af74f0a3c976ef2 |
| Pause anchor | jayburd-dev-api-aa-46265182470-off; same qualified API image; settings=true, runner=false; retained exact selected spec verified |
| Web | jayburd-dev-web-aa-46265182470-web; sha256:00b252c547e2078746ba7936bc226e7cc0c3c802feff2975a139568559a70cdd |
| Migrator | sha256:5e761586a6dddded6783bc9797b31ebbdf7c76c9bac4110d3a3e05d2c3c71bca; ordinary default status |
| Managed schema |49 clean/all98 artifacts; UP78z9k then STATUSkqcxj, exact execution receipts verified |
| Backup |1795957364845 SUCCESSFUL, pre49/on-demand; metadata only, not restore proof |

Both services have intended latestCreated/latestReady, sole desired/observed100
traffic, all3service and all4direct revision health conditions uniquely TRUE.
Accounting settings and posting runner flags are enabled on API; owner-reviewed
per-book configuration is still required. No policy was saved by this release.
All selected identities/origins/secret references/existing arguments/resources/
probes/scaling/network settings match the original baseline except the explicit
images, revision names and two accounting flags. No provider/consent/IAM/billing,
real-data, generic SQL or worker/schedule operation was performed.

[Post-deployment transport46268857403](https://github.com/justin-napolitano/jayburd-bookkeeping/actions/runs/46268857403)
PASS after runtime verification: public root/auth config200; private routes401;
direct privateAPI403. Both new accounting policy/status GET routes separately
returned401 without credentials; response bodies were discarded. These are
anonymous access checks, not authenticated policy or posting acceptance.

Permanent selected evidence is under
`.codinglab_artifacts/jayburd-deployment-514-20261129/{build,runtime,transport}`
in the Personal workspace; runtime receipt selected metadata SHA256 is
e7ed07ec2aaa3079d0ce6e92248f2dd106a69d939b5195e97fa28216006d4d72.
Repository restored PRIVATE after required workflows completed; independent GET
confirms private:true,visibility:private,has_pages:false.

Owner test entry: [Jayburd](https://jayburd-dev-web-9088794002.us-central1.run.app/),
refresh, choose a book, open Review accounting and Configure accounting. Save
reviewed mappings once; ordinary eligible evidence then needs no per-entry
confirmation. Normal verified-owner hosted synthetic acceptance and broader
unsupported pair/split/FX/correction behavior remain separate under334/488.

## Remaining work

Deployment514 is complete. The owner must separately exercise the normal verified
session, review actual synthetic book/source/account mappings and confirm the
hosted policy/posting experience. This release does not close broader334 or hosted
category acceptance488, nor does it qualify real data, FX, pairs/splits or posted
correction execution. Private GitHub billing511 is still unresolved.

## PR handoff

This operator branch contains deployment documentation only; deployed source is
the normally merged0dab217, built/tested/scanned as46265182470 attempt1. Stage and
diff guards apply to this record; no new application/SQL change is introduced.
GitHub514/65 retain actual release receipts, final privacy and operator disposition.
