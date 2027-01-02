# Authentication rollout

**Current cutover: PR 11.** Earlier PR sections describe historical deployment
steps. PR 08 below supersedes the Cognito bridge/callback and optional SMTP setup;
neither is part of the current application. Keep the manual verified-email import
and exact-membership review as mandatory operational gates.

Current admin UI refinements supersede the manual QR controls described in the
historical sections below. The admin no longer offers manual dynamic registration,
and `POST /api/competitions/{id}/registration` has been removed. The kiosk SSE
endpoint and recipient exchange/completion endpoints remain available. Recovery
now has a separate three-step "Restore access" page: review the shared scorecard
preview with neutral identity-verification guidance, have the competitor scan the
automatically generated QR, then see access restored automatically. Tapping a valid
QR copies its link; tapping an expired, grayscale QR generates another. There are
no Copy as link or Done buttons. `COMPETITOR_ACCESS_UPDATED` carries only the
competitor ID and a granted/revoked flag, never emails or identity IDs. It refreshes
the authenticated association list and advances the recovery flow after a grant.

Admin requests use `/admin/api` and a host-only `__Secure-admin-session` cookie
with `Path=/admin`, `Secure`, `HttpOnly` and `SameSite=Strict`. Its email challenge
context has the same path and a separate cookie name. Scorecard/kiosk requests
remain under `/api` with `__Host-session` at `/`. The backend selects the cookie
scope at the mount, never by cookie ordering or a client-supplied header. Login,
logout and renewal affect only that scope. Existing root sessions are not copied
to admin: organizers must sign in once to establish the isolated admin cookie.
Anonymous scorecards no longer block admin sign-in or require device reset.
Admin sign-in is contained in a Web Awesome card without breadcrumbs.
Verification-code entry uses a heading, recipient, six square code boxes and a full-width
Continue action. Back returns to the retained email or username, and Send new code
observes the resend countdown. Delivery uses neither a callout nor a toast.
Cookie paths separate sessions, not same-origin JavaScript security boundaries;
exact-origin request checks and authorization still apply to both API mounts.

All printed tickets, including used tickets, open the same light-mode preview in
a light-dismissible dialog. The paper scales to fit narrow dialog bodies while
the surrounding dialog retains the chosen theme. Printed instructions use the
registration code and a handwritten horizontal "Scan me!" hint on the bottom row.
Ticket width, typography and 80-pixel QR match the pre-authentication-stack layout. Branded QR
codes reserve only a 14% center square around a 12% logo.

All app views use the shared `AppHeader`, including sign-in, pairing and scoreboard.
Kiosk views have no breadcrumbs. Fullscreen presents only the kiosk content,
excluding the top-level header; leaving fullscreen restores the normal header.
`Logo`/`FullLogo` has named small, medium, large and extra-large sizes; headers use
medium. Page headings and breadcrumbs follow the admin layout. The device action
in the scorecard header lets anonymous identities open
the reset page with the shared `ScorecardPreview` list, while verified accounts
use a simple sign-out confirmation dialog. Reset and Cancel stack at full width.
Reset first becomes "Press again to confirm" and only the second press resets the
device; cancelling leaves access unchanged. There is no checkbox, PIN or confirmation dialog. Device reset is not a
scorecard setting. Registration and recovery identify verified accounts with a
neutral "Linking registration to" callout. Recipient recovery shows the shared
scorecard preview without navigating to it before explicit confirmation, without
an additional confirmation callout.

Splash screens cover the full viewport, including the header. Scorecard settings
and share actions live in the top bar; the compact content header shows the
competitor name and category, with height measured to accommodate wrapped text.
Scorecard previews give the name/category row extra line height. Reset has no
"Reset this device?" heading. Invalid-ticket code entry reports only that the
ticket is invalid or already claimed.

Scorecard home always has a Scorecards heading and an explicit empty state, with
the admin link near the bottom. Account sign-out/reset actions are omitted from
actual scorecards, but remain available on home and profile pages. Sign-in cards
have no shadow. Kiosk setup frames only the code, leaving its label outside.

Printed and rotating-QR registration share the same page and form. Known existing
registrations show a callout instead of the form, including explicit
`already_registered` API conflicts. Uncertain submission failures use a toast.
Invalid printed codes show a callout beside the code entry without leaving it.

Kiosk setup flows from the top and shows the shared header, framed pairing code and neutral admin setup
instructions, without a progress indicator. Fullscreen and Close kiosk controls sit together below the QR.
The page fits the viewport without vertical scrolling, shrinking the QR to the
available height on short/landscape screens. Close-kiosk copy is plain dialog text.
Any session can pair, including verified accounts and sessions with scorecards.
Pairing issuance allows consecutive codes within a 60-code hourly IP budget.
Closing a kiosk revokes its registration-granter access and clears pairing state,
not the session or personal scorecard access. Organizer approval can re-pair it.

Implementation follows `ClimbLive-Auth-Plan.md` in eleven dependent PRs, rooted in
`origin/master` at `56fa1e69a`.

Master's migration 53 stores point deductions as integer tenths. Auth migrations
now occupy versions 54–60. If any earlier auth revision was applied, including
versions 54–60 that created separate user/identity mapping tables, reconcile that
database's schema and Goose history before deploying this revision. Do not replay
edited migrations or assume equal version numbers imply compatible schemas.

## Confirmed decisions

- Keep focused automated coverage for security and business logic. Retain the
  shared schema-parity test in `backend/database/migrations_test.go` as the sole
  exception to the prohibition on migration/database integration tests.
- Genuinely new verified email identities receive a new default organizer. Existing
  organizer or administrator access is never inferred from email verification.
- Named-account sessions have a seven-day sliding lifetime. Anonymous sessions retain the
  planned 365-day sliding lifetime.
- Limit registered competitors to 500 per competition, shared by printed and dynamic
  registration. Unused printed tickets do not reserve places; a valid printed ticket
  can encounter a full competition without being consumed. The separate 500-ticket
  creation limit remains unchanged.
- Deploy PR 05 between competitions. Removing legacy code authentication invalidates
  old scorecard credentials, and organizer-assisted recovery becomes available in
  PR 06. Do not deploy that cutover during an active competition.

## Required configuration at final cutover

In each GitHub environment, `test` and `production`, provision:

| Kind | Names | Values |
| --- | --- | --- |
| Environment variables | `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM` | Provider hostname, `465` (implicit TLS) or `587` (required STARTTLS), and a verified bare sender mailbox. |
| Environment secrets | `SMTP_USERNAME`, `SMTP_PASSWORD` | Provider SMTP credentials. |
| Environment secrets | `GRANT_SIGNING_KEY`, `OTP_HASH_KEY` | Independently generated, standard-base64-encoded random 32-byte values. Use different keys for each purpose and environment. |

