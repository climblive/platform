# Authentication rollout

Implementation follows `ClimbLive-Auth-Plan.md` in eleven dependent PRs, rooted in
`origin/master` at `9dc52cd5d`.

## Confirmed decisions

- Add focused automated coverage for security, business logic, and migrations.
- Genuinely new verified email identities receive a new default organizer. Existing
  organizer or administrator access is never inferred from email verification.
- Named-account sessions have a seven-day sliding lifetime. Anonymous sessions retain the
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

PR 04 retains this boundary for cookie authentication: sessions and current role
associations are resolved server-side, without loading the target hierarchy again.
Deleting an organizer invitation uses the persisted invitation's organizer scope,
not an organizer ID supplied separately by the request.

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

## PR 04: coordinated admin session cutover

Deploy the backend and admin assets together. Migration 56 adds persistent sessions;
it does not import email addresses or grant roles. Finish the manual verified-email
import, run the backfill, and review exact role memberships **before** cutover in
each environment. The missing-import query above must return no privileged users.
Also check that every account expected to sign in has its verified email imported.
No production/AWS data is fetched by this implementation.

The temporary bridge accepts only RS256-signed Cognito **access** tokens from
`https://cognito-idp.eu-west-1.amazonaws.com/eu-west-1_Jftnyms2n`, bound to client
`3f4kaboftp5u3piqa6nfao5qpp`, with an unexpired `exp`, UUID subject, and username.
These fixed values match the existing frontend provider configuration. It looks up
the retained, case-sensitive username mapping inside a transaction, checks any
already-bound subject, and binds an unbound subject only from that validated token.
Unique subject constraints prevent reusing a subject for another identity. Token
email claims are not used to find, merge, or elevate identities.

An unknown mapping, missing imported verified email, or invalid/unnormalized import
returns `403 {"code":"identity_import_required"}` without creating a session or
changing access. The admin displays a support/migration message. Resolve the
authoritative import manually; do not make emails up, infer them from usernames,
or fall back to legacy permissions. New-account onboarding is deferred to PR 08;
the transitional admin no longer advertises Cognito sign-up.

### Session API and credentials

Paths below are relative to `/api`:

| Endpoint | Behavior |
| --- | --- |
| `POST /auth/cognito` | Explicit OAuth callback supplies `Authorization: Bearer <access-token>`; creates a fresh session and revokes the replaced cookie session atomically. |
| `GET /auth/identity` | Returns the current identity; `401` if no active session. Never creates an identity/session. |
| `POST /auth/logout` | Revokes the active session and clears its cookie; safe to repeat without a session. |

Ordinary protected admin APIs no longer accept Cognito bearer authentication.
They use the host-only `__Host-session` cookie with `Secure`, `HttpOnly`,
`SameSite=Strict`, `Path=/`, and no `Domain`. Each secret is 32 random bytes encoded
as unpadded base64url; only its SHA-256 hash is persisted. Named sessions slide by
seven days and anonymous sessions by 365 days. Database expiry and cookie expiry
renew together after 24 hours of activity since the previous renewal, not on every
request. Expired/revoked sessions cannot renew. Browser/network failures can prevent
delivery of a renewal cookie; the old browser expiry remains a conservative limit.

Every login creates a fresh session ID and secret, including signing back in as the
same account. Switching accounts revokes only the replaced active session, does
not copy roles, and invalidates operations bound to that session ID. Other devices'
sessions remain independent. Logout must successfully revoke the server session
before redirecting through Cognito logout; failures are shown for retry. Legacy
localStorage access/refresh tokens are removed, never refreshed or silently bridged.
An expired cookie requires a new explicit sign-in. No refresh-token system is added.

First-party roles are now authoritative on every protected request. Legacy user IDs
and usernames remain for `GetSelf`, competition creator attribution, and existing
frontend response shapes, but admin flags, organizer lists, competition lists, and
organizer member lists resolve from the identity role tables. Organizer creation
and invitation acceptance assign verified first-party roles transactionally. Do not
rerun the legacy privilege backfill after cutover: it is an import tool, not an
ongoing synchronization mechanism, and could restore deliberately revoked roles.

PR 04 temporarily selected legacy competitor credentials exclusively, never combining
them with an admin cookie. PR 05 removes that authentication path completely.

### Origins, environments, and local setup

