# E2E

## Install dependencies

```bash
pnpm exec playwright install --with-deps
```

## Run tests

Set `E2E_ADMIN_USERNAME` and `E2E_ADMIN_PASSWORD` to the Cognito test account's
credentials before running the tests. GitHub Actions reads these from repository
secrets with the same names.

The shared sample data is created through the API in `beforeAll`, after the API
runs its database migrations. Tests remain serial and share this data.

The local API container runs with `NO_TLS=true` at `http://localhost:8090`.
Cognito authentication still uses HTTPS with normal certificate validation.

Global setup signs in through Cognito once and exchanges the
authorization code for an access token. It captures the request to the registered
`http://localhost:5173/admin` callback, so no local server is needed on port 5173.
The access token is kept in memory and used only for one `POST /api/auth/cognito`
bridge request. Seeding uses Axios with the resulting session cookie and explicit
`Origin`, so credentials are not recorded in Playwright traces; login runs outside
test tracing. Ordinary API calls never use bearer authentication.

After migrations, the disposable test database explicitly provisions a fictional
verified-email identity mapped to the signed token's username. It has no imported
organizer/admin privileges. Creating the test organizer assigns its first-party
role normally. This fixture is not a production email-import recipe: production
requires authoritative verified Cognito data as documented in `docs/auth-rollout.md`.
The API container's `APP_ORIGIN` matches `BASE_URL`, including its port. The secure
cookie policy is unchanged even on this local HTTP test transport; seed requests
forward the cookie explicitly rather than weakening browser cookie settings.

```bash
make test
```

## Offline authentication checks

```bash
pnpm exec playwright test -c auth.playwright.config.ts
```

These focused Chromium checks start the admin and scorecard development servers automatically,
mock the API/provider completely, and require no Cognito account, backend, or AWS
access. They cover explicit callback-to-cookie conversion, no ordinary bearer
injection, missing-import feedback, OAuth state validation, and no silent session
recreation after logout or from legacy localStorage credentials.
They also cover standard/basic competitor registration, cookie persistence,
noncredential scorecard routes, claimed-ticket rejection, named-account display
after external navigation, and reset without deleting results. No real Cognito,
camera app, or physical-device checks are performed by this suite.

Recovery coverage includes standard/basic external QR navigation, fragment removal,
named-account reuse, explicit confirmation, transient cancellation/reload behavior,
two anonymous browser contexts, errors/conflicts, and organizer-controlled static QR
generation/expiry/regeneration and association revocation. These API mocks do not
verify signatures; the Go JWT and real-MariaDB recovery tests cover signature/claim
validation, session binding, transactional uniqueness, and revocation policies.

The live scorecard suite seeds each existing participant with a separate anonymous
session, then installs that participant’s cookie when opening an ID-based scorecard.
Fresh-registration tests use untouched tickets without cookies. It no longer stores
or restores registration codes from localStorage. Both normal and basic-mode
scorecards use the same session API and independent ticket claims.
The disposable API container uses a deterministic test-only `GRANT_SIGNING_KEY`.
The live suite exercises one original recovery grant on independent standard/basic
devices. Traces and failure screenshots are disabled for the live scorecard suite
to avoid recording cookie/grant credentials. Never use that fixture key in a deployed environment; see
`docs/auth-rollout.md` for required per-environment secret provisioning.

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
