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
The access token is kept in memory. Seeding uses Axios so bearer
tokens are not recorded in Playwright traces, and login runs outside test tracing.

```bash
make test
```