`APP_ORIGIN` is exactly one browser-facing origin, with no trailing slash/path.
It defaults to `https://climblive.app`; the deployment workflows explicitly select
`https://climblive.app` for production and `https://labs.climblive.app` for labs.
All unsafe API requests, including login/logout and competitor mutations,
must carry that exact `Origin`. Missing, `null`, sibling-subdomain, wrong-scheme,
and wrong-port origins are rejected. When `Sec-Fetch-Site` is present it must be
`same-origin`. Nonbrowser maintenance/E2E clients must explicitly send `Origin` too.
Cookie-bearing reads also require a matching `Origin` or `Sec-Fetch-Site:
same-origin`; sibling-origin GETs cannot read private data or silently extend a
privileged session. Nonbrowser session clients must send the exact `Origin` even
on GETs.
Public GETs and initial external QR navigations stay read-only and do not create
sessions. A subsequent same-origin API request resolves the Strict cookie.

Keep production/labs databases isolated. Host-only cookies are never shared between
the hosts; neither origin is accepted for the other's mutations. CORS does not grant
credentialed cross-origin access. No grant/completion signing infrastructure is
introduced in PR 04; PR 06 adds the environment-isolated signing key below.

For local development set `APP_ORIGIN` to the actual frontend origin and proxy
`/api` to the backend under that same browser origin. HTTPS is recommended and is
required to exercise Secure cookies consistently across browsers. Cookie attributes
are never relaxed for development. Explicit HTTP origins are accepted only for
loopback/`localhost` and the local Docker hostname `host.docker.internal`; the latter
supports the existing containerized E2E runner, whose API seed client explicitly
forwards cookies. This is not a production HTTP deployment option. `NO_TLS=true`
does not disable origin protection or Secure cookies.

For the existing local Cognito callback, run the API with
`NO_TLS=true APP_ORIGIN=http://localhost:5173` and start the admin with
`pnpm --filter admin dev --port 5173` from `web`. Its development proxy forwards
`/api` to `127.0.0.1:8090` without changing the browser origin, and preserves OAuth
callback parameters when redirecting `/admin` to Vite's `/admin/` entry. Chromium's
localhost Secure-cookie exception supports this HTTP-only local setup; use a local
HTTPS proxy and registered callback when testing other browsers. Do not copy this
HTTP setup to labs or production.

Expired/revoked rows can be removed during scheduled database maintenance after a
conservative retention period (for example 30 days). Retain active sessions and
review foreign-key dependencies before cleanup in later phases. No Redis or
in-memory authentication state is required.

### Rollout verification gate

In labs, verify an imported organizer and admin retain their exact prior scopes,
an unimported account fails clearly, ordinary bearer requests fail, role revocation
takes effect without issuing a new cookie, and logout/account-switch cookie replay
fails. Check the actual Set-Cookie attributes, periodic DB/cookie renewal, and
production-versus-labs origin rejection. Production rollout remains gated on that
review and the manual verified-email import; automated tests use fictional local
fixtures and do not validate real imported accounts.

## PR 05: competitor session cutover

**Deploy between competitions only**, with API, standard scorecard, failsafe
scorecard, and admin assets together. Migration 57 removes the obsolete competitor
credential column and its unique index. Independent ticket codes, competitor IDs,
names, ticks, and results are preserved. No identity associations are inferred from
old codes, devices, usernames, or email addresses. The migration is deliberately
irreversible; application rollback cannot restore legacy credentials. Take and
verify an operational database backup before this coordinated cutover.

Previously saved scorecard devices lose their old code-based access. Their results
are not deleted. **Organizer-assisted recovery is not available until PR 06.** Do
not deploy PR 05 while competitors still need their existing scorecards, and do not
promise access recovery during the gap. After PR 06, organizers must explicitly
restore each relevant competitor association. A claimed printed ticket can never
serve as recovery or scorecard authentication, including after reset or sign-in.
Unused printed eight-digit links and manual entry still work for registration.

### Registration and scorecards

- `GET /auth/identity` resolves the existing cookie after frontend load. The
  same-origin API request, not the initial external camera navigation, is the
  session trust boundary. GETs and link previews do not create identities or access.
- `POST /auth/anonymous` creates a persistent anonymous identity/session only when
  needed by explicit registration submission. An existing active session is reused,
  including a named account, rather than replaced or upgraded. Registration shows
  the named account currently associated with the browser.
- `POST /competitions/{id}/tickets/{code}:claim` requires an active first-party
  session. The competition and ticket are locked; competitor creation, scoped
  competitor-role assignment, and ticket claim commit together. Failed/conflicting
  registrations leave the ticket unused and create no orphan competitor. The unique
  identity/competition key prevents concurrent duplicate participation.