The workflows already supply `APP_ORIGIN`: `https://labs.climblive.app` for test
deployment and `https://climblive.app` for production. A direct API deployment must
set the exact browser-facing origin itself. Existing database, TLS and deployment
settings still apply. The deploy action installs the runtime values in root-only
`/etc/climblive-runtime.env`; do not commit secrets. No lifetime/rotation settings or
Cognito frontend configuration are needed in the completed stack.

Here, **labs** means the existing test website, not a new service. **Real-device
rollout gates** mean manual smoke checks with an actual kiosk/iPad and separate
phones: camera scanning, pairing, restart, expiry, revocation and gym-network
reconnection. Automated browser tests do not establish that these checks passed.
The verified-email import and exact-role review below are also required before
cutover; environment variables alone do not migrate existing accounts.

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

PR 04 retains this boundary for cookie authentication: sessions and current role
associations are resolved server-side, without loading the target hierarchy again.
Deleting an organizer invitation uses the persisted invitation's organizer scope,
not an organizer ID supplied separately by the request.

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

## PR 04: coordinated admin session cutover

Deploy the backend and admin assets together. Migration 57 adds persistent sessions;
it does not import email addresses or grant roles. Finish the manual verified-email
import and review the automatically converted role memberships **before** cutover in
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

First-party roles are authoritative on every protected request. Identity UUIDs
identify account profiles, competition creators and organizer members. User IDs and
user API paths are removed; retained usernames are login aliases only. Admin flags,
organizer lists and competition lists resolve from the identity role tables. Organizer creation
and invitation acceptance assign verified first-party roles transactionally. The
one-time conversion is not ongoing synchronization; removed roles stay removed.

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
is accepted for local maintenance. The containerized E2E runner uses HTTPS with
a disposable certificate instead. This is not a production HTTP deployment option. `NO_TLS=true`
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
scorecard, and admin assets together. Migration 58 removes the obsolete competitor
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
  blocks sign-in until the anonymous device is explicitly reset; it does not transfer roles.

Competition transfer snapshots the competitor associations while holding the same
competition lock as claims, then restores them transactionally with the tickets and
competitors. Intentional competitor deletion cascades its associations; session
reset/logout never deletes participation data.

### Verification and tooling

Unit tests cover first-party competitor scoping, anonymous/named session reuse,
claimed-ticket rejection, rollback, and competition-transfer orchestration using
mock repositories. Browser tests cover both scorecard variants. The shared
schema-parity migration test is retained; no feature-specific database or migration
integration tests are added.
Offline browser tests also exercise external-site navigation followed by same-origin
cookie resolution, named-account display, reset, and no creation from public loads.
These are local Chromium checks, not real-camera/device or production/labs validation.

The simulator now consumes **unused tickets only** and establishes an independent
anonymous session per runner. It retains cookies only in memory for that run; reruns
need new unused tickets. Its exported `appOrigin` must exactly match `APP_ORIGIN`.
Maintenance clients explicitly send Origin and forward cookies, including local HTTP
transport; browser cookie security is unchanged. No tests are added to the simulator.

Before production, verify the existing email import/access-review gate and actual cookie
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
`/etc/climblive-runtime.env` environment file loaded by systemd, not command arguments
or deployment output. Local API runs
also require their own development key. Startup fails closed if the key is absent
or malformed. Do not copy the deterministic keys used in automated fixtures.

The JWT issuer is the validated exact `APP_ORIGIN`: production expects
`https://climblive.app`, labs expects `https://labs.climblive.app`. Both issuer and
the isolated signature key must match. Only EdDSA signatures are accepted. Original
role grants require `climblive-grant` audience and `climblive-grant+jwt` header type;
completion tokens require `climblive-completion` and `climblive-completion+jwt`.
Both require the role operation discriminator, positive competitor ID and expiration.
Recovery always assigns the Competitor role; it is not selected by the token.
New grants and completions omit `jti`, `issued_by`, `role` and `iat`. There is no
per-issuance uniqueness or issuer attribution; identical same-second issuances for
the same target/session may yield identical tokens. Expiry is required and checked
without an issuance timestamp. Previously issued ordinary JWTs remain accepted
until expiry, including recovery's legacy `role: competitor` claim; other roles
are rejected. There is no schema or migration change.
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
| `POST /competitors/{id}/recovery` | Loads the competitor and authorizes ManageCompetition against its trusted persisted scope, then issues a reusable recovery grant. |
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

QR links carry ordinary JWTs, with no custom compression or decompression. Old
`z.` links are unsupported after the frontend update; request a fresh QR code.
Original recovery grants expire within two minutes (registration within 30 seconds).
Deploy the backend before or together with the frontend; older backend revisions
require the removed claims and cannot verify newly simplified tokens. Refresh old
clients during rollout, including recipient pages that were already open.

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

Focused JWT, business-logic, race, and offline
browser tests cover original reuse across devices, independent expiry, wrong token
kind/issuer/audience/signature/role/claims, session binding, explicit confirmation,
idempotency, conflicting associations, issuer-role revocation, recipient
logout/account switch, and the outstanding-token policy after association revocation.
The live browser suite includes standard/basic multi-device recovery using a
fictional seeded first-party session; it requires no external test account.

Before production, provision/review isolated environment keys and verify labs tokens
fail in production. Exercise real camera/Strict-cookie navigation on phones,
named-account reuse, manual QR expiry/regeneration, completion after original expiry,
multiple recipients, existing results, revocation/retry, and logout/account switching
in labs. Do not capture live QR screenshots or JWTs in logs. The PR 04 verified-email
email import/access review and PR 05 between-competitions cutover remain mandatory.

## PR 07: SMTP delivery infrastructure

This is an additive delivery layer only. Cognito sign-in, opaque sessions, scorecards,
recovery, and permissions are unchanged. There are no email challenge records, OTP
issuance/verification endpoints, or login UI changes until PR 08. Code generation,
keyed hashing, ten-minute expiry enforcement, attempt limits, browser binding, and
rate limiting also belong to PR 08; the template's ten-minute wording is not an
authentication implementation. No token lifetimes become runtime configuration.

### Provider and runtime configuration

`emaildelivery.Provider` has one context-first `SendCode` operation. The SMTP adapter
and concurrency-safe, in-memory `fakeemail.Provider` implement it separately. The
fake is for automated tests only, exposes snapshot deliveries to assertions, and
never sends mail or logs codes. The SMTP adapter renders a six-ASCII-digit code in
both plain text and HTML, as a `multipart/alternative` message. It rejects malformed
codes, multiple mailboxes, display-name inputs, and control/header injection before
opening a connection. Local-part case is preserved; domain case is normalized.

Set these five environment variables together:

| Setting | Meaning |
| --- | --- |
| `SMTP_HOST` | Provider DNS hostname matching its TLS certificate (not a URL or `host:port`). |
| `SMTP_PORT` | `465` for implicit TLS, or `587` for mandatory STARTTLS. No other ports or plaintext mode. |
| `SMTP_USERNAME` | Provider's SMTP authentication username. |
| `SMTP_PASSWORD` | Provider's SMTP authentication password. |
| `SMTP_FROM` | Provider-verified bare sender mailbox, e.g. `signin@example.test`. No display name or mailbox list. |

In PR 07 only, leaving **all five empty** keeps SMTP disabled and existing login
working. Partial settings or unsupported ports fail both deployment validation and
API startup; other malformed settings fail startup. Startup validates configuration
without connecting to the provider, so
the "configured" log does not prove credentials or deliverability. PR 08 must wire
the configured provider into authentication and require it before enabling OTP.
`NO_TLS=true` affects only the local HTTP server; it never weakens SMTP transport.

TLS 1.2 or newer and certificate-chain/hostname validation against the system trust
store are mandatory. Port 587 refuses to continue when STARTTLS is absent or fails;
authentication and mail commands are issued only after TLS succeeds. Providers must
advertise SASL `PLAIN` over TLS; there is no unauthenticated or insecure fallback.
Each delivery has a fixed 15-second total network budget (including DNS, connection,
TLS, SMTP commands, and acceptance), shortened by any caller deadline. Cancellation
closes the connection even while waiting for a greeting or command response.

Application errors and structured logs expose only fixed delivery stages, never
credentials, recipient addresses, codes, message bodies, or untrusted relay error
text. Do not enable SMTP wire/debug logging, process-environment dumps, tracing of
message payloads, or shell tracing. Provider-side mail logs still contain personal
data and must have restricted access/retention. Relay acceptance is not proof of
inbox delivery. A disconnect after DATA can have an ambiguous outcome; this adapter
does not retry automatically. A failure to QUIT after acceptance is not reported as
a failed delivery. PR 08 must define resend behavior without blindly retrying sends.

### Deployment and operations

In **each** GitHub environment (`test` and `production`), configure environment
variables `SMTP_HOST`, `SMTP_PORT`, and `SMTP_FROM`, and environment secrets
`SMTP_USERNAME` and `SMTP_PASSWORD`. Use environment-isolated provider credentials
and senders where possible; keep labs from sending mail to uncontrolled recipients.
No credentials are bundled in the Debian package, checked into the repository, or
needed for offline tests. No AWS SES SDK is used; SES SMTP or another compatible
authenticated SMTP provider can be selected operationally.

Both deployment workflows pass settings as action environment values, not shell
source. The action validates the complete configuration and serializes a systemd
EnvironmentFile with quoting for spaces, quotes, backslashes, dollar signs, and
backticks; control characters are rejected. The database password, grant key, and
APP_ORIGIN now travel through the same safe path, replacing secret interpolation in
remote `sed` commands. Values go through a temporary runner file (0600), SSH stdin,
and an atomic root-owned temporary-file rename to `/etc/climblive-runtime.env`
(0600). Nothing is echoed to deployment output or placed in remote command arguments.
The runner temporary file is removed on exit. systemd reads this file before
starting the unprivileged process; EnvironmentFile values override packaged defaults.
The service already permits outbound IPv4/IPv6 connections; retain a current system
CA bundle and permit provider DNS and outbound TCP 465/587 in the host firewall.

The new runtime file supersedes the PR 06 grant-only file. The deployment action
creates it **before** package installation/restart and includes the existing grant
key. Manual upgrades must do the equivalent, not merely install the package. Keep
the old `/etc/climblive-grants.env` root-only for application rollback if necessary;
it remains an optional file read first for upgrade compatibility, with the new
runtime file taking precedence. Rollback to PR 06 requires the
old grant file and its original environment-specific key. On subsequent deploys,
keep all settings provisioned in the GitHub environment: absent SMTP inputs disable
SMTP, they do not preserve values from a previous deployment.

Before enabling email authentication in labs, an operator must:

1. Select the SMTP provider, verify the sender/domain, configure SPF/DKIM and DMARC,
   and confirm any sandbox restrictions, quotas, bounce handling, and credential
   rotation procedure. Do not weaken TLS to accommodate an incompatible provider.
2. Provision the five settings, inspect file ownership/mode without printing values,
   verify successful service startup without secret-bearing diagnostics, and confirm
   that the provider hostname resolves and secure SMTP egress is allowed.
3. Perform an explicitly authorized delivery to a controlled labs mailbox using the
   adapter once credentials are available. Confirm TLS/certificate verification,
   authentication, envelope/header sender, both template alternatives, leading-zero
   codes, spam placement, sender authentication results, and mobile readability.
4. Confirm failure behavior for rejected credentials and unreachable delivery without
   exposing provider responses or codes in logs. Review delivery monitoring, quotas,
   and alerting before PR 08 goes live. Do not add a public test-send endpoint.
5. Independently review production configuration and repeat the controlled delivery
   gate before production OTP cutover; retain the earlier identity-import, origin,
   cookie, recovery, and between-competitions deployment gates.

Automated coverage uses local TLS SMTP fixtures, synthetic certificates/credentials,
and the fake provider. It verifies both transport modes, TLS trust/hostname rejection,
no downgrade or unauthenticated send, cancellation, MIME templates, injection denial,
sanitized logs/errors, concurrent fake capture, and safe deployment serialization.
No live credentials were available and no real email, labs, or production access was
used to verify this layer. Live deliverability and operational provisioning remain
explicit gates, not completed checks.

## PR 08: passwordless email sign-in

Deploy API and admin assets together after migration 59. Only `/admin` exposes email
sign-in, with email → six-digit code and no separate sign-up screen. Standard/basic
scorecards remain anonymous-capable and never offer email authentication. Public
loads and GETs still create no identities, sessions, challenges, or roles.

### Configuration and secrets

All five PR 07 SMTP settings are now **required** at deployment and API startup.
There is no production fake-mail provider, test code, login bypass, plaintext SMTP,
or relaxed certificate/cookie policy. Provision a new `OTP_HASH_KEY` environment
secret in **each** GitHub environment, independently generated from 32 random bytes
and standard-base64 encoded. Generate it offline, for example with
`openssl rand -base64 32`, into an approved secret store, not terminal captures,
version control, or support logs. Never reuse the grant key, session secrets, SMTP
password, or another environment's key. Deployment/startup reject a missing or
malformed key and reuse of the configured grant seed as the OTP key.

