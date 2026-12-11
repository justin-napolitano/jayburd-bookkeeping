<!-- stage-runbook: true -->
# Transfer relay delivery binding — 534 follow-up

## Status and boundary

Claim TRANSFER534-RELAY55-20261211; dedicated fix/transfer-delivery-binding
from main41b5bb0. Existing1–54 immutable; forward55 reserved in65.

Live API initial/repeat/daily reconciliation verified249 source observations at
head391; independent BigQuery counts233 booked/1 pending/15 removed, zero accepted
identity duplicates/current duplicates/invalid payload hashes. Private Pub/Sub
push and Scheduler delivery both204. Source relay logs retry_pending:54 used the
legacy journal observer binding, while workerruntime composes syncdispatch with
integration.sync_delivery_binding. The earlier synthetic relay fixture concealed
that mismatch by installing the legacy binding.

Reuse existing integration.sync_delivery_authorize(binding,true): restricted
publisher login, enabled delivery mandate, active service principal/read/import
membership/book and matching enabled connection worker. Preserve source grant
filter, committed head/ack fences, stable event ID, no bank/provider changes or
data reset. No new owner authority, SQL login, secret access or financial schema.
This is an internal authorization composition correction; analytics-transfer.md
financial/ISO/CloudEvents profile is unchanged. Existing source evidence is the
complete local definitions in migrations15/54, workerruntime/runtime.go and
syncdispatch/observation.go; production retry metadata supplies runtime evidence.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Regression | Real acquisition binding with54 fails the actual restricted publisher relay test |
| Repair | Forward55 replaces only the two notification functions;1–54 unchanged |
| Focused proof | Full transfer tests, eight current-authority/legacy/foreign-login denials and55 down/up passed on isolated PG17 |

## Current evidence

Compiled integration tests with local Go1.27.5 and ran in an isolated, network-none
PG17 container using restricted logins. Old54 fails the realistic fixture;55 passes
retry/stable event identity/concurrent head, full API/source lifecycle and eight
relay authority denials. Native script Docker socket is blocked; direct approved
Docker calls ran its equivalent isolated setup. No managed/source data in tests.
All108 old migration artifact hashes independently match main. make check passed
(format/vet/context, checksum and247 release tooling tests). Native full race run
is blocked in existing HTTP/socket tests by loopback bind EPERM; focused transfer
package passed. Full hosted suite remains mandatory, with no socket bypass.

## Remaining work

Normal exact source checks, reviewed PR and scanned managed migrator precede
hosted55. No manual SQL or legacy binding bootstrap; daily reconciliation stays
enabled while the source relay is repaired. Actual source publication remains
unproved. Complete hosted migration/ledger and release are pending.

## PR handoff

Refs534 and personal-infra36. Source55 changes only relay authorization composition.
No HTTP shape, financial payload, source revision, bank consent or provider change.
