# E2E

## Install dependencies

```bash
pnpm exec playwright install --with-deps
```

## Run tests

```bash
make test
```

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