The deployment action passes the OTP key through the same quoted, root-only 0600
runtime EnvironmentFile mechanism as SMTP and `GRANT_SIGNING_KEY`; it is never a
command-line argument or package default. All instances in one environment must use
the same key and shared MySQL database. Changing the OTP key invalidates outstanding
codes and resets the pseudonymous rate-key namespace; sessions/roles are unaffected.
Do not rotate it routinely to clear rate limits. Coordinate a rotation with an OTP
issuance pause of at least one hour, and retain prior deployment secrets only under
the operational rollback policy. No runtime duration or limit knobs are introduced.

Local runs require their own SMTP credentials and OTP/grant keys, the exact
`APP_ORIGIN`, and the existing same-origin Vite `/api` proxy. There is no OAuth
callback registration. Use HTTPS for cross-browser Secure-cookie behavior; the
documented Chromium localhost exception does not change application cookie settings.
Without an authorized local mail provider, use the offline browser suite or Go fake
delivery fixtures instead of weakening TLS or sending real mail.

### API, binding, limits, and delivery

Paths are relative to `/api`; every POST requires the exact `APP_ORIGIN` and the
existing same-origin request checks. Authorization headers are not accepted.

| Endpoint | Behavior |
| --- | --- |
| `POST /auth/email/code` | `{email}` accepts an email or existing username; returns `{id, email, expiresAt, resendAt}` echoing only the submitted identifier, never the username's stored email address. |
| `POST /auth/email/verify` | `{email, id, code}` plus initiating context cookie → fresh opaque session; atomically consumes the code and replaces the previous session. |
| `GET /auth/identity` | Resolves the active session without creating one. |
| `POST /auth/logout` | Revokes the active session and clears its host-only cookie. No external redirect or provider refresh. |

Normalization trims surrounding whitespace and lowercases the domain **only**.
Local-part case, tags, and dots remain distinct, matching the authoritative import.
Addresses and challenge existence are never used to disclose account membership.
An exact, case-sensitive legacy username is resolved directly on `identity` before
email parsing, including usernames that themselves resemble email addresses. Codes
are sent only to that identity's imported verified email. Its username and email
share the same delivery/verification budgets, so an alias cannot bypass limits.
New users sign in by email and receive no username; existing usernames have no
scheduled retirement and no API lets users create or change them.

Unknown usernames and usernames without an imported email receive the same opaque
challenge response but no email. Such challenges can never authenticate or create
an account. Their pseudonymous alias budgets and the actual client-IP limits still
apply. The confirmation UI does not disclose whether a username exists or reveal
the corresponding address. Both request and verification accept the same identifier.

Codes use unbiased cryptographic random generation, including leading zeroes.
Only a domain-separated HMAC-SHA256 of challenge ID, normalized email, and code is
stored; no plaintext or unkeyed low-entropy code hash is persisted. Each challenge
has a fixed ten-minute expiry and allows at most **five failed attempts**. Exact
expiry is invalid. Wrong/missing context, wrong/malformed code, expiry, consumption,
and replay return the same `401 invalid_code` response. Failures are committed;
database errors roll back rather than consuming a valid code or partially onboarding.

Issuance sets `__Host-email-context`: 32 random bytes, Secure, HttpOnly, host-only,
SameSite=Strict, Path=/, ten-minute cookie lifetime. Only its SHA-256 hash is stored.
Verification needs this cookie, not just a copied email/code/challenge ID. It is not
a login credential. Successful verification clears it. Resending reuses a valid
browser context, creates an independent challenge, and never extends an earlier
challenge's expiry or resets its attempts. Earlier codes remain valid only within
their original lifetime/context/attempt limits. Reload loses the transient UI
challenge; request another code after the resend delay. Codes/challenge IDs are
sent only in POST JSON, never URLs, query keys, localStorage, or logs. Disable
request-body logging, SMTP debug logs, session replay, and credential captures.

Persistent limits are shared across API instances and process restarts. Windows
last one hour from the first request after the previous window expires:

| Operation | Per normalized email | Per actual client IP |
| --- | --- | --- |
| Issuance | 5/hour, minimum 60 seconds between sends | 30/hour, minimum 1 second between sends |
| Verification (including failures/replays) | 25/hour | 100/hour |

Limits return `429 rate_limited` and `Retry-After: 60`; an hourly exhausted budget
may require a longer wait. Issuance/verification counters are independent. HMAC
rate keys use separate email/IP domains, without persisting raw IP addresses.
IPv4-mapped IPv6 addresses are canonicalized. Rate locks are acquired email then IP,
before challenge consumption and identity/session writes; all relevant mutations share the
transaction. The email lock also serializes first-time onboarding across independent
challenges. Database uniqueness remains a second guard against duplicate identities
or identity references. Challenge rows are locked for atomic one-time consumption.

The IP is the socket peer (`RemoteAddr`), **never** `Forwarded`, `X-Forwarded-For`,
or similar user-controlled headers. Current deployment terminates connections in the
API. If a proxy is introduced, preserve peer addressing at a trusted transport
boundary or design/review explicit trusted-proxy handling separately; do not simply
start trusting forwarded headers. A shared proxy/NAT can conservatively share a
budget; forwarded headers cannot bypass it.

Delivery happens once after the issuance transaction commits, outside its locks.
SMTP failure returns generic `503 delivery_unavailable`; the issuance budget is
retained and delivery is not automatically retried. A challenge whose response is
lost or delivery fails is not returned for use. A relay may have accepted a message
before an ambiguous disconnect: wait at least the resend interval and request again.
This never authenticates the browser or consumes/extends an earlier challenge.

Expired/consumed challenges can be purged after a conservative retention period,
for example one day. Old rate rows can be removed only when `window_start` and
`last_issued_at` are both more than one day old. Never clear current windows to
work around delivery problems. Use small maintenance batches to avoid contention.

### Atomic onboarding and compatibility

An existing **verified-email identity** signs in with its permanent ID and exact
current first-party organizer, competitor, and admin roles. Login creates no extra
organizer or role for it, even if it currently has no organizer. Revoked roles stay
revoked; the one-time account conversion is not ongoing role synchronization.

A genuinely new verified email creates, in one transaction, its own identity with a
permanent UUID, a default **My organizer**, and precisely one
Organizer association scoped to that new organizer. Session creation, replacement
revocation, and OTP consumption commit with onboarding. Concurrent verification
cannot create duplicate accounts/organizers, use the same code twice, or commit a
partial account. Independent valid challenges for the same email may each create
sessions, but resolve the same identity and organizer.

New records have a null `username`; no audit user or mapping record is created.
Current account/member display uses verified email. Existing usernames and
competition attribution remain on the same identity; creator references and
account/member API paths now use identity UUIDs.

