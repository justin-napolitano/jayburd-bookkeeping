# Plaid category backfill

Issue 544 authorizes the existing account and the verified 60-day window.
Read cached Transactions history with explicit PFC v2 and the existing scoped,
reauthorized history reader. The Plaid API 2020-09-14 Transactions Get options
and PFC migration guide were reviewed on 2026-12-11. Get accepts account and
date filters and pagination. Plaid supports rereading history with a specified
taxonomy. Neither source promises categories on every transaction. Reuse the
current transfer financial profile and ISO 4217 currency-version mapping.
This vendor classification is not an ISO 20022 message or an ISO 21378 claim.

Compare two complete reads, including the provider category fields. At commit,
recheck existing connection authority and pins, then match provider ID, state,
date, currency version, exact amount, direction and pending lineage to each
current financial revision. Skip rows without primary category evidence or
already populated evidence for that revision. Retain the minimized category
observations and source response digest under a distinct artifact set. The v2
transfer set ID identifies either a normal sync set or a backfill artifact set.
The existing outbox publishes the immutable metadata revision and its provenance.

A fresh normal sync can return no historical changes. Resetting bank cursors
risks replaying financial history. The bounded cached reader avoids both.
Unit tests cover stable category comparison, and isolated SQL tests must prove
authority, exact-revision matching, replay and checkpoint preservation before
production use.
