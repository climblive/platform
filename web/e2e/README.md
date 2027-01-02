# E2E

## Install dependencies

```bash
pnpm exec playwright install --with-deps
```

## Run tests

No external login account or mail provider credentials are needed. Build the local
`climblive-api:latest` image first (`make test` does this).

The shared sample data is created through the API in `beforeAll`, after the API
runs its database migrations. Tests remain serial and share this data.

The local API container runs with HTTPS at `https://localhost:8090`. The fixture
generates an ephemeral one-day certificate/key for localhost and the CI Docker
hostname. Only the disposable browser/health-check harness accepts that self-signed
certificate; Axios explicitly trusts the generated certificate and validates its
hostname. This does not disable SMTP certificate verification, expose a production
auth bypass, or weaken application Secure cookies. OpenSSL is required locally.
After migrations, the disposable database explicitly seeds a fictional verified-email
identity with a retained username and opaque session hash. The fresh random secret is
kept in memory by the seed client, never in environment variables or traces. It has
no organizer/admin privileges until the normal API creates the test organizer.
Synthetic SMTP configuration uses an `.invalid` hostname and is never contacted;
this suite does not issue email codes. There is no API test-login or OTP bypass.
Go use-case tests exercise OTP logic with mock repositories and the fake mail
provider. SMTP tests separately use certificate-verified local TLS fixtures.
The shared Go schema-parity migration test is retained as the only exception to
the prohibition on migration/database integration tests. The container-backed
browser suite remains separate from the offline checks below.
Production still requires the authoritative verified-email import and exact-role
review in `docs/auth-rollout.md`; never use this disposable fixture as an import recipe.
The API container's `APP_ORIGIN` matches the HTTPS `BASE_URL`, including its port.
Firefox, WebKit and Chromium can exercise unchanged Secure cookies on both local
and CI hosts; seed requests forward the cookie explicitly.

```bash
make test
```

## Offline authentication checks

```bash
pnpm exec playwright test -c auth.playwright.config.ts
```

These isolated builds retain development-mode telemetry behavior without HMR
reloads that discard transient registration and recovery confirmations.

These focused Chromium checks start the admin and scorecard preview servers from fresh development-mode builds automatically,
mock the API/delivery completely, and require no mail account, backend, or AWS
access. They cover email/legacy-username → code sign-in, leading zeroes, HttpOnly context cookies,
resend countdowns, errors/rates, sign-out before changing accounts, independent admin-cookie login/logout preserving anonymous scorecards,
two-press reset on a separate page with stacked actions, shared scorecard cards and verified-account sign-out dialogs,
no bearer injection, and no silent session recreation after logout or from obsolete
callback links/localStorage credentials.
They also cover standard/basic competitor registration, cookie persistence,
noncredential scorecard routes, claimed-ticket rejection, named-account display
after external navigation, and reset without deleting results. No real mail provider,
camera app, or physical-device checks are performed by this suite.

Recovery coverage includes standard/basic external QR navigation, fragment removal,
named-account reuse, explicit confirmation, transient cancellation/reload behavior,
two anonymous browser contexts, errors/conflicts, and organizer-controlled static QR
generation after identity verification, filtered expired previews, tap-to-copy/regeneration,
anonymous access-event completion and live association refresh/revocation. These API mocks do not
verify signatures; Go JWT and use-case tests cover signature/claim validation,
session binding, association conflicts, and revocation policies using mock repositories.

Dynamic registration checks cover standard/basic forms without any ticket API,
named Strict-cookie resolution, multiple recipients, independent 15-minute form
expiry, explicit submission, duplicate-registration blocking, transient failure toasts and full-capacity errors. JWT validation and shared printed/dynamic
capacity checks are exercised by Go unit tests, not browser mocks. Manual admin QR
issuance and its POST endpoint have been removed; the Registrations page instead
previews a complete printed ticket in a dialog.
The container-backed suite also registers independent standard/basic
participants using one real original JWT and reopens their cookie-authenticated
scorecards, without ticket calls or credential traces. Real-camera and live
environment validation remain pending.