An existing username without an imported verified email cannot receive or verify a
code, even if the username resembles an email. Complete the authoritative import
and exact role review before enabling OTP
to avoid stranding those users or creating conflicting identities. Resolve import
conflicts manually; do not merge identities or manufacture verified addresses.

Anonymous identities are never upgraded, merged, or granted the named identity's
roles. The admin blocks sign-in while an anonymous session exists and offers an
explicit, confirmed device reset. Cancel keeps that session. Six-digit code entry
submits automatically, with `autocomplete="one-time-code"` for supported clients.
Success always creates a new session ID/secret, revokes the replaced session in the
same transaction, and invalidates its outstanding completion tokens. Existing
competitors, results, old associations, and other devices' sessions are untouched.
Named-account switching shows the current verified email and can be canceled.
Sign-in emails include one top-level `OTP-Token` header with the six-digit code and
the canonical, configured `APP_ORIGIN`, following `draft-goto-otp-token-01`.
This remains an emerging draft; mail-client autofill support is not guaranteed.
Remote organizer invitation acceptance still requires a verified-email identity and
assigns only the explicitly invited organizer through the centralized role assigner.

### Removal, verification, and rollout gates

The application no longer contains `/auth/cognito`, provider JWT/JWKS/key fetching,
OAuth callback/PKCE/token refresh/logout integrations, or frontend provider config.
Startup performs no identity-provider network calls. JWT libraries remain only for
the existing temporary recovery grants/completions, not authentication. Historical
database migrations are retained; runtime identity mapping tables are not. No AWS resources
are changed or decommissioned by this PR; cloud shutdown remains a separate approved
operational task after verification and rollback review.

Migration 59 is additive and its Down removes only challenge/rate data. Prefer
rolling forward on login failures: reverting to PR 07 cannot authenticate newly
created email-only accounts through Cognito. Retained active sessions and identity
references do not manufacture provider accounts. Assess those users and provisioned
secrets explicitly before any coordinated application rollback.

Focused unit/security tests cover context binding, expiry one
nanosecond past the boundary, five failures, resend/email/IP budgets, spoofed headers,
atomic consume/replay, onboarding, exact imported roles, legacy username
login, long emails, anonymous switching without merge, completion
invalidation and invitations. Offline browser fixtures cover
email/code entry, leading zeroes, resend countdown, failures, anonymous-loss warnings,
named account switching, cookie-only requests, logout, and obsolete-token rejection.
The container browser suite seeds opaque sessions directly into its **disposable**
database and needs no external login credentials. It does not validate SMTP delivery;
SMTP transport tests use the PR 07 local TLS fixtures. No production auth bypass is
added. The container API uses a fresh one-day HTTPS certificate: seed clients trust
that exact fixture certificate and the browser/health harness explicitly accepts
its self-signed certificate. Application Secure cookies and SMTP TLS verification
are unchanged. Website screenshot fixtures remain fictional and require no login.

Before labs/production cutover, operators must verify isolated SMTP/OTP/grant secrets,
real controlled-mail delivery (including leading zeroes), exact imported organizer
and admin memberships, cookie/origin isolation, browser restart/renewal, wrong-context
and old-session rejection, recovery/invitations, and phone email-code autofill in the
initiating browser. Live provider, imported-account, labs/production, real-device and
camera tests remain **pending** until explicitly authorized credentials/devices are
available. Keep the PR 05 between-competitions deployment constraint. The eleven
dependent PRs are linked in GitHub's native stack.

## PR 09: manual dynamic registration

Deploy API, admin, standard scorecard and basic scorecard assets together. No schema
migration, new runtime setting, token table or reservation is introduced. Existing
ticket URLs, manual eight-digit registration, results, email imports and sessions
are preserved. This layer has no device pairing, delegated role or rotating/SSE QR.

### Typed credentials and authorization

The existing isolated Ed25519 signing key and exact `APP_ORIGIN` issuer also sign
registration grants. Registration is a distinct typed operation, **not** a role
grant for a competitor that does not exist yet. Its JWT discriminator is
`type: registration` and scope is a required nonzero competition UUID. Role and
resource-ID claims are prohibited, including empty/null claims. Role JWTs conversely
prohibit competition scope. Original grants have the existing grant audience/header
type and no session claim; completions have the completion audience/header type and
a required internal SessionID. Only EdDSA is accepted; production/labs keys and
issuers must remain isolated. Role recovery keeps its two-/five-minute lifetimes.

Registration originals last **30 seconds** and are reusable by multiple recipients.
Each valid exchange signs an independent **15-minute** fixed-expiry completion,
copying only the authorized competition and binding the recipient's
internal session ID, never the cookie secret. A completion cannot be exchanged or
accepted by recovery or ordinary session authentication. Durations remain constants.

Issuance loads the trusted competition record and authorizes `GrantRegistration`
against its typed scope (organizers/admin only at this stage). Exchange and completion
do not look up issuer roles. Revoking the issuer stops new issuance, but previously
issued originals and completions keep their expiry windows. Recipient logout, reset,
account switching, session expiry or revocation invalidates the bound completion.

### API and presentation

Paths below are relative to `/api`; existing exact-origin checks still apply.

| Endpoint | Behavior |
| --- | --- |
| `POST /competitions/{id}/registration` | Authorizes issuance and returns an attributed reusable registration JWT. |
| `POST /registration/exchange` | `{token}` with an original registration JWT; resolves/reuses the current cookie identity/session or lazily creates anonymous access, returning competition/account details and a completion. No competitor is created. |
| `POST /registration/complete` | `{token, registration: {name, categoryId, withdrawnFromFinals}}`; explicit form submission atomically creates the competitor and its identity association, with no ticket allocation, creation, claim or write. |

The admin competition's tickets section manually generates the dynamic QR, hides it
after expiry and allows explicit regeneration. Several recipients can scan it. Closing
or regenerating does not invalidate already-issued credentials, and exchange reserves
no capacity. Recipients open `/register#grant=...` or `/failsafe/register#grant=...`.
Fragments are captured and removed before telemetry, including same-document scans.
Credentials are sent only in POST JSON, kept in transient memory and excluded from
URLs sent to servers, query keys, persistent storage, referrers and request telemetry.
Navigation breadcrumbs for these routes are suppressed. Keep body logging, session
replay and credential-bearing diagnostic captures disabled. Responses remain no-store.

A same-origin identity request resolves the Strict cookie after external navigation,
before exchange. Named accounts are displayed and never replaced with anonymous
identities. Both scorecard variants reuse their printed-registration form; the
recipient explicitly submits then opens the resulting scorecard. Cancel or reload
discards the completion and requires rescanning a still-valid QR or obtaining a new
one. Public GETs and link previews do not create identities, competitors or access.

### Shared transactional participation limit