- `GET /codes/{code}/ticket` accepts only unused tickets. Claimed tickets are
  rejected without exposing the competitor. `/codes/{code}/competitor` and
  `/competitors/{id}:register` are removed. `Authorization: Regcode ...` is rejected,
  even with a valid cookie. Ordinary bearer authentication remains rejected too.
- `GET /scorecards` lists only the current identity’s competitor associations.
  `/scorecards/{competitorId}` and `/scorecards/{competitorId}/edit` are ordinary
  noncredential frontend routes. Basic-mode equivalents use `/failsafe/scorecards/`.
  Knowing a competitor ID/link is not authorization. Reads and writes require the
  applicable scoped first-party role; anonymous competitor roles do not require
  verified email and never grant competition/organizer/platform management.
- Scorecard credentials are no longer read from or written to localStorage.
  There is no old-device compatibility or credential-to-session bridge. Old browser
  data has no effect; the server cookie and current role associations are authoritative.
- The secondary **Device options → Reset this device** action warns about anonymous
  access loss, revokes the active session, and clears its cookie without deleting
  competitors or results. Named sessions are also signed out. Admin email sign-in
  warns before replacing anonymous scorecard access; it does not transfer roles.

Competition transfer snapshots the competitor associations while holding the same
competition lock as claims, then restores them transactionally with the tickets and
competitors. Intentional competitor deletion cascades its associations; session
reset/logout never deletes participation data.

### Verification and tooling

Automated tests cover first-party competitor scoping, anonymous/named session reuse,
claimed-ticket rejection, atomic rollback, real-database concurrent claims and
competition transfer, migration preservation, and both browser scorecard variants.
Offline browser tests also exercise external-site navigation followed by same-origin
cookie resolution, named-account display, reset, and no creation from public loads.
These are local Chromium checks, not real-camera/device or production/labs validation.

The simulator now consumes **unused tickets only** and establishes an independent
anonymous session per runner. It retains cookies only in memory for that run; reruns
need new unused tickets. Its exported `appOrigin` must exactly match `APP_ORIGIN`.
Maintenance clients explicitly send Origin and forward cookies, including local HTTP
transport; browser cookie security is unchanged. No tests are added to the simulator.

Before production, verify the existing admin import/backfill gate and actual cookie
attributes remain correct, then exercise registration, scoring, reload/restart,
session revocation, transfer, strict external QR navigation, and environment-origin
isolation in labs. Keep PR 06 recovery readiness and the between-competitions
deployment window as explicit operational gates.

## PR 06: organizer-assisted competitor recovery

Deploy API, admin, standard scorecard, and basic scorecard assets together after
PR 05. No database migration or grant/reservation/redemption table is added. Existing
competitors, printed tickets, ticks, results, identities, and associations are retained.
This is organizer-assisted recovery only, not self-service or device transfer.

### Signing configuration

Provision a **different** `GRANT_SIGNING_KEY` secret in each GitHub deployment
environment (`test` and `production`). It is a standard-base64-encoded random
32-byte Ed25519 seed, for example generated offline with `openssl rand -base64 32`.
Never commit, print, reuse across environments, or include it in support logs. The
deploy action requires it and supplies it over SSH stdin into the root-only (0600)
`/etc/climblive-grants.env` environment file loaded by systemd, not command arguments
or deployment output. Local API runs
also require their own development key. Startup fails closed if the key is absent
or malformed. Do not copy the deterministic keys used in automated fixtures.

The JWT issuer is the validated exact `APP_ORIGIN`: production expects
`https://climblive.app`, labs expects `https://labs.climblive.app`. Both issuer and
the isolated signature key must match. Only EdDSA signatures are accepted. Original
role grants require `climblive-grant` audience and `climblive-grant+jwt` header type;
completion tokens require `climblive-completion` and `climblive-completion+jwt`.
Both require the role operation discriminator, allowlisted Competitor role, positive
competitor ID, issuing identity attribution, issued-at, expiration, and token ID.
Only completion tokens carry a required nonzero internal session ID. Neither token
is accepted as a cookie or ordinary Authorization credential.

