import { expect, test, type Page } from "@playwright/test";
import {
  scorecardCompetitor,
  competition,
  categories,
} from "../scripts/www-sample-data.mjs";

const identity = {
  id: "00000000-0000-4000-8000-000000000001",
  email: "organizer@example.invalid",
  createdAt: "2026-01-01T00:00:00Z",
};
const secret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";
const browserSecret = "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB";

async function mockAuthentication(
  page: Page,
  initial: "none" | "named" | "anonymous" = "none",
  failure?: "code" | "verify" | "rate",
  login = identity.email,
) {
  await page.route("http://localhost:4174/admin", (route) =>
    route.fulfill({ status: 308, headers: { Location: "/admin/" } }),
  );
  let active = initial === "named";
  let named = initial === "named";
  let codes = 0;
  let verifications = 0;
  let challenge = "";
  if (initial !== "none") {
    await page.context().addCookies([
      {
        name: active ? "__Secure-admin-session" : "__Host-session",
        value: secret,
        domain: "localhost",
        path: active ? "/admin" : "/",
        secure: true,
        httpOnly: true,
        sameSite: "Strict",
      },
    ]);
  }
  await page.addInitScript(() => {
    window.EventSource = class extends EventTarget {
      readyState = 1;
      close() {
        this.readyState = 2;
      }
    } as unknown as typeof EventSource;
  });
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const headers = await request.allHeaders();
    expect(new URL(request.url()).pathname).toMatch(/^\/admin\/api\//);
    const path = new URL(request.url()).pathname.replace(/^\/admin/, "");
    expect(headers.authorization).toBeUndefined();
    if (path === "/api/auth/email/code") {
      codes++;
      expect(request.method()).toBe("POST");
      expect(request.postDataJSON()).toEqual({ email: login });
      if (failure === "code" || failure === "rate") {
        await route.fulfill({ status: failure === "rate" ? 429 : 503 });
        return;
      }
      challenge = `00000000-0000-4000-8000-${codes.toString().padStart(12, "0")}`;
      const now = await page.evaluate(() => Date.now());
      await route.fulfill({
        json: {
          id: challenge,
          email: login,
          expiresAt: new Date(now + 600_000).toISOString(),
          resendAt: new Date(now + 60_000).toISOString(),
        },
        headers: {
          "Set-Cookie": `__Secure-admin-email-context=${browserSecret}; Secure; HttpOnly; SameSite=Strict; Path=/admin; Max-Age=600`,
        },
      });
    } else if (path === "/api/auth/email/verify") {
      verifications++;
      expect(request.method()).toBe("POST");
      expect(request.postDataJSON()).toEqual({
        email: login,
        id: challenge,
        code: "000123",
      });
      expect(headers.cookie).toContain(
        `__Secure-admin-email-context=${browserSecret}`,
      );
      if (failure === "verify") {
        await route.fulfill({ status: 401, json: { code: "invalid_code" } });
        return;
      }
      active = true;
      named = true;
      await route.fulfill({
        status: 204,
        headers: {
          "Set-Cookie": `__Secure-admin-session=${secret}; Secure; HttpOnly; SameSite=Strict; Path=/admin; Max-Age=604800`,
        },
      });
    } else if (path === "/api/auth/identity") {
      if (active) {
        expect(headers.cookie).toContain(`__Secure-admin-session=${secret}`);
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
    } else if (path === `/api/competitions/${competition.id}`) {
      await route.fulfill({ json: competition });
    } else if (path === `/api/competitions/${competition.id}/categories`) {
      await route.fulfill({ json: categories });
    } else if (path === "/api/auth/logout") {
      expect(request.method()).toBe("POST");
      expect(headers.cookie).toContain(`__Secure-admin-session=${secret}`);
      active = false;
      await route.fulfill({
        status: 204,
        headers: {
          "Set-Cookie":
            "__Secure-admin-session=; Secure; HttpOnly; SameSite=Strict; Path=/admin; Max-Age=0",
        },
      });
    } else if (path === "/api/identities/self") {
      await route.fulfill({
        json: {
          id: "00000000-0000-4000-8000-000000000001",
          username: "retained-username",
          email: identity.email,
          admin: false,
          organizers: [],
        },
      });
    } else {
      throw new Error(`Unexpected API request: ${path}`);
    }
  });
  return { codes: () => codes, verifications: () => verifications };
}