Printed claims and dynamic completion take the **same competition lock** before
reading the registered count and creating participation. Count is exactly the
existing `RegisteredCompetitors` definition (`entered IS NOT NULL`), regardless of
ticket existence, identity count, disqualification or scrubbing. Legacy empty rows
and unused tickets do not count. The hardcoded shared limit is **500 registered
competitors**, independently of the unchanged limit of 500 issued tickets.

**Accepted consequence:** unused printed tickets are not guaranteed capacity. A full
competition returns `409 {"code":"competition_full"}` with clear registration UI
guidance. Full/failed claims leave the ticket unused and create no orphan competitor
or association. Deleting participation can free capacity; removing an association
does not. Printed and dynamic registration share category ownership, name validation,
archival/end-time rules, retention, competitor creation and role-assignment logic.

The completion transaction locks and rechecks the recipient session after waiting
for the competition lock, then checks current form/category/time/capacity rules.
Session and completion expiry are checked again before commit after creation/role
writes. The unique identity/competition association prevents concurrent duplicates.
Repeated registration returns a conflict rather than creating another participant;
there is no per-token consumption, grant redemption, reservation or replay table.

### Verification and remaining gates

Focused JWT/use-case coverage verifies multi-recipient originals,
independent expiry, incompatible operation/scope/audience/issuer, no completion
re-exchange, current-session binding/revocation/switching, expiry after lock waits,
issuer-role revocation policy, retries, no dynamic ticket writes,
shared printed/dynamic capacity checks and failed-claim rollback. Offline browser
coverage exercises both scorecard variants, external Strict-cookie navigation,
named-account display, explicit forms, transient credentials and manual QR expiry.
The container-backed browser suite additionally exchanges one real registration
JWT on independent standard/basic devices and reopens the resulting scorecards.

Live phones/cameras, actual gym networks, provider delivery, imported-account scope
review and labs/production isolation remain **pending** operational gates. Do not
capture live QR/JWT credentials in screenshots or logs. Earlier isolated-secret,
verified-email import, exact-membership review and between-competitions cutover
requirements still apply. This draft targets PR 08 in the native GitHub stack.

## PR 10: session-bound registration devices

The admin Registrations page groups Kiosks, Printed tickets and Dynamic registration
under one shared capacity indicator. Pairing is explicit through Add kiosk, with
warnings within five minutes of the final category cutoff and after registration
or kiosk access ends. Kiosk access expiry still includes the configured grace period;
the warning does not extend registration. The legacy `/devices` admin route remains
an alias for the consolidated page. Recovery lives under competitor Access, with an
always-visible association table. Recovery/manual registration dialogs offer copy
links and remaining-lifetime indicators, without changing token lifetimes or APIs.

Deploy API, admin and scorecard assets together after additive migration 60. This
layer adds device pairing and scoped RegistrationGranter associations; it does not
add SSE, automatic QR rotation, configurable durations, grant/reservation/redemption
records, judge roles or passkeys. The existing manual registration QR component is
shared by the organizer and the paired-device page. PR 11 remains separate.

### Dedicated browser and approval

Open `/kiosk` on the unattended device. Identity resolution and
`GET /devices/pairing` never create an identity, session, pairing code or access.
After those checks, the page automatically requests a pairing code only for a
fresh or dedicated pairing browser. The setup POST creates a new anonymous
identity and independent persistent opaque session, and stores the pairing against
that internal SessionID in the same transaction. The cookie has the unchanged
365-day sliding anonymous policy and is never returned to the approving organizer.

An active personal browser is rejected, including a named account or an anonymous
browser without its own dedicated pairing record, even if it has no scorecards.
Nothing is logged out or silently converted. Use a separate device/browser profile.
The kiosk has no reset action; personal access is left untouched. Never sign in to a
personal organizer account on the kiosk. A separate tab shares cookies and is not a
separate device/session. Login does not merge or copy anonymous roles.

Codes contain eight unbiased cryptographically random characters, excluding
ambiguous `0`, `1`, `I`, `L` and `O`. They have a fixed **five-minute** expiry and
are stored only as domain-separated HMACs using the existing isolated OTP hash key.
They identify a request, not a credential for recovering any cookie or session.
Send codes only in POST JSON, never URLs, logs, query keys, telemetry or persistent
frontend storage. The raw code is shown only in the setup response and transient
page state. Reloading a pending page loses its displayed code; creating a replacement
after the resend delay invalidates the previous code, rather than extending it.

On the organizer's own authenticated phone, choose a competition and open its
**Tickets → Manage registration kiosks** page. Enter the kiosk code and device
name and explicitly approve. The server loads and locks the competition, authorizes
`ManageCompetition` against that persisted typed scope, locks the pairing, then
locks/rechecks the initiating and approving sessions. The recipient must still be
anonymous, dedicated and free of personal competitor/organizer/admin associations.
Current locking reads prevent a personal association committed during a session-lock
wait from being missed. Revoked/expired/switched sessions and expired/consumed codes
cannot approve. Scope, SessionID and delegated role are not caller-selected inputs.

Binding the competition-scoped **RegistrationGranter** role, naming the device and
consuming the code commit atomically. Concurrent approvals, including approvals
for different competitions, cannot bind the same request twice. Approval returns
no kiosk session, secret or cookie. Status is selected exclusively by the current
authenticated SessionID, not by a code or caller-supplied device/session ID.

### API and persistent limits

Paths below are relative to `/api`; existing exact-Origin/CSRF, no-store responses,
host-only Secure/HttpOnly cookies and rejection of Authorization headers remain in
force. Do not enable body logging, session replay or credential-bearing captures.

| Endpoint | Behavior |
| --- | --- |
| `POST /devices/pairing` | Explicit fresh setup or pending dedicated-session code replacement; never replaces an active personal session. |
| `GET /devices/pairing` | Current initiating session's pending expiry or paired device; never returns the code or session credential. |
| `POST /competitions/{id}/devices` | `{code, name}`; management-authorized approval for the loaded competition only. |
| `GET /competitions/{id}/devices` | Management-authorized listing, including names, effective expiry, active and revoked state. |
| `PATCH /competitions/{id}/devices/{identityId}` | `{name}`; names an existing association in the loaded competition only. |
| `DELETE /competitions/{id}/devices/{identityId}` | Idempotent remote role revocation of that competition's paired device. |

Limits use transactional, persistent MySQL counters in the existing
`email_auth_limit` infrastructure, with independent pairing-specific HMAC namespaces;
pairing never spends or resets an email sign-in budget. Setup/replacement allows
**10 per actual client IP per hour**, at least **60 seconds apart**. Approval,
including invalid guesses and consumed/expired-code replays, allows **10 per
authenticated approving identity per hour** and **60 per actual IP per hour**.
Identity limits persist across logout/login, API instances and process restarts.
An invalid guess commits its counters without granting access. Rate locks precede
competition/pairing/session locks. Exhaustion returns `429 rate_limited` and
`Retry-After: 60`; an exhausted hourly budget can require longer.

