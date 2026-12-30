# E2E

## Install dependencies

```bash
pnpm exec playwright install --with-deps
```

## Run tests

No external account or Cognito credentials are needed. Build the local
`climblive-api:latest` image first (`make test` does this).

After migrations, `beforeAll` inserts a fictional verified-email identity and an
opaque session hash into the disposable database. The random session secret stays
in memory. The ordinary API creates the organizer, memberships and shared samples;
no Cognito bridge, test login endpoint or production authentication bypass is used.
Tests remain serial and share this data.

The API uses HTTPS at `https://localhost:8090`. The harness generates a one-day
certificate for localhost and the CI Docker hostname. Axios trusts only that
certificate; browser and health-check exceptions apply only to this disposable
fixture. Secure cookies, hostname validation and application origin checks are
unchanged. OpenSSL is required. `APP_ORIGIN` matches `BASE_URL`, including its port.

This fictional fixture is not a production verified-email import recipe. Follow
`docs/auth-rollout.md` for the real import and exact-membership review.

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
mock the API/provider completely, and require no Cognito account, backend, or AWS
access. They cover explicit callback-to-cookie conversion, no ordinary bearer
injection, missing-import feedback, OAuth state validation, and no silent session
recreation after logout or from legacy localStorage credentials.
They also cover standard/basic competitor registration, cookie persistence,
noncredential scorecard routes, claimed-ticket rejection, named-account display
after external navigation, and reset without deleting results. No real Cognito,
camera app, or physical-device checks are performed by this suite.

The live scorecard suite seeds each existing participant with a separate anonymous
session, then installs that participant’s cookie when opening an ID-based scorecard.
Fresh-registration tests use untouched tickets without cookies. It no longer stores
or restores registration codes from localStorage. Both normal and basic-mode
scorecards use the same session API and independent ticket claims.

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
