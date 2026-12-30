import { expect, test, type Page } from "@playwright/test";
import { scorecardCompetitor } from "../scripts/www-sample-data.mjs";

const identity = {
  id: "00000000-0000-4000-8000-000000000001",
  email: "organizer@example.invalid",
  createdAt: "2026-01-01T00:00:00Z",
};
const secret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";

async function mockAuthentication(
  page: Page,
  importRequired = false,
  anonymousAccess = false,
) {
  let active = anonymousAccess;
  let bridges = 0;
  let tokens = 0;
  let named = !anonymousAccess;
  if (anonymousAccess) {
    await page.context().addCookies([
      {
        name: "__Host-session",
        value: secret,
        url: "https://localhost:4174/",
        secure: true,
        httpOnly: true,
        sameSite: "Strict",
      },
    ]);
  }
  await page
    .context()
    .route(
      "https://clmb.auth.eu-west-1.amazoncognito.com/**",
      async (route) => {
        const url = new URL(route.request().url());
        if (url.pathname === "/oauth2/token") {
          tokens++;
          await route.fulfill({ json: { access_token: "test-cognito-token" } });
        } else if (url.pathname === "/logout") {
          await route.fulfill({
            status: 302,
            headers: { Location: "http://localhost:4174/admin/" },
          });
        } else {
          throw new Error(
            `Unexpected external authentication request: ${url.pathname}`,
          );
        }
      },
    );
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const headers = await request.allHeaders();
    const path = new URL(request.url()).pathname;
    if (path === "/api/auth/cognito") {
      bridges++;
      expect(request.method()).toBe("POST");
      expect(headers.authorization).toBe("Bearer test-cognito-token");
      if (importRequired) {
        await route.fulfill({
          status: 403,
          json: { code: "identity_import_required" },
        });
        return;
      }
      active = true;
      named = true;
      await route.fulfill({
        status: 204,
        headers: {
          "Set-Cookie": `__Host-session=${secret}; Secure; HttpOnly; SameSite=Strict; Path=/; Max-Age=604800`,
        },
      });
      return;
    }
    expect(headers.authorization).toBeUndefined();
    if (path === "/api/auth/identity") {
      if (active) {
        expect(headers.cookie).toContain(`__Host-session=${secret}`);
        await route.fulfill({
          json: named
            ? identity
            : { id: identity.id, createdAt: identity.createdAt },
        });
      } else {
        await route.fulfill({ status: 401 });
      }
    } else if (path === "/api/scorecards") {
      await route.fulfill({ json: [scorecardCompetitor] });
    } else if (path === "/api/auth/logout") {
      expect(request.method()).toBe("POST");
      expect(headers.cookie).toContain(`__Host-session=${secret}`);
      active = false;
      await route.fulfill({
        status: 204,
        headers: {
          "Set-Cookie":
            "__Host-session=; Secure; HttpOnly; SameSite=Strict; Path=/; Max-Age=0",
        },
      });
    } else if (path === "/api/identities/self") {
      expect(headers.cookie).toContain(`__Host-session=${secret}`);
      await route.fulfill({
        json: {
          id: "00000000-0000-4000-8000-000000000001",
          username: "retained-username",
          admin: false,
          organizers: [],
        },
      });
    } else {
      throw new Error(`Unexpected API request: ${path}`);
    }
  });
  return { bridges: () => bridges, tokens: () => tokens };
}

test("canceling account replacement preserves anonymous competitor access", async ({
  page,
}) => {
  const calls = await mockAuthentication(page, false, true);
  page.once("dialog", async (dialog) => {
    expect(dialog.message()).toContain("scorecard access will not transfer");
    await dialog.dismiss();
  });
  await prepareCallback(page);
  await expect(
    page.getByText(
      "Sign-in canceled. Your anonymous scorecard access has been kept on this device.",
    ),
  ).toBeVisible();
  expect(calls.bridges()).toBe(0);
  expect(
    (await page.context().cookies()).some(
      (cookie) => cookie.name === "__Host-session",
    ),
  ).toBe(true);
});

async function prepareCallback(page: Page, state = "expected-state") {
  await page.addInitScript(() => {
    sessionStorage.setItem("oauth_code_verifier", "test-verifier");
    sessionStorage.setItem("oauth_state", "expected-state");
    localStorage.setItem("access_token", "obsolete-token");
    localStorage.setItem("refresh_token", "obsolete-refresh-token");
  });
  await page.goto(`/admin/?code=test-code&state=${state}`);
}

test("explicit Cognito callback establishes cookies; logout cannot silently recreate a session", async ({
  page,
}) => {
  const calls = await mockAuthentication(page);
  await prepareCallback(page);
  await expect(
    page.getByRole("button", { name: "Account profile" }),
  ).toBeVisible();
  await expect(page).toHaveURL(/\/admin\/$/);
  expect(calls.bridges()).toBe(1);
  expect(calls.tokens()).toBe(1);
  expect(
    await page.evaluate(() => [
      localStorage.getItem("access_token"),
      localStorage.getItem("refresh_token"),
    ]),
  ).toEqual([null, null]);
  await page.getByRole("button", { name: "Account profile" }).click();
  await expect(
    page.getByText("retained-username", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Sign in", exact: true }),
  ).toBeVisible();
  await page.reload();
  await expect(
    page.getByRole("button", { name: "Sign in", exact: true }),
  ).toBeVisible();
  expect(calls.bridges()).toBe(1);
  expect(calls.tokens()).toBe(1);
});

test("legacy localStorage credentials do not trigger a bridge", async ({
  page,
}) => {
  const calls = await mockAuthentication(page);
  await page.addInitScript(() => {
    localStorage.setItem("access_token", "obsolete-token");
    localStorage.setItem("refresh_token", "obsolete-refresh-token");
  });
  await page.goto("/admin/");
  await expect(
    page.getByRole("button", { name: "Sign in", exact: true }),
  ).toBeVisible();
  expect(calls.bridges()).toBe(0);
  expect(calls.tokens()).toBe(0);
});

test("missing verified import is explained without establishing a session", async ({
  page,
}) => {
  const calls = await mockAuthentication(page, true);
  await prepareCallback(page);
  await expect(page.getByRole("alert")).toHaveText(
    /account has not been migrated/,
  );
  expect(calls.bridges()).toBe(1);
  expect(
    (await page.context().cookies()).filter(
      ({ name }) => name === "__Host-session",
    ),
  ).toHaveLength(0);
});

test("OAuth state mismatch cannot establish a session", async ({ page }) => {
  const calls = await mockAuthentication(page);
  await prepareCallback(page, "wrong-state");
  await expect(page.getByRole("alert")).toHaveText(
    /Sign-in could not be completed/,
  );
  expect(calls.bridges()).toBe(0);
  expect(calls.tokens()).toBe(0);
});