Use the socket peer, never `Forwarded`/`X-Forwarded-For`. IPv4-mapped addresses
canonicalize to IPv4. Shared NAT/proxy addresses conservatively share budgets; a
future proxy requires separately reviewed trusted transport handling. No new secret
or runtime lifetime setting is introduced. Rotating the OTP hash key also invalidates
pending pairing codes and their rate namespace; retain the PR 08 one-hour issuance
pause policy, now covering pairing too. Already-paired sessions/roles are unaffected.

### Narrow permissions, lifecycle and revocation

RegistrationGranter requires no verified email and grants exactly
`GrantRegistration`, scoped to one competition. It cannot manage competitions,
scores, organizers/platform access, pair other devices or self-elevate. Permissions
are the union of applicable roles: a Competitor association cannot mask delegated
registration access. Unknown roles, permissions and incompatible/invalid scopes
still deny. Kiosk purpose is not another authorization dimension. JWT role grants
remain explicitly allowlisted to competitor recovery; a pairing code is not a
general-purpose role-assignment instruction.

The delegation's fixed upper bound is the competition's **latest configured category
end plus grace at approval**. This follows the existing competition end definition.
At least one configured category end is required; absent/unset, already-ended or
archived lifecycles reject approval. An unset category does not create an unlimited
lifetime: the latest known end remains a hard cap. Configure all category times
before use. Every delegated issuance also checks the actual current end/grace and
archival state. Shortening/removing the lifecycle stops issuance at the earlier
current bound; postponing/extending it never extends the original delegated expiry.
The competition's `Scope()` method snapshots that lifecycle bound from the competition
already loaded by the use case. Authorization reads only current role associations;
it never re-fetches the competition hierarchy or trusts request-supplied parents.
After expiry or revocation, explicitly reset/re-pair a dedicated session if new
access is intended. There is no automatic renewal of delegated roles.

Paired devices resume at `/kiosk` using their own cookie after restart. Status polls
through the shared TanStack Query layer; no registration SSE is opened. QR generation
is manual, uses PR 09's authorized issuance, and hides expired codes. Remote
revocation stops **new issuance**; existing 30-second originals and 15-minute
completion forms retain their accepted expiry windows and domain/session checks.
It does not delete participation, revoke recipients or revoke the organizer's session.
Organizer logout similarly leaves independent kiosk sessions/access intact.

Migration 60 creates explicit foreign-keyed `device_pairing` and
`identity_registration_granter` tables. Competition transfer snapshots/restores
delegated associations, including expiry/revocation, under the competition lock;
pairings remain attached to their initiating sessions throughout purge/recreation.
Names and consumed status survive transfer; scope follows the actual competition,
not an old organizer ID. Never purge pairing records for active delegated devices.
Expired unconsumed requests may be removed after a conservative retention period;
retain consumed records while a device is listed/authorized. Revoked/expired session
cleanup must account for the pairing FK cascade and retained management/audit needs.
The existing rate-row maintenance rules apply without clearing current windows.

### Verification and remaining gates

Focused unit/security tests cover trusted approval scope,
five-minute expiry, consumed requests, bounded persistent guesses, spoofed forwarded
headers, wrong initiating sessions, stale/revoked recipient and approver sessions,
anonymous-only setup, consumed-request rejection, narrow/combined roles, lifecycle expiry,
naming, wrong-parent denial, transfer preservation, independent organizer logout,
restart resolution and revocation with existing credentials remaining valid. Offline
browser fixtures exercise separate organizer/kiosk pages, explicit setup/reset,
polling, restart, naming/revocation and manual QR expiry without rotation. They do
not substitute for actual phones, camera apps, networks or environment validation.

Before rollout, exercise real iPad/browser restart and expiry, a separate organizer
phone, Strict-cookie camera navigation, timing/rate limits on gym NAT, lifecycle
changes, transfer, remote revocation and independent logout in labs. Keep isolated
keys/cookies/origins, verified-email import and exact-membership review, controlled
mail delivery and the between-competitions cutover as explicit operational gates.
No production/AWS/mail access was used. These real-device/labs gates remain
**pending**. This draft targets PR 09 in the native GitHub stack.

## PR 11: unattended rotating registration

The kiosk uses a light, vertically centered layout. Connection badges sit beside
the competition name; reconnecting/offline states hide only the QR. Rotation has
no animation. The QR logo covers a much smaller central area so surrounding dots
remain available. Supported browsers are asked for a screen wake lock, reacquired
when visible and released on exit; the OS/browser may refuse it. After pairing,
fullscreen is suggested and remains available below the QR outside fullscreen.
Close kiosk and Pair again revoke the dedicated session through ordinary logout
before fresh setup, so its previous pairing cannot issue more grants. Previously
exchanged recipient completions retain their documented lifetime.

Deploy API and all frontend assets together after PR 10/migration 60. No additional
migration, secret, duration setting, token table, reservation or redemption tracking
is introduced. Keep all eleven dependent layers separately reviewable/deployable.
This final layer supersedes PR 10's manual-only kiosk, not the organizer's manual
registration QR or static/manual competitor recovery. Judge roles, passkeys,
identity transfers/merging and cloud/provider decommissioning are out of scope.

### Stream contract and authoritative checks

`GET /api/competitions/{id}/registration/stream` is a same-origin, cookie-authenticated
EventSource connection. There are no URL credentials, bearer headers, cross-origin
cookies or Last-Event-ID replay semantics. The existing exact-Origin/Fetch Metadata
checks apply. A public GET cannot create a session or authorize a kiosk. The browser
automatically supplies the host-only Secure/HttpOnly/Strict cookie after frontend
load; never put personal organizer credentials on the unattended device.

An authorized connection receives an `event: grant` immediately, then every **five
seconds**, containing the existing `{token, expiresAt}` response. Each is the same
typed REGISTRATION operation as PR 09: a reusable **30-second** original, exchanged
by independent recipients into their own session-bound **15-minute** completion.
Previous QR codes remain cryptographically valid to their expiry. Rotation/closing
does not revoke them. Exchange does not reserve a place, send a per-recipient
notification, consume a token or persist a grant. The rotating producer generates
tokens only for an active stream. The shared 500-registered-competitor limit,
time/category constraints and one-competitor-per-identity uniqueness remain checked
atomically at submission;
unused printed tickets still reserve nothing.