Device-pairing checks cover separate organizer/kiosk pages, automatic dedicated-session
setup after session checks, and verified/anonymous personal-session pairing without logout or reset,
approval polling, persistent-session reload, naming, remote revocation and the shared
rotating registration QR's network/stale/expired display cleanup, reconnect, resume
and unmount/revocation. Go use-case tests cover code
consumption, scoped authorization, rate-limit decisions, session rechecks,
lifecycle limits and transfer orchestration using mock repositories.
Physical-device, gym-network and labs/production gates remain pending.

The cross-browser scorecard suite also pairs a dedicated kiosk, reads a real SSE QR,
opens independent standard/basic recipient forms from that same original, verifies
rotation beyond the server's 30-second timeout, revokes the kiosk and completes both
forms after original expiry. It uses no organizer cookie on the kiosk and disables
credential-bearing screenshots/traces. It does not validate physical cameras or gym
networks; see the PR 11 rollout/proxy checklist in `docs/auth-rollout.md`.

The live scorecard suite seeds each existing participant with a separate anonymous
session, then installs that participant’s cookie when opening an ID-based scorecard.
Fresh-registration tests use untouched tickets without cookies. It no longer stores
or restores registration codes from localStorage. Both normal and basic-mode
scorecards use the same session API and independent ticket claims.
The initial registration check also delivers categories before the competition
response to catch missed metadata notifications that can leave the form loading.
App query clients notify on all result changes so conditional reads cannot leave
query snapshots stale when responses arrive in a different order.
The disposable API container uses independently random, per-run test-only
`GRANT_SIGNING_KEY` and `OTP_HASH_KEY` values.
The live suite exercises one original recovery grant on independent standard/basic
devices. Traces and failure screenshots are disabled for the live scorecard suite
to avoid recording cookie/grant credentials. Never reuse fixture keys in a deployed environment; see
`docs/auth-rollout.md` for required per-environment secret provisioning.

## QR scanability

Recovery uses a separate three-step page with tap-to-copy links, filtered expired codes and automatic completion. The
Registrations page embeds kiosk management and warns near the final category end.
Kiosk browser checks cover light theme, wake-lock requests, fullscreen availability,
offline/reconnecting badges and re-pairing without session revocation. These are
mocked capability checks, not guarantees that a physical device will stay awake.
Setup checks cover the left-aligned logo/code, neutral instructions, no progress bar,
adjacent Fullscreen/Close kiosk controls and pairing on personal sessions.
Streams no longer have a fixed five-minute lifetime; backend tests advance
past ten minutes while retaining caller deadlines and revocation checks. For an
extended real HTTP check, run the existing paired-kiosk test with
`E2E_KIOSK_STREAM_CHECK_MS=310000` and verify it uses only one stream request.
Printed and QR registration share their form layout, retention callout and ended
category handling. Compact scorecard cards use the shared anonymized-name renderer.

Recovery and registration QR codes use the shared branded renderer with a white
background, a four-module quiet zone and a small masked logo cutout. Links contain the ordinary signed JWT;
there is no custom packing, compression or decompression. Previously compressed
`z.` links are no longer supported; obtain a fresh QR code after deployment.
Grants stay in URL fragments until captured and removed. Camera and gym-network checks remain manual
rollout gates; browser checks do not claim physical-device validation.

## Branch-specific validation

`E2E_API_IMAGE` selects the local API image (default `climblive-api:latest`).
`BASE_URL` selects its browser-facing address and host port. Use distinct images
and ports when validating multiple stack layers. Competition dates are relative
to fixture startup; browser-clock assertions use that same time window.

## Refresh the website screenshots

The landing page uses real app screenshots with fictional, deterministic data
(24 competitors and 24 colored problems). No backend or sign-in is needed.
The number of tops per problem is specified in `scripts/www-sample-data.mjs`
to make the chart varied and reproducible. Scores are calculated from those ascents.

From `web`, start the two apps in separate terminals:

```bash
pnpm --filter admin dev --port 4174
pnpm --filter scorecard dev --port 4175
```

Then generate the images:

```bash
pnpm --filter e2e screenshots:www
```

Install Chromium with `pnpm --filter e2e exec playwright install chromium` first
if needed. `ADMIN_URL` and `SCORECARD_URL` can override the default server URLs.
The script intercepts API calls locally; demo credentials never reach a backend.
It writes the JPEGs to `web/www/public/screenshots/`. Review both images and the
landing page at desktop and mobile widths before committing them.
