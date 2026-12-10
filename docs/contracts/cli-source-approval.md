# Owner CLI and finite source approval

Implementation candidate for519/516, owner direction2026-12-09. Portfolio Tasks
coordination: personal-infra22. Routine acquisition control uses CLI/API; no new
dashboard, reports, categorization, provider product or automatic journal.

The Go CLI signs in through the existing Identity Platform password/TOTP flow.
Only the enrolled issuer/subject, revocation and TOTP-verified API identity grants
authority. Password/OTP/token arguments, emulator identities, caller actor IDs,
cookies and Google user-token substitution are not supported. Password and OTP
stay in memory; a session uses owner-only local storage and explicit logout.
Saved mutation plans include the authenticated provider subject; cross-owner
recovery and refresh tokens returning a different subject fail before API writes.
Credentials and response bodies never appear in error diagnostics or telemetry.
API requests remain bounded, HTTPS-only and redirect-free. Bank-imposed Link/MFA
is distinct from ordinary CLI operation and may still require bank interaction.

`POST /v1/entities/{entity}/books/{book}/connections/streams/{stream}/renew-approval`
requires the existing bearer identity, Idempotency-Key and a closed JSON body:
`expected_item_generation`, `expected_binding_revision`, `expected_stream_revision`
(positive bigint strings), `expires_at` (canonical UTC RFC3339 seconds), and
`resume` (boolean). The API derives the actor from authentication. It calls one
restricted SQL operation; the CLI has no database or cloud-deployment authority.

Initial support is deliberately one existing stream per Item, matching the actual
Production pilot. Only its current consent principal with current connect/source
authority may renew it. Disabled/revoked/disconnected/recovery-required resources,
changed pins and multi-stream Items fail closed. Expired local approval is allowed;
bank-required reauthorization is not overridden. A new deadline must be later than
both now and the prior deadline, at most60 days from execution in Production
and7 days in Sandbox. Permission duration is separate from transaction-history
coverage and retention. The explicit finite observation contract is
[observation-run.md](observation-run.md).

One serializable transaction locks current principals/book/source/Item/stream in
the established order, appends immutable approval evidence and an idempotency
receipt, updates the same Item's consent evidence/deadline and generation, fences
old acquisition leases, and optionally resumes/signals the same stream. It never
changes credentials, provider account, cursor, observations, posted entries or
categories. Same-key replay returns its committed result under current authority;
it never recalculates or extends a deadline. Same-key changed input conflicts.
Revocation denies replay. Unknown outcomes use the identical key/body.

Worker/API deployment approval remains a separate operator boundary. A successful
source approval alone does not make an expired runtime executable. The CLI must
report that distinction and must not claim successful ingestion from a queued
demand. Ongoing status uses the existing read-only stream endpoint. Existing
status/pause/request commands retain their current revision and authority checks.

Selected first-party references reviewed2026-12-09:

- Google [MFA finalize](https://docs.cloud.google.com/identity-platform/docs/reference/rest/v2/accounts.mfaSignIn/finalize):
  pending credential, enrolled TOTP factor and verification code produce an ID and
  refresh token. No MFA enrollment or permission creation is introduced.
- Firebase [Auth REST](https://firebase.google.com/docs/reference/rest/auth):
  password sign-in and secure-token refresh. This establishes transport, not ledger
  permissions; the existing [identity contract](identity-setup.md) remains authority.
- Go [x/term ReadPassword](https://pkg.go.dev/golang.org/x/term#ReadPassword):
  terminal reads without echo. Pin v0.47.0, whose official module definition uses
  the already-selected x/sys v0.49.0. This avoids hand-written terminal-mode and
  signal handling; no transitive version upgrade is required. Public module
  checksums are verified by Go against the locked go.sum before compilation.
- Existing [connection operations](connection-operations-sql.md),
  [source authority](production-pilot.md) and
  [reconnect](hosted-reconnect.md) contracts preserve scope and history. This
  explicitly adds local owner approval renewal; it does not broaden bank consent.

Alternatives: changing runtime flags alone leaves stored consent expired; ad hoc
SQL loses controlled current-owner evidence; creating another Item risks duplicate
history; rotating a working credential is not a local-approval workflow. A narrow
audited API operation is selected instead. This internal authorization message is
not an ISO20022 financial exchange. Original ISO4217 currency/date/money mappings
are unchanged; no new financial conversion, export format or conformance claim.

Acceptance: real restricted-PostgreSQL renewal/replay/lost-reply/concurrency and
revocation/stale/multi-stream/disabled/rollback-denial proofs; unchanged cursor,
credential and financial-row assertions. API tests cover exact actor derivation,
strict bodies, method/auth/key/size errors and absent composition. CLI tests use
only synthetic HTTP identity/API servers and isolated session directories to prove
MFA/refresh, secret handling, endpoint/redirect bounds and exact-key recovery.
Runtime deployment and actual bank collection remain separate516 evidence.
