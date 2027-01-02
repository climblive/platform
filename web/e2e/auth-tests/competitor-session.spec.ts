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

test.use({ baseURL: "http://localhost:4175" });
const secret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";
const anonymous = {
  id: "00000000-0000-4000-8000-000000000001",
  createdAt: "2026-01-01T00:00:00Z",
};

async function mockScorecard(
  page: Page,
  named = false,
  existingScorecard = false,
  full = false,
  scrubbed = false,
) {
  let active = named || existingScorecard;
  let claimed = existingScorecard;
  let anonymousPosts = 0;
  let identityReads = 0;
  let claimPosts = 0;
  let logoutPosts = 0;
  const identity = named
    ? { ...anonymous, email: "competitor@example.invalid" }
    : anonymous;
  if (active) {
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
  await page.clock.setFixedTime(now);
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
    const path = new URL(request.url()).pathname;
    const headers = await request.allHeaders();
    expect(headers.authorization).toBeUndefined();
    if (path === "/api/auth/identity") {
      identityReads++;
      if (active) {
        expect(headers.cookie).toContain(`__Host-session=${secret}`);
      }
      await route.fulfill(active ? { json: identity } : { status: 401 });
    } else if (path === "/api/auth/anonymous") {
      expect(request.method()).toBe("POST");
      expect(identityReads).toBeGreaterThan(0);
      anonymousPosts++;
      active = true;
      await route.fulfill({
        json: identity,
        headers: {
          "Set-Cookie": `__Host-session=${secret}; Secure; HttpOnly; SameSite=Strict; Path=/; Max-Age=31536000`,
        },
      });
    } else if (path === "/api/auth/logout") {
      expect(request.method()).toBe("POST");
      logoutPosts++;
      active = false;
      await route.fulfill({
        status: 204,
        headers: {
          "Set-Cookie":
            "__Host-session=; Secure; HttpOnly; SameSite=Strict; Path=/; Max-Age=0",
        },
      });
    } else if (path === "/api/scorecards") {
      await route.fulfill(
        active
          ? {
              json: claimed
                ? [
                    ...(scrubbed
                      ? [
                          {
                            ...scorecardCompetitor,
                            id: scorecardCompetitor.id + 1000,
                            competitionId:
                              "00000000-0000-4000-8000-000000000002",
                          },
                        ]
                      : []),
                    {
                      ...scorecardCompetitor,
                      ...(scrubbed ? { scrubbedAt: now.toISOString() } : {}),
                    },
                  ]
                : [],
            }
          : { status: 401 },
      );
    } else if (path === "/api/codes/12345678/ticket") {
      await route.fulfill(
        claimed
          ? { status: 400 }
          : {
              json: {
                id: "00000000-0000-4000-8000-000000000001",
                number: 1,
                competitionId: competition.id,
                registrationCode: "12345678",
                createdAt: "2026-01-01T00:00:00Z",
              },
            },
      );
    } else if (path.endsWith("/tickets/12345678:claim")) {
      expect(active).toBe(true);
      expect(headers.cookie).toContain(`__Host-session=${secret}`);
      expect(identityReads).toBeGreaterThan(1);
      claimPosts++;
      if (full) {
        await route.fulfill({
          status: 409,
          json: { code: "competition_full" },
        });
        return;
      }
      claimed = true;
      await route.fulfill({ status: 201, json: scorecardCompetitor });
    } else {
      const responses = new Map([
        [
          "/api/competitions/00000000-0000-4000-8000-000000000002",
          {
            ...competition,
            id: "00000000-0000-4000-8000-000000000002",
            name: "Earlier Competition",
            timeBegin: new Date(now.getTime() - 86_400_000).toISOString(),
          },
        ],
        [
          "/api/competitions/00000000-0000-4000-8000-000000000002/categories",
          categories.map((category) => ({
            ...category,
            competitionId: "00000000-0000-4000-8000-000000000002",
          })),
        ],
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
        if (!active) {
          await route.fulfill({ status: 401 });
          return;
        }
        expect(headers.cookie).toContain(`__Host-session=${secret}`);
      }
      await route.fulfill({ json: responses.get(path) });
    }
  });
  return {
    anonymousPosts: () => anonymousPosts,
    claims: () => claimPosts,
    logouts: () => logoutPosts,
  };
}