async function requestCode(page: Page, login = identity.email) {
  await page.goto("/admin/");
  await page
    .getByRole("textbox", { name: "Email or existing username *", exact: true })
    .fill(login);
  await page.getByRole("button", { name: "Sign-in", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Enter verification code", exact: true }),
  ).toBeVisible();
  await expect(page.locator("main p strong")).toHaveText(login);
  await expect(page.locator("main > wa-card")).toHaveCSS("box-shadow", "none");
  await expect(page.locator("wa-breadcrumb")).toHaveCount(0);
  const boxes = page
    .locator("wa-card wa-otp-input")
    .locator('[part="segment"]');
  await expect(boxes).toHaveCount(6);
  for (const box of await boxes.all()) {
    const bounds = await box.boundingBox();
    expect(Math.abs(bounds!.width - bounds!.height)).toBeLessThan(1);
  }
}

async function verifyCode(page: Page) {
  await page
    .getByRole("textbox", { name: "Verification code *", exact: true })
    .fill("000123");
}

test("email code establishes cookies; logout cannot silently recreate a session", async ({
  page,
}) => {
  const calls = await mockAuthentication(
    page,
    "none",
    undefined,
    "retained-username",
  );
  await requestCode(page, "retained-username");
  expect(calls.verifications()).toBe(0);
  expect(await page.evaluate(() => document.cookie)).not.toContain(
    browserSecret,
  );
  await verifyCode(page);
  await page.getByRole("button", { name: "Account profile" }).click();
  await expect(page.getByText(identity.email, { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Sign-in", exact: true }),
  ).toBeVisible();
  await page.reload();
  await expect(
    page.getByRole("button", { name: "Sign-in", exact: true }),
  ).toBeVisible();
  expect(calls.codes()).toBe(1);
  expect(calls.verifications()).toBe(1);
});

test("anonymous scorecard access does not block the separate admin sign-in", async ({
  page,
}) => {
  const calls = await mockAuthentication(page, "anonymous");
  await page.goto("/admin/");
  await expect(
    page.getByRole("textbox", {
      name: "Email or existing username *",
      exact: true,
    }),
  ).toBeEnabled();
  await expect(
    page.getByRole("button", { name: "Reset device", exact: true }),
  ).toHaveCount(0);
  expect(calls.codes()).toBe(0);
  expect(calls.verifications()).toBe(0);
  expect(
    (await page.context().cookies()).some(
      (cookie) => cookie.name === "__Host-session",
    ),
  ).toBe(true);
});

test("admin sign-in and logout preserve the root scorecard session", async ({
  page,
}) => {
  const calls = await mockAuthentication(page, "anonymous");
  await requestCode(page);
  await expect(page.locator("wa-callout")).toHaveCount(0);
  await expect(page.locator("wa-toast-item")).toHaveCount(0);
  await verifyCode(page);
  await expect(
    page.getByRole("button", { name: "Account profile" }),
  ).toBeVisible();
  expect(calls.verifications()).toBe(1);
  const rootCookies = await page
    .context()
    .cookies("http://localhost:4174/api/auth/identity");
  expect(
    rootCookies.some(
      (cookie) => cookie.name === "__Host-session" && cookie.value === secret,
    ),
  ).toBe(true);
  expect(
    rootCookies.some((cookie) => cookie.name === "__Secure-admin-session"),
  ).toBe(false);
  await page.getByRole("button", { name: "Account profile" }).click();
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Sign-in", exact: true }),
  ).toBeVisible();
  expect(
    (await page.context().cookies()).some(
      (cookie) => cookie.name === "__Host-session" && cookie.value === secret,
    ),
  ).toBe(true);
  expect(
    (await page.context().cookies()).some(
      (cookie) => cookie.name === "__Secure-admin-session",
    ),
  ).toBe(false);
});

test("another named account requires signing out first", async ({ page }) => {
  const calls = await mockAuthentication(page, "named");
  await page.goto("/admin/");
  await page.getByRole("button", { name: "Account profile" }).click();
  await expect(
    page.getByRole("button", { name: "Switch account", exact: true }),
  ).toHaveCount(0);
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Sign-in", exact: true }),
  ).toBeVisible();
  expect(calls.codes()).toBe(0);
});

test("resending observes the countdown and changes the challenge", async ({
  page,
}) => {
  const calls = await mockAuthentication(page);
  await page.clock.install();
  await requestCode(page);
  await expect(
    page.getByRole("button", { name: /Send new code/ }),
  ).toBeDisabled();
  await expect(page.locator("wa-callout")).toHaveCount(0);
  await page.clock.fastForward(61_000);
  await page
    .getByRole("button", { name: "Send new code", exact: true })
    .click();
  await expect.poll(calls.codes).toBe(2);
  await expect(
    page.getByRole("button", { name: /Send new code/ }),
  ).toBeDisabled();
  await expect(page.locator("main p strong")).toHaveText(identity.email);
  await verifyCode(page);
  await expect(
    page.getByRole("button", { name: "Account profile" }),
  ).toBeVisible();
});

test("wrong or expired code gives safe feedback without a session", async ({
  page,
}) => {
  const calls = await mockAuthentication(page, "none", "verify");
  await requestCode(page);
  await verifyCode(page);
  await expect(page.getByRole("alert")).toHaveText(
    /invalid, expired, or has already been used/,
  );
  expect(calls.verifications()).toBe(1);
  expect(
    (await page.context().cookies()).filter(
      ({ name }) => name === "__Secure-admin-session",
    ),
  ).toHaveLength(0);
  await page.getByRole("button", { name: "Back", exact: true }).click();
  await expect(
    page.getByRole("textbox", {
      name: "Email or existing username *",
      exact: true,
    }),
  ).toHaveValue(identity.email);
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect(
    page.getByRole("button", { name: "Continue", exact: true }),
  ).toHaveCount(0);
  expect(calls.codes()).toBe(1);
});

for (const failure of ["code", "rate"] as const) {
  test(`${failure} failure does not show a usable challenge`, async ({
    page,
  }) => {
    await mockAuthentication(page, "none", failure);
    await page.goto("/admin/");
    await page
      .getByRole("textbox", {
        name: "Email or existing username *",
        exact: true,
      })
      .fill(identity.email);
    await page.getByRole("button", { name: "Sign-in", exact: true }).click();
    await expect(page.getByRole("alert")).toHaveText(
      failure === "rate"
        ? /Too many requests/
        : /Email delivery is unavailable/,
    );
    await expect(
      page.getByRole("textbox", { name: "Verification code *", exact: true }),
    ).toHaveCount(0);
  });
}

test("legacy credentials and old callback links cannot sign in", async ({
  page,
}) => {
  const calls = await mockAuthentication(page);
  await page.addInitScript(() => {
    localStorage.setItem("access_token", "obsolete-token");
    localStorage.setItem("refresh_token", "obsolete-refresh-token");
  });
  await page.goto("/admin/?code=obsolete&state=obsolete");
  await expect(
    page.getByRole("button", { name: "Sign-in", exact: true }),
  ).toBeVisible();
  expect(calls.codes()).toBe(0);
  expect(calls.verifications()).toBe(0);
  expect(
    await page.evaluate(() => [
      localStorage.getItem("access_token"),
      localStorage.getItem("refresh_token"),
    ]),
  ).toEqual([null, null]);
});
