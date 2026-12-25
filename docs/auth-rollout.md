# Authentication rollout

Implementation follows `ClimbLive-Auth-Plan.md` in eleven dependent PRs, rooted in
`origin/master` at `9dc52cd5d`.

## Confirmed decisions

- Add focused automated coverage for security, business logic, and migrations.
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

Migration 53 preserves printed registration codes and ticket numbers. Registered
competitors retain their IDs and results. Empty preallocated competitors become
unclaimed tickets; records with participation data are conservatively retained.
Ticket creation no longer creates competitors. A claim locks the ticket and creates
the competitor and claim in one transaction.

Legacy code-based scorecard login remains active until PR 05. The registration API
and clients change together in PR 01; deploy the API and frontend assets together.

## Authorization transition

PR 02 moves use cases to `Authorize(permission, scope)`. Typed scope constructors
accept already-loaded server/domain records, not bare request IDs or parent IDs.
The use case is the trust boundary: it loads the target from its repository and
derives its persisted organizer, competition, and competitor relationships before
authorization. Client templates, patches, and submitted ticks never supply an
authorization scope. The authorizer does not re-fetch the resource hierarchy;
authentication and applicable role lookups remain its responsibility.

The centralized permission matrix denies unknown permissions, zero/invalid scopes,
and incompatible scope kinds, including for administrators. `domain.Resource`
remains separate from authorization scopes for low-level role-assignment targets.

The legacy credential and ownership implementation remains inside the authorizer
until identity/session cutover. It is not part of the use-case authorization
interface. Public competition information remains public.

## Manual Cognito email import

PR 03 retains `user.username` and a case-sensitive `cognito_identity.username`
mapping. Existing users receive permanent random identity IDs, initially without
email. No email address is guessed from a username. Legacy authentication remains
active while the import is prepared.

Only import addresses confirmed as verified in the authoritative Cognito export.
Normalize surrounding whitespace and the domain's case, preserve the local part
exactly, and do not strip dots, tags, or provider aliases. Initial email support is
ASCII, including punycode domains. Conflicting addresses require manual review;
never merge identities to resolve a uniqueness error.

For each verified export entry, update the identity through its existing username:

```sql
UPDATE identity
JOIN cognito_identity ON cognito_identity.identity_id = identity.id
SET identity.email = 'LocalPart@example.com'
WHERE cognito_identity.username = 'exact-cognito-username'
  AND identity.email IS NULL;
```

Keep the export and imported addresses out of version control and application logs.
Run `backend/database/backfill_identity_roles.sql` after the import. It copies only
the existing user's organizer memberships and admin flag, never memberships from an
email match. It is idempotent and skips identities with no imported verified email.
The role tables use composite foreign keys to prohibit anonymous organizer/admin
associations and prevent removing their verified email while those roles exist.

Before PR 04 cutover, the following query must return no rows:

```sql
SELECT user.id, user.username
FROM user
LEFT JOIN legacy_identity ON legacy_identity.user_id = user.id
LEFT JOIN identity ON identity.id = legacy_identity.identity_id
WHERE identity.email IS NULL
  AND (user.admin = 1 OR EXISTS (
    SELECT 1 FROM user_organizer WHERE user_organizer.user_id = user.id
  ));
```

Review role counts and memberships against `user_organizer` and `user.admin` before
cutover. The bridge must validate a Cognito token's subject and username and bind the
subject only to that established username mapping; email alone is not proof of the
legacy identity. Keep both username mappings after Cognito application removal.

Migration 55 is intentionally irreversible: rolling back application code must not
regenerate permanent identity IDs. Restore a database backup only as an explicit
operational recovery action.
