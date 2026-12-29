# Authentication rollout

Implementation follows `ClimbLive-Auth-Plan.md` in eleven dependent PRs, rooted in
`origin/master` at `56fa1e69a`.

## Confirmed decisions

- Keep focused automated coverage for security and business logic. Retain the
  shared schema-parity test in `backend/database/migrations_test.go` as the sole
  exception to the prohibition on migration/database integration tests.
- Genuinely new verified email identities receive a new default organizer. Existing
  organizer or administrator access is never inferred from email verification.
- Named-account sessions have a seven-day lifetime. Anonymous sessions retain the
  planned 365-day sliding lifetime.
- Deploy PR 05 between competitions. Removing legacy code authentication invalidates
  old scorecard credentials, and organizer-assisted recovery becomes available in
  PR 06. Do not deploy that cutover during an active competition.

## Sequence

1. Independent registration tickets
2. Permission-based authorization
3. Identities and roles
4. Session infrastructure, Cognito bridge, and admin migration
5. Competitor authentication and legacy removal
6. Grants, completion tokens, and competitor recovery
7. SMTP email delivery
8. Email OTP authentication and Cognito removal
9. Dynamic registration grants
10. Device pairing
11. Rotating registration grants over SSE

## Ticket migration

Migration 54 preserves printed registration codes and ticket numbers. Registered
competitors retain their IDs and results. Empty preallocated competitors become
unclaimed tickets; records with participation data are conservatively retained.
Ticket creation no longer creates competitors. A claim locks the ticket and creates
the competitor and claim in one transaction.

Ticket IDs are UUIDs. The separate per-competition `number` is used for printed
labels and range selection; existing printed numbers survive migration. New
numbers are allocated under the same competition lock as the ticket limit.
The use case allocates ticket IDs and numbers. Repository reads never implicitly
lock: claims use `LockTicketByCode`, and creation/transfers use
`LockTicketsByCompetition`. `StoreTicket` persists caller-supplied tickets for all
three operations. Inserts reject duplicate codes rather than updating the ticket
that already owns the code. Competition transfers restore the original IDs,
printed codes, numbers, claim timestamps, and competitor references.
The competitor `(id, competition_id)` index is the referenced key for
the ticket's composite foreign key, preventing a ticket from claiming a
competitor in another competition. It is not a query optimization. The primary
key already makes `id` unique; this supporting index need not repeat `UNIQUE` on
the deployed MariaDB version.

Legacy code-based scorecard login remains active until PR 05. The registration API
and clients change together in PR 01; deploy the API and frontend assets together.

## Authorization transition

PR 02 moves use cases to `Authorize(permission, resource)`. Resources implement
`domain.Resource` through a `Scope()` method that snapshots their loaded relationships.
The use case is the trust boundary: it loads the target from its repository and
derives its persisted organizer, competition, and competitor relationships before
authorization. Client templates, patches, and submitted ticks never supply an
authorization scope. The authorizer does not re-fetch the resource hierarchy;
authentication and applicable role lookups remain its responsibility.

The centralized permission matrix denies unknown permissions, zero/invalid scopes,
and incompatible scope kinds, including for administrators. An administrator may
exercise any permission only after that applicability check. `domain.Resource`
also identifies low-level role-assignment targets; ID-only assignment helpers do
not replace loaded resources at authorization boundaries.

The legacy credential and ownership implementation remains inside the authorizer
until identity/session cutover. It is not part of the use-case authorization
interface. Public competition information remains public.