for (const basic of [false, true]) {
  const prefix = basic ? "/failsafe" : "";
  test(`${basic ? "basic" : "standard"} registration establishes a cookie only on submission and reopens by id`, async ({
    page,
  }) => {
    const calls = await mockScorecard(page);
    await page.goto(`${prefix}/12345678`);
    const name = page.getByRole("textbox", {
      name: basic ? "Name" : "Name *",
      exact: true,
    });
    await name.fill("Anonymous competitor");
    expect(calls.anonymousPosts()).toBe(0);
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
    await page.getByRole("button", { name: "Register", exact: true }).click();
    await page.waitForURL(`${prefix}/scorecards/${scorecardCompetitor.id}`);
    expect(calls.anonymousPosts()).toBe(1);
    expect(calls.claims()).toBe(1);
    await page.reload();
    await expect(
      basic
        ? page.getByRole("heading", { name: "Scorecard", exact: true })
        : page.getByRole("heading", {
            name: scorecardCompetitor.name,
            exact: true,
          }),
    ).toBeVisible();
    await expect(
      page
        .getByRole("banner")
        .getByRole("button", { name: "Reset device", exact: true }),
    ).toHaveCount(0);
    if (basic) {
      await page.goto("/failsafe");
    } else {
      await page.getByRole("button", { name: "Edit profile" }).click();
      await expect(
        page.getByRole("heading", { name: "Profile", exact: true }),
      ).toBeVisible();
      await expect(
        page.getByRole("heading", { name: "Advanced", exact: true }),
      ).toHaveCount(0);
      await expect(
        page.getByRole("button", { name: "Reset device", exact: true }),
      ).toBeVisible();
      await expect(
        page.getByRole("link", { name: "Your scorecards", exact: true }),
      ).toHaveCount(0);
      await page.getByRole("link", { name: "Scorecard", exact: true }).click();
      await page
        .getByRole("link", { name: "ClimbLive home", exact: true })
        .click();
    }
    await page
      .getByRole("link", { name: competition.name, exact: true })
      .click();
    await page.waitForURL(`${prefix}/scorecards/${scorecardCompetitor.id}`);
    expect(calls.anonymousPosts()).toBe(1);
    await page.goto(`${prefix}/12345678`);
    await expect(page.getByRole("alert")).toContainText(/claimed/);
    expect(calls.claims()).toBe(1);
  });

  test(`${basic ? "basic" : "standard"} external navigation resolves and shows the existing named account`, async ({
    page,
  }) => {
    const calls = await mockScorecard(page, true);
    await page.route("https://camera.example.invalid/", (route) =>
      route.fulfill({
        contentType: "text/html",
        body: `<a href="http://localhost:4175${prefix}/12345678">Scanned ticket</a>`,
      }),
    );
    await page.goto("https://camera.example.invalid/");
    await page.getByRole("link", { name: "Scanned ticket" }).click();
    await expect(
      page.getByText("Linking registration to competitor@example.invalid"),
    ).toBeVisible();
    await expect(
      page.locator("wa-callout").filter({
        hasText: "Linking registration to competitor@example.invalid",
      }),
    ).toHaveAttribute("variant", "neutral");
    expect(calls.anonymousPosts()).toBe(0);
    expect(calls.claims()).toBe(0);
    await page
      .getByRole("textbox", { name: basic ? "Name" : "Name *", exact: true })
      .fill("Named competitor");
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
    await page.getByRole("button", { name: "Register", exact: true }).click();
    await page.waitForURL(`${prefix}/scorecards/${scorecardCompetitor.id}`);
    await expect(
      basic
        ? page.getByRole("heading", { name: "Scorecard", exact: true })
        : page.getByRole("heading", {
            name: scorecardCompetitor.name,
            exact: true,
          }),
    ).toBeVisible();
    await expect(
      page
        .getByRole("banner")
        .getByRole("button", { name: "Sign out", exact: true }),
    ).toHaveCount(0);
    expect(calls.anonymousPosts()).toBe(0);
    expect(calls.claims()).toBe(1);
    await page.route("**/api/codes/87654321/ticket", (route) =>
      route.fulfill({
        json: {
          id: "00000000-0000-4000-8000-000000000002",
          number: 2,
          competitionId: competition.id,
          registrationCode: "87654321",
          createdAt: now.toISOString(),
        },
      }),
    );
    await page.goto(`${prefix}/87654321`);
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
    expect(calls.claims()).toBe(1);
    await page.goto(prefix || "/");
    const signOutButton = page.getByRole("button", {
      name: "Sign out",
      exact: true,
    });
    await signOutButton.click();
    const dialog = page.locator('wa-dialog[label="Sign out?"]');
    await expect(dialog).toContainText("competitor@example.invalid");
    await expect(
      page.getByRole("button", { name: "Reset", exact: true }),
    ).toHaveCount(0);
    await dialog.getByRole("button", { name: "Cancel", exact: true }).click();
    expect(calls.logouts()).toBe(0);
    await signOutButton.click();
    await dialog.getByRole("button", { name: "Sign out", exact: true }).click();
    await expect.poll(calls.logouts).toBe(1);
    await expect(
      page.getByRole("link", {
        name: "Register for a competition",
        exact: true,
      }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Scorecards", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByText(
        "No scorecards yet. Register for a competition to get started.",
        { exact: true },
      ),
    ).toBeVisible();
    expect(calls.logouts()).toBe(1);
    await expect(
      page.getByRole("button", { name: "Sign out", exact: true }),
    ).toHaveCount(0);
    expect(calls.anonymousPosts()).toBe(0);
  });

  test(`${basic ? "basic" : "standard"} printed tickets explain full capacity without being consumed`, async ({
    page,
  }) => {
    const calls = await mockScorecard(page, true, false, true);
    await page.goto(`${prefix}/12345678`);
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
    await page.getByRole("button", { name: "Register", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText(
      "have not been consumed",
    );
    expect(calls.claims()).toBe(1);
    await page.reload();
    await expect(
      page.getByRole("textbox", {
        name: basic ? "Name" : "Name *",
        exact: true,
      }),
    ).toBeVisible();
  });
}

test("anonymous reset lists lost scorecards and requires a second press before revoking the cookie", async ({
  page,
}) => {
  const calls = await mockScorecard(page, false, true, false, true);
  await page.goto("/");
  await expect(
    page.getByRole("link", { name: competition.name, exact: true }),
  ).toBeVisible();
  await expect(page.getByText(/Unknown Crusher/)).toBeVisible();
  await expect(
    page
      .locator(".scorecards article")
      .first()
      .getByText(scorecardCompetitor.name, { exact: true }),
  ).toHaveCount(0);
  await expect(page.locator(".scorecards a").first()).toHaveAttribute(
    "href",
    `/scorecards/${scorecardCompetitor.id}`,
  );
  await expect(page.locator(".scorecards a").last()).toHaveAttribute(
    "href",
    `/scorecards/${scorecardCompetitor.id + 1000}`,
  );
  await expect(page.getByText("13 Jun 2026", { exact: true })).toBeVisible();
  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({
    path: ".local/scorecards-mobile.png",
    fullPage: true,
    animations: "disabled",
  });
  await expect(page.locator(".admin")).toHaveCSS("text-align", "center");
  const adminLink = await page.locator(".admin").boundingBox();
  expect(844 - adminLink!.y - adminLink!.height).toBeLessThan(24);
  await page.getByRole("button", { name: "Reset device", exact: true }).click();
  await expect(page).toHaveURL("http://localhost:4175/reset");
  await expect(
    page.getByRole("heading", { name: "Reset this device?", exact: true }),
  ).toHaveCount(0);
  await expect(page.locator("wa-callout[variant='danger']")).toContainText(
    "You will lose access to every scorecard on this device permanently",
  );
  await expect(page.locator(".lost-scorecards article")).toHaveCount(2);
  await expect(page.locator("wa-dialog")).toHaveCount(0);
  await expect(page.locator("wa-callout[variant='danger']")).not.toContainText(
    "Only reset if",
  );
  const reset = page.getByRole("button", { name: "Reset", exact: true });
  await expect(page.getByRole("checkbox")).toHaveCount(0);
  await expect(reset).toBeEnabled();
  await reset.click();
  await expect(
    page.getByRole("button", { name: "Press again to confirm", exact: true }),
  ).toBeEnabled();
  expect(calls.logouts()).toBe(0);
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(page).toHaveURL("http://localhost:4175/");
  expect(calls.logouts()).toBe(0);
  await page.getByRole("button", { name: "Reset device", exact: true }).click();
  await expect(reset).toBeEnabled();
  await reset.click();
  expect(calls.logouts()).toBe(0);
  await page
    .getByRole("button", { name: "Press again to confirm", exact: true })
    .click();
  await expect(
    page.getByRole("link", {
      name: "Register for a competition",
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: competition.name, exact: true }),
  ).toHaveCount(0);
  expect(calls.anonymousPosts()).toBe(0);
  expect(calls.claims()).toBe(0);
  expect(calls.logouts()).toBe(1);
});

test("public load and noncredential scorecard links never create access", async ({
  page,
}) => {
  const calls = await mockScorecard(page);
  await page.clock.install({ time: now });
  await page.clock.pauseAt(now);
  await page.goto("/");
  await expect(page.locator(".splash-screen")).toBeVisible();
  expect(
    await page.evaluate(
      () =>
        document.elementFromPoint(16, 16)?.closest(".splash-screen") !== null,
    ),
  ).toBe(true);
  const splash = await page.locator(".splash-screen").boundingBox();
  expect(splash!.x).toBe(0);
  expect(splash!.y).toBe(0);
  expect(splash!.height).toBe(await page.evaluate(() => innerHeight));
  await page.screenshot({
    path: ".local/scorecard-splash.png",
    animations: "disabled",
  });
  await page.clock.runFor(1500);
  await page.clock.resume();
  await expect(
    page.getByRole("heading", { name: "Scorecards", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText(
      "No scorecards yet. Register for a competition to get started.",
      { exact: true },
    ),
  ).toBeVisible();
  await expect(
    page.getByRole("link", {
      name: "Register for a competition",
      exact: true,
    }),
  ).toBeVisible();
  await page
    .getByRole("link", { name: "Register for a competition", exact: true })
    .click();
  await expect(
    page.getByText("Enter the registration code from your printed ticket.", {
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Scorecards", exact: true }),
  ).toHaveAttribute("href", "/");
  await page.route("**/api/codes/87654321/ticket", (route) =>
    route.fulfill({ status: 404 }),
  );
  const codeInput = page.getByRole("textbox", {
    name: "Registration code *",
    exact: true,
  });
  await codeInput.fill("87654321");
  await expect(page.locator("wa-callout[role='alert']")).toHaveText(
    "This registration ticket is invalid or has already been claimed.",
  );
  await expect(codeInput).toHaveValue("87654321");
  await expect(page).toHaveURL("http://localhost:4175/enter");
  await page.goto(`/scorecards/${scorecardCompetitor.id}`);
  await expect(page.getByRole("alert")).toContainText(
    "cannot open this scorecard",
  );
  expect(calls.anonymousPosts()).toBe(0);
  expect(calls.claims()).toBe(0);
});
