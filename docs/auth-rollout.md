# Authentication rollout

Implementation follows `ClimbLive-Auth-Plan.md` in eleven dependent PRs, rooted in
`origin/master` at `56fa1e69a`.

## Confirmed decisions

- Keep focused automated coverage for security and business logic. Retain the
  shared schema-parity test in `backend/database/migrations_test.go` as the sole
  exception to the prohibition on migration/database integration tests.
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
  warns before replacing anonymous scorecard access; it does not transfer roles.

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
Original recovery grants expire within two minutes.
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
import/backfill review and PR 05 between-competitions cutover remain mandatory.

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
