import { expect, test, type Page } from "@playwright/test";
import {
  categories,
  competition,
  problems,
  scorecardCompetitor,
  scorecardTicks,
  pointValues,
  now,
} from "../scripts/www-sample-data.mjs";

const grant = "fictional-original-registration-grant";
const secret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";
const identity = {
  id: "00000000-0000-4000-8000-000000000001",
  createdAt: "2026-01-01T00:00:00Z",
};
test.use({ baseURL: "http://localhost:4175" });

async function mockRegistration(
  page: Page,
  named = false,
  failure?: "exchange" | "complete" | "generic" | "duplicate",
) {
  let active = named;
  let assigned = false;
  let identityReads = 0;
  let exchanges = 0;
  let completions = 0;
  const account = named
    ? { ...identity, email: "recipient@example.invalid" }
    : identity;
  if (named) {
    await page.context().addCookies([
      {
        name: "__Host-session",
        value: secret,
        url: "https://localhost:4175/",
        secure: true,
        httpOnly: true,
        sameSite: "Strict",
      },
    ]);
  }
  await page.clock.install({ time: now });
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
    const path = new URL(request.url()).pathname.replace(
      /^\/admin(?=\/api\/)/,
      "",
    );
    const headers = await request.allHeaders();
    expect(request.url()).not.toContain(grant);
    expect(headers.referer ?? "").not.toContain(grant);
    expect(headers.authorization).toBeUndefined();
    expect(path).not.toContain("ticket");
    if (path === "/api/auth/identity") {
      identityReads++;
      await route.fulfill(active ? { json: account } : { status: 401 });
    } else if (path === "/api/registration/exchange") {
      expect(request.method()).toBe("POST");
      expect(identityReads).toBeGreaterThan(0);
      expect(new URL(page.url()).hash).toBe("");
      expect(request.postDataJSON()).toEqual({ token: grant });
      exchanges++;
      if (failure === "exchange") {
        await route.fulfill({ status: 403 });
        return;
      }
      active = true;
      await route.fulfill({
        json: {
          completion: {
            token: `completion-${identity.id}`,
            expiresAt: new Date(now.getTime() + 900_000).toISOString(),
          },
          competitionId: competition.id,
          competitionName: competition.name,
          identity: account,
        },
        headers: {
          "Set-Cookie": `__Host-session=${secret}; Secure; HttpOnly; SameSite=Strict; Path=/; Max-Age=31536000`,
        },
      });
    } else if (path === "/api/registration/complete") {
      expect(request.method()).toBe("POST");
      expect(headers.cookie).toContain(`__Host-session=${secret}`);
      expect(request.postDataJSON()).toEqual({
        token: `completion-${identity.id}`,
        registration: {
          name: "Alice",
          categoryId: categories[0].id,
          withdrawnFromFinals: false,
        },
      });
      completions++;
      if (failure === "complete") {
        await route.fulfill({
          status: 409,
          json: { code: "competition_full" },
        });
        return;
      }
      if (failure === "generic" || failure === "duplicate") {
        await route.fulfill({
          status: 409,
          json: failure === "duplicate" ? { code: "already_registered" } : {},
        });
        return;
      }
      assigned = true;
      await route.fulfill({ json: scorecardCompetitor });
    } else if (path === "/api/scorecards") {
      await route.fulfill(
        active
          ? { json: assigned ? [scorecardCompetitor] : [] }
          : { status: 401 },
      );
    } else {
      const responses = new Map<string, unknown>([
        [`/api/competitions/${competition.id}`, competition],
        [`/api/competitions/${competition.id}/categories`, categories],
        [`/api/competitions/${competition.id}/problems`, problems],
        [`/api/competitors/${scorecardCompetitor.id}`, scorecardCompetitor],
        [`/api/competitors/${scorecardCompetitor.id}/ticks`, scorecardTicks],
        [`/api/competitors/${scorecardCompetitor.id}/points`, pointValues],
      ]);
      if (!responses.has(path)) {
        throw new Error(`Unexpected API request: ${path}`);
      }
      if (path.startsWith("/api/competitors/")) {
        expect(assigned).toBe(true);
      }
      await route.fulfill({ json: responses.get(path) });
    }
  });
  return {
    exchanges: () => exchanges,
    completions: () => completions,
    failWith: (value: typeof failure) => {
      failure = value;
    },
  };
}

