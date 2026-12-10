# Owner CLI and API

Candidate519: ordinary source control uses the Go CLI and existing authenticated
API. No web dashboard is needed. The existing HTTPS API gateway is transport;
it still must be deployed/available. Bank-imposed reauthentication can require
the bank's own sign-in flow. No browser cookies or database login are used.

## Build and sign in

```sh
make cli
./bin/jayburd auth login --email YOUR_ACCOUNT_EMAIL
./bin/jayburd auth status
./bin/jayburd books
./bin/jayburd connections --entity ENTITY_UUID --book BOOK_UUID
./bin/jayburd use --entity ENTITY_UUID --book BOOK_UUID --stream STREAM_UUID
```

Password and TOTP are read without echo from the controlling terminal. They are
not flags, environment variables or saved files. Only an owner-readable refresh
credential is retained under the OS user-config directory's `jayburd` folder;
the directory is0700 and session file0600. ID tokens stay in memory. API identity
and current enrollment are checked before saving the session. API requests
continue to enforce revocation, TOTP and book/source permissions server-side.
Use `auth logout` to remove this profile's local credential; unrelated browser
sessions are not revoked. Never copy session contents into chat or an issue.

The default profile is `production`. To select the separate Sandbox gateway use
`./bin/jayburd --profile sandbox ...`. Profiles have separate sessions, selected
sources and saved requests. No arbitrary endpoint or token override is accepted.
`--state-dir` selects a private owner-only directory for explicit local setups;
it must not be a shared directory or symlink.

If login fails before the password prompt because the local IPv6 route is broken,
put `--ipv4` before the command: `./bin/jayburd --ipv4 auth login --email EMAIL`.
Use it on subsequent commands on the same network. HTTPS verification, fixed
destinations, redirects, timeouts and normal identity checks remain enforced.

## Daily commands

```sh
./bin/jayburd sync status
./bin/jayburd sync request
./bin/jayburd sync pause
./bin/jayburd sync resume --authorize-for 7d
./bin/jayburd sync renew --authorize-for 24h
```

`use` first verifies the actual stream through the API. Its selected entity/book/
stream supplies later defaults; explicit scope flags can override it. Discovery
and status print private authorized JSON on stdout. Treat that output as private;
do not publish it to CI or repository artifacts. The CLI does not connect to SQL.

`resume` explicitly renews local owner permission and requests acquisition of the
same stream; `renew` preserves its paused/active state without requesting sync.
Both need either `--authorize-for` (positive, up to60 days in Production or7 in Sandbox) or an exact UTC
`--until 2026-12-10T12:00:00Z`. Initial renewal support is one stream per Item and
the original currently authorized owner. Shared Items fail without broadening
sibling authorization. Revoked/disconnected/bank-reauth-required resources fail.

History coverage and permission duration are independent. For the finite observation run use
`sync resume --until 2027-02-08T16:11:54Z --request-id observation532-20261210`.
See [the observation runbook](runbooks/observation-run.md) for prerequisites and monitoring.
Renewal does not change the Item, credential, source IDs, cursor or imported
history. Sync consumes complete available deltas; it must not discard older
pages just to hide them from a60-day view. No categories or journals are created.

## Retry and inspect

Every mutation saves its exact pins, deadline, body and key before transmission.
Success prints `request_id`; an unknown/failed response prints a recovery key.
Repeat the identical command with that ID, including the original arguments:

```sh
./bin/jayburd sync resume --authorize-for 7d --request-id RETURNED_ID
./bin/jayburd sync status
```

The saved absolute deadline is reused; retry does not grant another7 days. A
changed command under that ID is rejected locally or by the API. Concurrent
same-ID commands cannot overwrite saved work. A new request ID is a new intent,
not recovery for an ambiguous previous response. Do not delete pending request
files to resolve an unknown outcome.

Saved requests are bound to the signed-in owner's provider subject as well as
the profile and source. Logging in as another owner cannot reuse them; refreshed
sessions must retain that same subject. The API remains the identity verifier.

`collection_complete: false` in a mutation response is deliberate: approval and
queued demand are not proof that a worker fetched data. Check requested/completed
generations, last successful completion and errors with `sync status`; separate
dated coverage/count/gap evidence is needed to accept the60-day import.

## Runtime activation and release

Source approval does not silently extend the deployment's separate operator
deadline. The current Production API/publisher/consumer were observed with the
expired November3 deadline. Compatible API/schema/gateway deployment and reviewed
runtime activation remain516 operator work, using the existing CLI-managed cloud
deployment path. This candidate CLI must report stalled/denied operation rather
than claiming to activate those resources. No cloud/IAM/spending change is made
by an ordinary owner command.

Before release: apply reviewed forward migration50 through managed tooling,
deploy compatible API and gateway, validate current runtime approval, then have
the owner run normal CLI login/selection/renewal. Never replace owner sign-in with
a Google user token, caller actor UUID, emulator or privileged SQL update.

## Direct API

Existing connection discovery/status and `/operations` routes are unchanged.
The new owner renewal route uses the same bearer identity and Idempotency-Key:

```http
POST /v1/entities/ENTITY_UUID/books/BOOK_UUID/connections/streams/STREAM_UUID/renew-approval
Authorization: Bearer OWNER_IDENTITY_PLATFORM_ID_TOKEN
Idempotency-Key: STABLE_REQUEST_ID
Content-Type: application/json

{
  "expected_item_generation": "2",
  "expected_binding_revision": "1",
  "expected_stream_revision": "1",
  "expires_at": "2026-12-10T12:00:00Z",
  "resume": true
}
```

This is a placeholder protocol example, not a token to paste into shell history.
Obtain pins from authenticated stream status. The response includes immutable
approval identity/deadline and the original stream status. Identical replay
returns the original receipt under current authority. See the
[approval contract](contracts/cli-source-approval.md) and OpenAPI schema.

## Check stored history

After a completed sync, read only stored aggregate evidence:

```sh
./bin/jayburd --ipv4 sync coverage --days 60
./bin/jayburd --ipv4 sync coverage --days 60 --verify-provider
```

The default is the60 complete UTC dates ending yesterday. `--through YYYY-MM-DD`
selects an explicit inclusive end date; supported windows are1–90 days.
The second command explicitly compares two bounded scans of the existing
account's available provider history with PostgreSQL. `matched` means identical
IDs, states, dates, currencies, amounts, directions and pending links in that
window. It does not guarantee the bank supplied all institutional history.
Limits, changing snapshots and unavailable comparison remain visible outcomes.
No sync, relink, refresh, categories, journal or approval extension is performed.

For a subsequent incremental receipt, run `sync request`, retain its request ID,
then `sync status` until completed_generation reaches the accepted generation.
Repeating that same request ID recovers/replays the original intent; it does not
request another generation. Compare coverage again after completion. Source and
runtime approvals must still be valid. See [coverage contract](contracts/sync-coverage.md)
and [release evidence](runbooks/sync-coverage.md) for deployment status.

Cold-start correction530: the Production gateway allows45s and the native client
60s for startup/delivery; API/comparison execution remains bounded. Failed reads
report only safe HTTP status and ordinary command retry advice. Mutations retain
the saved request body/ID and existing lost-response recovery. See
[measured timeout evidence](runbooks/cli-timeouts.md).
