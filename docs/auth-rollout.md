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

## Manual Cognito email import

PR 03 converts the existing user records directly into `identity`. Existing users
keep their exact, optional `username`; permanent UUIDs identify all identities.
Competition creator references are converted to these same UUIDs. No `user`,
`legacy_identity`, `cognito_identity` or duplicate membership tables remain after
migration 56. The SQL conversion assigns UUIDs using MariaDB's `UUID()` function;
these are stable account identifiers, not credentials or authentication secrets.

Migration 56 copies the exact organizer memberships and admin flags automatically,
then retargets competition creator references and removes the old tables. There is
no separate role-backfill script to run. Take an access-membership snapshot before
deployment and compare it with the new role tables before authentication cutover.
Legacy authentication remains active while verified emails are imported.

Only import addresses confirmed as verified in the authoritative Cognito export.
Normalize surrounding whitespace and the domain's case, preserve the local part
exactly, and do not strip dots, tags, or provider aliases. Initial email support is
ASCII, including punycode domains. Conflicting addresses require manual review;
never merge identities to resolve a uniqueness error.

For each verified export entry, update the identity through its existing username:

```sql
UPDATE identity SET email = 'LocalPart@example.com'
WHERE username = 'exact-cognito-username' AND email IS NULL;
```

Keep the export and imported addresses out of version control and application logs.
No email address is guessed from a username, and email matching never copies roles.

Account APIs use `GET /identities/self`,
`GET /identities/{identityID}/competitions` and
`GET /organizers/{organizerID}/identities`. The ID is the same permanent UUID used
by authentication; no numeric-ID or synthetic-username lookup is required. Deploy
all clients with the API because the old `/users` paths are not retained.

### Identity schema rationale

- `identity.id` is the UUID used by sessions, associations, account/member APIs
  and `competition.created_by`. No numeric user ID or separate user model remains.
- `identity.username` is a nullable, case-sensitive legacy login alias, not a
  required username for new users. It has no scheduled retirement. During the
  PR 04 bridge, `cognito_subject` binds the validated provider subject directly on
  this same record. PR 08 drops `cognito_subject` and its index when removing that
  bridge. Neither field grants roles.
- `identity_competitor.competition_id` is part of the primary key so an identity
  can have at most one competitor per competition. Its composite foreign key also
  ensures that the competitor belongs to that competition.
- Organizer/admin associations contain identity IDs only. The role assigner reads
  the stored identity and requires a verified email in application code. Identity
  creation is insert-only: existing verified emails are never cleared by user
  synchronization, anonymous-session creation, logout or device reset.

Before PR 04 cutover, the following query must return no rows:

```sql
SELECT identity.id, identity.username FROM identity
WHERE identity.email IS NULL
  AND (EXISTS (SELECT 1 FROM identity_admin WHERE identity_id = identity.id) OR EXISTS (
    SELECT 1 FROM identity_organizer WHERE identity_id = identity.id
  ));
```

Review role counts and memberships against the pre-migration access snapshot before
cutover. The bridge validates the provider subject and username against the same
identity record; email alone is not proof of legacy ownership. Retain the optional
username after Cognito application removal so existing users can request email
codes using their old username in PR 08.

Migration 56 is intentionally irreversible: rolling back application code must not
regenerate permanent identity IDs. Restore a database backup only as an explicit
operational recovery action.