async function fillRegistration(page: Page, basic: boolean) {
  await page
    .getByRole("textbox", { name: basic ? "Name" : "Name *", exact: true })
    .fill("Alice");
  if (basic) {
    await page
      .getByRole("combobox", { name: "Category", exact: true })
      .selectOption(String(categories[0].id));
  } else {
    await page
      .getByRole("combobox", { name: "Category *", exact: true })
      .click();
    await page.getByRole("option").first().click();
  }
}

for (const basic of [false, true]) {
  const prefix = basic ? "/failsafe" : "";
  test(`${basic ? "basic" : "standard"} dynamic registration reuses the named Strict session and requires submission`, async ({
    page,
  }) => {
    const calls = await mockRegistration(page, true);
    await page.route("https://camera.example.invalid/", (route) =>
      route.fulfill({
        contentType: "text/html",
        body: `<a href="http://localhost:4175${prefix}/register#grant=${grant}">Scanned registration</a>`,
      }),
    );
    await page.goto("https://camera.example.invalid/");
    await page.getByRole("link", { name: "Scanned registration" }).click();
    await expect(
      page.getByText("Linking registration to recipient@example.invalid", {
        exact: true,
      }),
    ).toBeVisible();
    await expect(
      page.locator("wa-callout").filter({
        hasText: "Linking registration to recipient@example.invalid",
      }),
    ).toHaveAttribute("variant", "neutral");
    await expect(
      page.getByRole("heading", { name: competition.name }),
    ).toBeVisible();
    await expect(page).toHaveURL(`http://localhost:4175${prefix}/register`);
    expect(calls.completions()).toBe(0);
    await fillRegistration(page, basic);
    await page.clock.runFor(31_000);
    await page.getByRole("button", { name: "Register", exact: true }).click();
    await page.waitForURL(`${prefix}/scorecards/${scorecardCompetitor.id}`);
    expect(calls.exchanges()).toBe(1);
    expect(calls.completions()).toBe(1);
    await page.goto(`${prefix}/register#grant=${grant}`);
    await expect(
      page
        .locator("wa-callout")
        .filter({ hasText: "already registered for this competition" }),
    ).toBeVisible();
    await expect(
      page.getByRole("textbox", {
        name: basic ? "Name" : "Name *",
        exact: true,
      }),
    ).toHaveCount(0);
    expect(calls.completions()).toBe(1);
  });

  test(`${basic ? "basic" : "standard"} dynamic capacity failure is clear and never claims a ticket`, async ({
    page,
  }) => {
    const calls = await mockRegistration(page, false, "complete");
    await page.goto(`${prefix}/register#grant=${grant}`);
    await fillRegistration(page, basic);
    await page.getByRole("button", { name: "Register", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText(
      "500 registered competitors",
    );
    expect(calls.completions()).toBe(1);
    calls.failWith("generic");
    await page.getByRole("button", { name: "Register", exact: true }).click();
    await expect(page.locator("wa-toast-item")).toContainText(
      "Registration failed. Check your details and try again.",
    );
    await expect(
      page.getByRole("textbox", {
        name: basic ? "Name" : "Name *",
        exact: true,
      }),
    ).toBeEnabled();
    calls.failWith("duplicate");
    await page.getByRole("button", { name: "Register", exact: true }).click();
    await expect(
      page
        .locator("wa-callout")
        .filter({ hasText: "already registered for this competition" }),
    ).toBeVisible();
    await expect(
      page.getByRole("textbox", {
        name: basic ? "Name" : "Name *",
        exact: true,
      }),
    ).toHaveCount(0);
    expect(calls.completions()).toBe(3);
  });
}

test("multiple anonymous browsers can use the same registration QR independently", async ({
  browser,
}) => {
  const first = await browser.newContext();
  const second = await browser.newContext();
  try {
    for (const context of [first, second]) {
      const page = await context.newPage();
      const calls = await mockRegistration(page);
      await page.goto(`http://localhost:4175/register#grant=${grant}`);
      await expect(
        page.getByRole("heading", { name: competition.name, exact: true }),
      ).toBeVisible();
      await fillRegistration(page, false);
      await page.getByRole("button", { name: "Register", exact: true }).click();
      await page.waitForURL(
        `http://localhost:4175/scorecards/${scorecardCompetitor.id}`,
      );
      expect(calls.completions()).toBe(1);
    }
  } finally {
    await first.close();
    await second.close();
  }
});

test("registration confirmation expires independently and reload requires rescanning", async ({
  page,
}) => {
  const calls = await mockRegistration(page);
  await page.goto(`/register#grant=${grant}`);
  await expect(
    page.getByRole("button", { name: "Register", exact: true }),
  ).toBeVisible();
  await page.clock.runFor(901_000);
  await expect(page.getByRole("alert")).toContainText(
    "confirmation has expired",
  );
  await expect(
    page.getByRole("button", { name: "Register", exact: true }),
  ).toBeDisabled();
  await page.reload();
  await expect(page.getByRole("alert")).toContainText("scan it again");
  expect(calls.exchanges()).toBe(1);
  expect(calls.completions()).toBe(0);
});

test("invalid original registration does not show a form", async ({ page }) => {
  const calls = await mockRegistration(page, false, "exchange");
  await page.goto(`/register#grant=${grant}`);
  await expect(page.getByRole("alert")).toContainText(
    "invalid, expired or unavailable",
  );
  expect(calls.completions()).toBe(0);
});

test("cancel discards registration and a same-document rescan strips credentials again", async ({
  page,
}) => {
  const calls = await mockRegistration(page);
  await page.goto(`/register#grant=${grant}`);
  await expect(
    page.getByRole("button", { name: "Register", exact: true }),
  ).toBeVisible();
  await page.evaluate((token) => {
    location.hash = `grant=${token}`;
  }, grant);
  await expect(page).toHaveURL("http://localhost:4175/register");
  await expect.poll(calls.exchanges).toBe(2);
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  await page.waitForURL("http://localhost:4175/");
  expect(calls.completions()).toBe(0);
  await page.goto("/register");
  await expect(page.getByRole("alert")).toContainText("scan it again");
  const storage = await page.evaluate(() =>
    JSON.stringify([localStorage, sessionStorage]),
  );
  expect(storage).not.toContain(grant);
  expect(storage).not.toContain(`completion-${identity.id}`);
});

test("registrations omit manual QR issuance and preview the printed ticket in a dialog", async ({
  page,
}) => {
  let issues = 0;
  await page.clock.install({ time: now });
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(
      /^\/admin(?=\/api\/)/,
      "",
    );
    if (path === `/api/competitions/${competition.id}/registration`) {
      expect(request.method()).toBe("POST");
      issues++;
      await route.fulfill({
        json: {
          token: `${grant}-${issues}`,
          expiresAt: new Date(
            (await page.evaluate(() => Date.now())) + 30_000,
          ).toISOString(),
        },
      });
    } else {
      const responses = new Map<string, unknown>([
        [
          "/api/auth/identity",
          { ...identity, email: "organizer@example.invalid" },
        ],
        [
          "/api/identities/self",
          {
            id: "00000000-0000-4000-8000-000000000001",
            username: "Organizer",
            admin: false,
            organizers: [],
          },
        ],
        [`/api/competitions/${competition.id}`, competition],
        [
          `/api/competitions/${competition.id}/tickets`,
          [
            {
              id: "00000000-0000-4000-8000-000000000003",
              competitionId: competition.id,
              number: 1,
              registrationCode: "12345678",
              createdAt: now.toISOString(),
              competitorId: scorecardCompetitor.id,
              claimedAt: now.toISOString(),
            },
          ],
        ],
        [`/api/competitions/${competition.id}/competitors`, []],
        [`/api/competitions/${competition.id}/categories`, categories],
        [`/api/competitions/${competition.id}/devices`, []],
      ]);
      if (!responses.has(path)) {
        throw new Error(`Unexpected admin request: ${path}`);
      }
      await route.fulfill({ json: responses.get(path) });
    }
  });
  await page.goto(
    `http://localhost:4174/admin/competitions/${competition.id}/tickets`,
  );
  await expect(
    page.getByText("of a maximum 500 registered", {
      exact: false,
    }),
  ).toBeVisible();
  expect(issues).toBe(0);
  await expect(
    page.getByRole("button", { name: "Generate registration QR", exact: true }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("heading", { name: "Dynamic registration", exact: true }),
  ).toHaveCount(0);
  await page.locator("button.ticket-code").click();
  const preview = page.locator('wa-dialog[label="Printed ticket preview"]');
  await expect(
    preview.getByRole("heading", { name: competition.name, exact: true }),
  ).toBeVisible();
  await expect(preview.locator(".ticket-number")).toHaveText("#000001");
  await expect(preview.locator("[data-qr-value]")).toHaveAttribute(
    "data-qr-value",
    "http://localhost:4174/12345678",
  );
  await expect(preview.locator("svg image.logo")).toHaveCount(1);
  await expect(preview).toContainText("using your registration code:");
  await expect(preview).not.toContainText("secret");
  await expect(preview.locator(".scan-hint")).toContainText("Scan me!");
  await expect(preview.locator(".scan-hint")).toHaveCSS(
    "font-family",
    /Caveat/,
  );
  await expect(preview.locator(".scan-hint span")).toHaveCSS(
    "writing-mode",
    "horizontal-tb",
  );
  const qrBox = await preview.locator("[data-qr-value]").boundingBox();
  expect(qrBox!.height).toBeGreaterThan(60);
  expect(qrBox!.height).toBeLessThan(90);
  const codeBox = await preview.locator(".code").boundingBox();
  const instructionsBox = await preview.locator(".link").boundingBox();
  const bottomBox = await preview.locator(".bottom").boundingBox();
  const rowGap = await preview
    .locator(".paper .left")
    .evaluate(
      (element) =>
        parseFloat(getComputedStyle(element).gap) *
        (element.getBoundingClientRect().width /
          (element as HTMLElement).offsetWidth),
    );
  expect(
    bottomBox!.y - instructionsBox!.y - instructionsBox!.height,
  ).toBeCloseTo(rowGap, 1);
  const hintBox = await preview.locator(".scan-hint").boundingBox();
  expect(
    Math.abs(
      codeBox!.y + codeBox!.height / 2 - hintBox!.y - hintBox!.height / 2,
    ),
  ).toBeLessThan(1);
  await expect(preview).toHaveJSProperty("lightDismiss", true);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.evaluate(() => {
    document.documentElement.classList.remove("wa-light");
    document.documentElement.classList.add("wa-dark");
  });
  await expect
    .poll(async () =>
      preview
        .locator(".paper")
        .evaluate(
          (element) =>
            element.getBoundingClientRect().width <=
            element.parentElement!.clientWidth + 1,
        ),
    )
    .toBe(true);
  await expect(preview.locator(".paper")).toHaveCSS("color-scheme", "light");
  await expect(preview.locator(".paper")).toHaveCSS(
    "background-color",
    "rgba(0, 0, 0, 0)",
  );
  await expect(preview.locator(".paper section")).toHaveCSS(
    "background-color",
    "rgb(255, 255, 255)",
  );
  await expect(preview.locator(".paper section")).not.toHaveCSS(
    "border-top-left-radius",
    "0px",
  );
  await expect(preview.locator(".viewport")).not.toHaveCSS("height", "0px");
  await page.screenshot({
    path: ".local/printed-ticket-preview.png",
    fullPage: true,
    animations: "disabled",
  });
  await preview
    .getByRole("button", { name: "Close preview", exact: true })
    .click();
  await page.clock.runFor(350);
  await expect(preview).toHaveJSProperty("open", false);
  await page.locator("button.ticket-code").click();
  await page.mouse.click(1, 1);
  await page.clock.runFor(350);
  await expect(preview).toHaveJSProperty("open", false);
  expect(issues).toBe(0);
});