Recovery grants last **two minutes**. Each successful exchange creates a newly
signed independent **five-minute** completion, even if the original grant expires
sooner. Durations are code constants, never deployment configuration. Replacing the
key invalidates all outstanding grants and confirmations in that environment;
sessions and established associations are unaffected. Coordinate key changes across
all API instances. There is no key overlap/rotation service in this layer.

### Recovery API and UI

Paths below are relative to `/api`; unsafe requests require the exact Origin as before.

| Endpoint | Behavior |
| --- | --- |
| `POST /competitors/{id}/recovery` | Loads the competitor and authorizes ManageCompetition against its trusted persisted scope, then issues an attributed reusable role grant. |
| `POST /grants/exchange` | Accepts `{token}` with an original grant. Reuses the active cookie identity/session, including named accounts; creates anonymous identity/session only when none is active. Returns confirmation details and an independent completion JWT, without assigning access. |
| `POST /grants/complete` | Accepts `{token, confirmed: true}` with a completion JWT and its active initiating cookie. Locks/rechecks the session and competition and assigns the existing competitor through `roles.Assigner` transactionally. |
| `GET /competitors/{id}/associations` | Organizer-only identity list, including verified email when present. |
| `DELETE /competitors/{id}/associations/{identityId}` | Organizer-only removal of exactly that competitor association. Idempotent; does not revoke sessions or delete participation data. |

The admin competitor view manually generates a static QR, shows its expiry, hides
it after expiry, and supports manual regeneration. There is no rotation or SSE.
Recipients open `/recover#grant=...` (or `/failsafe/recover#grant=...`): the fragment
is not sent in HTTP requests or referrers and is removed from visible history before
telemetry starts. Same-document rescans are also read and stripped. Grant and
completion credentials are sent only in POST JSON, kept in transient memory, and
excluded from query keys and persistent browser storage. Recovery navigation
breadcrumbs are suppressed; request telemetry strips fragments. Do not enable
proxy/body logging, session replay, or credential-bearing diagnostic captures for
these endpoints. API responses remain `no-store`; access logs record paths only.

After frontend load, a same-origin identity request resolves the Strict cookie
before exchange. Initial QR navigation and GET/link previews never create identities
or change roles. Confirmation shows competition, competitor, and the current named
account when applicable. It explicitly explains anonymous/named identity reuse and
requires the recipient to confirm before opening the existing scorecard. Switching
accounts is not part of recovery. Refreshing loses the transient confirmation and
requires rescanning a still-valid grant or obtaining a new QR.

### Retry and revocation policy

- Multiple devices may exchange the same original grant while valid; each has its
  own session-bound completion. Copying a completion to another session fails.
- Issuer authorization is checked **only at issuance**, never at exchange or
  completion. Revoking the organizer's role stops new issuance, but valid existing
  grants and confirmations retain their expiry windows.
- Completion requires the active original session, including a transactional
  recheck after request authentication. Logout, reset, account switch, and session
  revocation invalidate its ability to complete; other devices remain independent.
- Assignment is idempotent and preserves previous associations. The unique
  identity/competition key prevents taking a different competitor in that competition,
  including concurrent confirmations; conflicts leave existing access unchanged.
- Cancel only discards the frontend token. The server does not consume, track,
  cancel, or individually revoke stateless confirmations. A retained completion
  remains reusable with its active session until expiry.
- Removing an association does **not** invalidate an outstanding completion. It can
  restore that association before expiry. Closing/regenerating the organizer QR also
  does not revoke previously issued tokens. The UI warns about these accepted windows.
- A claimed ticket still cannot recover access. Recovery never transfers the old
  identity, merges accounts, or infers privileges from an email address.

### Verification gate

Focused JWT, business-logic, real-MariaDB/API infrastructure, race, and offline
browser tests cover original reuse across devices, independent expiry, wrong token
kind/issuer/audience/signature/role/claims, session binding, explicit confirmation,
idempotency, concurrent conflicting associations, issuer-role revocation, recipient
logout/account switch, and the outstanding-token policy after association revocation.
The live browser suite also includes standard/basic multi-device recovery, but still
requires its externally authenticated test account and must be run separately when
those credentials are available.

Before production, provision/review isolated environment keys and verify labs tokens
fail in production. Exercise real camera/Strict-cookie navigation on phones,
named-account reuse, manual QR expiry/regeneration, completion after original expiry,
multiple recipients, existing results, revocation/retry, and logout/account switching
in labs. Do not capture live QR screenshots or JWTs in logs. The PR 04 verified-email
import/backfill review and PR 05 between-competitions cutover remain mandatory.