Before **every** issuance, including the first, the use case locks/reloads the current
issuing SessionID from the database, checks its identity, expiry and revocation,
loads the competition and derives its trusted scope through `Scope()`. The authorizer
reads current roles without re-fetching the hierarchy. Delegated expiry, current
category end/grace/removal, archival, transfer and role revocation are authoritative,
not cached from connection authentication. The session lock prevents concurrent
logout from committing while that issuance is in progress. No session renewal is
performed inside the stream. Revocation/invalidity stops issuance at the next check
(normally within five seconds) and emits `event: stopped` if the connection is still
writable. Initial failures return the ordinary non-200 API response. Cancellation,
write/flush errors and deadline expiry terminate the loop and stop its ticker.
Issuance uses a context-bound database transaction, including pool acquisition, so
disconnect/deadline cancellation cannot leave an uncancellable transaction wait.

Already issued originals/completions do **not** re-check issuer authorization at
exchange/completion and retain their expiry windows after device/role revocation.
Recipient session and current transactional business constraints still apply. To
stop an outstanding completion immediately, revoke its recipient session, not merely
the kiosk role. A photographed/forwarded QR can be used remotely during its window;
physical placement/control is an organizer responsibility, not proof of location.

### Unattended UI and renewal

Use `/kiosk` on a dedicated browser/profile. Its pairing code is created after
session checks; approve/name it from the organizer's own phone, then leave the page open.
The active page shows the competition, ClimbLive logo, connection state and QR code.
It resumes via its independent cookie after restart. Never sign in as the organizer
on that browser. Existing personal sessions are rejected rather than converted;
personal anonymous access requires explicit PIN-confirmed reset, and verified
accounts require sign-out. Neither happens automatically. Naming/revocation remain
available under the competition's Tickets → Manage registration kiosks.

The paired page opens SSE automatically and uses the same QR URL/presentation and
fragment recipient forms as dynamic registration. It clears the QR immediately on a
reported disconnection, offline/page-hide/visibility change or terminal event. It
also clears/reconnects if no fresh grant arrives for ten seconds, checks the displayed
expiry every 250ms, and discards malformed/already-expired events. Resume opens a
fresh connection, never restores a cached QR. Native EventSource reconnect handles
network loss/normal stream closure; a closed/error connection retries after three
seconds. Revoked devices show no QR. Unmount closes the source and removes timers
and lifecycle listeners. Tokens exist only in transient memory/QR fragments, not
TanStack query keys/caches, persistent browser storage or telemetry.

Streams have **no fixed lifetime**; the former five-minute context timeout caused
the regular disconnections and has been removed. The request context, network
write failures, and current session/permission checks still stop the stream.
Reconnects and the three-second shared status query use ordinary authenticated
same-origin requests, allowing middleware to renew the database expiry **and
Set-Cookie together before headers are flushed**. Never call renewing session resolution inside a stream: HTTP
headers cannot deliver a renewed cookie after streaming starts. The seven-day named
and 365-day anonymous sliding policies and 24-hour renewal interval are unchanged.

### HTTP server, deployment and proxy requirements

The global 30-second http.Server WriteTimeout remains for ordinary requests. SSE
uses ResponseController to replace it with a fresh **ten-second write deadline**
before each event and flush, so streams survive beyond 30 seconds but a blocked
slow-client write cannot wait forever. The access-log wrapper exposes Unwrap and
FlushError, preserving deadlines and flush failures instead of hiding/panicking on
unsupported writers. Long successful SSE requests are not slow-request warnings.
The handler uses no producer goroutine, event queue or per-recipient channel.

Responses set `Content-Type: text/event-stream`, `Cache-Control: no-store` and
`X-Accel-Buffering: no`, and flush every event immediately. Current deployment serves
TLS directly from the API; **any** future reverse proxy/CDN/load balancer must:

- Disable response buffering, caching, transformations/compression buffering and
  request/body capture for this path; preserve streaming flushes and Set-Cookie.
- Permit long-lived upstream responses without a periodic total-duration limit, and an idle timeout comfortably
  above the five-second event cadence. Forward client disconnects promptly and
  drain/close connections during deploys rather than orphaning upstream work.
- Preserve host/origin/Fetch Metadata and same-origin `/api` routing. Do not enable
  credentialed cross-origin SSE or trust arbitrary forwarded IP headers. PR 08's
  trusted-transport/IP policy still applies to pairing and OTP limits.
- Keep session/grant signing configuration and the authoritative database shared
  across instances; reconnects need no sticky sessions or replay store. Validate
  immediate/periodic delivery and cleanup through the **actual** deployed path.

Never log cookies, event payloads, pairing codes, grant/completion JSON or fragment
URLs. Keep request-body/event capture, session replay and credential-bearing traces
disabled. Access logging retains request metadata (including paths/status/duration),
not event contents.
Do not capture live kiosk QR screenshots for operational tickets.

### Final end-to-end rollout gates

Automated coverage includes immediate/five-second rotation, independent old-token
validity, continued rotation past ten minutes, caller deadlines, cancellation and write/flush propagation, wrapper
capabilities, session/permission/delegation/lifecycle invalidation with mock repositories,
unauthenticated/wrong-competition denial and a real HTTP stream beyond 30 seconds.
Offline fixtures cover stale/expired display removal, network errors, retry, page
resume, paired-session reload and revocation cleanup. The disposable cross-browser
suite exercises actual pairing, cookie EventSource rotation beyond the server timeout,
and independent standard/basic browser completions from a single displayed original
after issuer revocation. These are local automated browsers, not physical devices.

Before labs and again before production, an authorized operator must verify:

1. The authoritative manual verified-email import, exact privileged memberships,
   separate environment databases/keys/cookies/origins, required SMTP/OTP/grant
   provisioning and controlled provider delivery from earlier layers. Do not rerun
   privilege backfill as ongoing synchronization. Deploy between competitions.
2. Printed registration, anonymous scoring/restart, named email sign-in/switching,
   manual recovery, invitation/management scopes and the 500-person shared-capacity
   behavior together with the complete kiosk path.
3. An actual iPad/kiosk and separate organizer phone: approval/naming, independent
   organizer logout, browser restart, session renewal, remote role/session revocation,
   lifecycle shortening/removal, competition transfer and re-pair/reset recovery.
4. Multiple actual phones scanning the **same** original using real camera/Strict
   external navigation; independent completions after rotation/original expiry,
   completion rejection after recipient logout and cancellation/rescan behavior.
5. Real gym Wi-Fi/NAT/proxy behavior: immediate and five-second delivery, operation
   beyond 30 seconds and five minutes without forced reconnects, offline/wake/tab-resume removal of
   stale codes, slow-client timeout, deploy draining and bounded connection cleanup.

These physical-camera/device, gym-network, live-provider, imported-account and
labs/production gates remain **pending**. No production/AWS/mail access or infra
decommissioning was performed. PR 11 targets PR 10 in the native GitHub stack.
