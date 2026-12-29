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
