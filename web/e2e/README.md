# E2E

## Install dependencies

```bash
pnpm exec playwright install --with-deps
```

## Run tests

No external account or Cognito credentials are needed. Build the local
`climblive-api:latest` image first (`make test` does this).

Before first-party sessions are introduced, `beforeAll` inserts fictional shared
competition data into the disposable database after migrations. The existing
scorecard tests exercise real registration-code APIs and browser behavior; they do
not exercise administrator sign-in. Fixture setup waits for the application's
normal automatic score-engine startup rather than authenticating as an external
administrator. Tests remain serial and share this data.

The local API container runs with `NO_TLS=true` at `http://localhost:8090`. No
authentication bypass or test-only trust configuration is added to the application.

```bash
make test
```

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
