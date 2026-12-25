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
