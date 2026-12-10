# Finite Production observation run — 532

Owner2026-12-10 explicitly authorizes60 days of continued collection/monitoring
on the existing verified account. This duration is distinct from historical
coverage516. Approved end2027-02-08T16:11:54Z; no indefinite or extra-account grant.
Normal owner password/TOTP CLI renewal remains the only source-approval path.
No ad hoc SQL, refresh/relink, credential copies or financial data in telemetry.

## Authority and scheduling

Forward53 retains original-owner/current principal, source/book/worker permissions,
fencing, immutable approval receipts and expiry rules. Production maximum becomes
60 days; Sandbox remains7 days. Current source/cursor/credential identity is retained.
Production API, worker and receiver configuration caps60 days; runtime expiry is
separate and must match the approved end. Ordinary startup remains read-only.

Explicit Production publisher `-observation-stream=UUID` opts exactly one existing
stream under its existing binding into daily catch-up and aggregate health. Legacy
publishers and Sandbox stay unchanged. On each existing minute tick, restricted
SQL may enqueue one durable daily signal only if active/currently eligible,
requested=completed, no live acquisition set, no unrecovered delivery, and no
successful completion in24h. Existing completion/cursor code owns collection;
failed/quarantined work is never resurrected. Same-day replay creates no duplicate
signal. Pause/disconnect/revocation/bank reauthentication/expiry deny acquisition.

SQL health is scoped to the pinned stream/binding and publisher login. It returns
only closed operational state and stream/delivery counts/ages, never financial
rows, provider IDs, amounts, descriptions, credentials or payloads. Healthy heartbeat
emits every successful observation tick; quarantined delivery, queued>15min,
last completion>26h, revoked/expired access are unhealthy. Paused is explicit.
Runtime deadline blocks new provider work at the end; periodic scheduling then
stops producing source demand. Retain collected data under existing policy.

## Monitoring and source review

[Google log counters](https://docs.cloud.google.com/logging/docs/logs-based-metrics/counter-metrics),
[PromQL metrics/names/resources](https://docs.cloud.google.com/monitoring/promql),
[PromQL alert condition](https://docs.cloud.google.com/monitoring/api/ref_v3/rest/v3/projects.alertPolicies#PrometheusQueryLanguageCondition)
and [notification channels](https://docs.cloud.google.com/monitoring/support/notification-options),
selected public sections reviewed2026-12-10. Use scoped closed JSON health events,
counter metric, 60s evaluation, heartbeat absence10min and unhealthy events. PromQL
gates both alerts to the explicit start/end (vector(time()) comparisons), preventing
expected campaign expiry from alerting as a failure. Do not disable metric/query
validation. Prove expressions and live metrics before claiming monitors active.
Counters are nonnegative DELTA counts. Use `sum_over_time` to total recent events;
`increase` differentiates cumulative counters and can treat steady delta counts
as no events. See [Prometheus delta querying](https://prometheus.io/docs/prometheus/latest/feature_flags/#otlp-native-delta-support),
Querying section; this does not enable experimental ingestion in the application.
Both event windows are10 minutes to accommodate log-metric ingestion delay,
following [Google's log-metric alert guidance](https://docs.cloud.google.com/monitoring/alerts/using-alerting-ui).
Personal email notification is optional and pending owner preference; console-only
is the fallback. Never use corporate mailbox or copy a GitHub/owner token to cloud.
No automatic alert-triggered mutation. Provider rejection/auth loss requires safe
operator/owner handling. Notification delivery must be verified separately.

No new financial exchange or mapping: existing Plaid2020-09-14/ISO4217 exact source
mapping remains; ISO20022/21378 applicability unchanged. This slice is bounded
operational authority and scheduling/health metadata, not accounting recognition.

## Year boundary decision

The installed USD/840/minor-unit2 reference has a local applicability end of
2027-01-01, independently of provider consent. Reuse the already reviewed SIX
List One2026-09-17 release/hash from production-book-bootstrap; do not claim a
new current ISO release or an ISO effective date. Append a distinct immutable
local coverage version[2027-01-01,2027-02-09) for this explicitly authorized run.
Preserve the existing version, source binding, source dates and posted history.
The final day covers provider dates through February8; runtime authority still
ends February8 at16:11:54Z. This is a local coverage continuation, not a prediction
that no ISO amendment can occur; unsupported changed currency/precision fails closed.

Forward53 invokes an owner-only exact installer only in bookkeeping_prod with
the exact existing public-reference anchor. Wrong/missing anchor, ID collision
or overlapping reference fails atomically. Other databases are untouched unless
their operator explicitly invokes the installer. No runtime self-provisioning.
Installed reference evidence makes downgrade refuse; use a reviewed forward fix.
Health reports blocked immediately if dated monetary reference coverage for
January1 through February8 is absent, so live healthy heartbeat verifies this
prerequisite before the date boundary arrives.
Existing book periods/recognition policies still end at their current dates:
collection remains independent of posting, with zero journals asserted in proof.
Named proof TestObservationUSDRollover covers exact replay/conflict/overlap,
both sides of midnight, precision/identity checks and preservation of old metadata.
Synthetic proofs must cover daily/no-change/replay, quarantine/paused/revoked/expired
and foreign stream/login denials,60/61-day caps, telemetry redaction and end-gated
queries. Managed53, compatible qualified immutable images, monitoring readback and
normal owner60-day renewal are distinct activation evidence; configuration alone
must not be called an active60-day run.
