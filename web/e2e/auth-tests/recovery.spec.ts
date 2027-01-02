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

const grant = "fictional-original-role-grant";
const secret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";
const identity = {
  id: "00000000-0000-4000-8000-000000000001",
  createdAt: "2026-01-01T00:00:00Z",
};
test.use({ baseURL: "http://localhost:4175" });

async function mockRecovery(
  page: Page,
  named = false,
  failure?: "exchange" | "complete",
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
    const url = new URL(request.url());
    const headers = await request.allHeaders();
    expect(request.url()).not.toContain(grant);
    expect(headers.referer ?? "").not.toContain(grant);
    expect(headers.authorization).toBeUndefined();
    if (url.pathname === "/api/auth/identity") {
      identityReads++;
      await route.fulfill(active ? { json: account } : { status: 401 });
    } else if (url.pathname === "/api/grants/exchange") {
      expect(request.method()).toBe("POST");
      expect(identityReads).toBeGreaterThan(0);
      expect(new URL(page.url()).hash).toBe("");
      expect(request.postDataJSON()).toEqual({ token: grant });
      if (named) {
        expect(headers.cookie).toContain(`__Host-session=${secret}`);
      }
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
            expiresAt: new Date(now.getTime() + 300_000).toISOString(),
          },
          competitorId: scorecardCompetitor.id,
          competitorName: scorecardCompetitor.name,
          competitionId: competition.id,
          competitionName: competition.name,
          identity: account,
        },
        headers: {
          "Set-Cookie": `__Host-session=${secret}; Secure; HttpOnly; SameSite=Strict; Path=/; Max-Age=31536000`,
        },
      });
    } else if (url.pathname === "/api/grants/complete") {
      expect(request.method()).toBe("POST");
      expect(headers.cookie).toContain(`__Host-session=${secret}`);
      expect(request.postDataJSON()).toEqual({
        token: `completion-${identity.id}`,
        confirmed: true,
      });
      completions++;
      if (failure === "complete") {
        await route.fulfill({ status: 409 });
        return;
      }
      assigned = true;
      await route.fulfill({ json: scorecardCompetitor });
    } else if (url.pathname === "/api/scorecards") {
      await route.fulfill(
        active
          ? { json: assigned ? [scorecardCompetitor] : [] }
          : { status: 401 },
      );
    } else {
      const responses = new Map([
        [`/api/competitions/${competition.id}`, competition],
        [`/api/competitions/${competition.id}/categories`, categories],
        [`/api/competitions/${competition.id}/problems`, problems],
        [`/api/competitors/${scorecardCompetitor.id}`, scorecardCompetitor],
        [`/api/competitors/${scorecardCompetitor.id}/ticks`, scorecardTicks],
        [`/api/competitors/${scorecardCompetitor.id}/points`, pointValues],
      ]);
      if (!responses.has(url.pathname)) {
        throw new Error(`Unexpected API request: ${url.pathname}`);
      }
      if (url.pathname.startsWith("/api/competitors/")) {
        expect(assigned).toBe(true);
      }
      await route.fulfill({ json: responses.get(url.pathname) });
    }
  });
  return { exchanges: () => exchanges, completions: () => completions };
}

for (const basic of [false, true]) {
  const prefix = basic ? "/failsafe" : "";
  test(`${basic ? "basic" : "standard"} recovery confirms an existing named identity after external Strict navigation`, async ({
    page,
  }) => {
    const calls = await mockRecovery(page, true);
    await page.route("https://camera.example.invalid/", (route) =>
      route.fulfill({
        contentType: "text/html",
        body: `<a href="http://localhost:4175${prefix}/recover#grant=${grant}">Scanned recovery</a>`,
      }),
    );
    await page.goto("https://camera.example.invalid/");
    await page.getByRole("link", { name: "Scanned recovery" }).click();
    await expect(
      page.getByText("recipient@example.invalid", { exact: true }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: competition.name }),
    ).toBeVisible();
    await expect(
      page.getByText(scorecardCompetitor.name, { exact: true }),
    ).toBeVisible();
    await expect(page.locator("article")).toHaveCount(1);
    await expect(
      page.getByRole("heading", { name: "Restore access", exact: true }),
    ).toBeVisible();
    await expect(page.locator("wa-callout[variant='warning']")).toHaveCount(0);
    await expect(page.locator("wa-callout[variant='neutral']")).toContainText(
      "Linking registration to recipient@example.invalid",
    );
    const cancelBox = await page
      .getByRole("button", { name: "Cancel", exact: true })
      .boundingBox();
    const confirmBox = await page
      .getByRole("button", { name: "Confirm and open scorecard", exact: true })
      .boundingBox();
    expect(cancelBox!.x).toBeLessThan(confirmBox!.x);
    expect(calls.exchanges()).toBe(1);
    expect(calls.completions()).toBe(0);
    await expect(page).toHaveURL(`http://localhost:4175${prefix}/recover`);
    await page
      .getByRole("button", { name: "Confirm and open scorecard" })
      .click();
    await page.waitForURL(`${prefix}/scorecards/${scorecardCompetitor.id}`);
    expect(calls.completions()).toBe(1);
  });

  test(`${basic ? "basic" : "standard"} cancellation only discards transient confirmation`, async ({
    page,
  }) => {
    const calls = await mockRecovery(page);
    await page.goto(`${prefix}/recover#grant=${grant}`);
    await page.getByRole("button", { name: "Cancel", exact: true }).click();
    await page.waitForURL(`http://localhost:4175${prefix || "/"}`);
    expect(calls.exchanges()).toBe(1);
    expect(calls.completions()).toBe(0);
    await page.goto(`${prefix}/recover`);
    await expect(page.getByRole("alert")).toContainText("scan it again");
    expect(calls.exchanges()).toBe(1);
    await page.goto(`${prefix}/recover#grant=${grant}`);
    await expect(
      page.getByRole("button", { name: "Confirm and open scorecard" }),
    ).toBeVisible();
    expect(calls.exchanges()).toBe(2);
  });
}

test("the same original grant works independently in two anonymous browsers", async ({
  browser,
}) => {
  const first = await browser.newContext();
  const second = await browser.newContext();
  try {
    for (const context of [first, second]) {
      const page = await context.newPage();
      const calls = await mockRecovery(page);
      await page.goto(`http://localhost:4175/recover#grant=${grant}`);
      await expect(
        page.getByText("this device’s current anonymous identity"),
      ).toHaveCount(0);
      await expect(page.locator("article")).toContainText(
        scorecardCompetitor.name,
      );
      expect(calls.completions()).toBe(0);
      await page
        .getByRole("button", { name: "Confirm and open scorecard" })
        .click();
      await page.waitForURL(
        `http://localhost:4175/scorecards/${scorecardCompetitor.id}`,
      );
      expect(calls.exchanges()).toBe(1);
      expect(calls.completions()).toBe(1);
    }
  } finally {
    await first.close();
    await second.close();
  }
});

test("invalid or expired exchange does not show confirmation", async ({
  page,
}) => {
  const calls = await mockRecovery(page, false, "exchange");
  await page.goto(`/recover#grant=${grant}`);
  await expect(page.locator("wa-callout[role='alert']")).toContainText(
    "invalid, expired or unavailable",
  );
  await expect(
    page.getByRole("button", { name: "Confirm and open scorecard" }),
  ).toHaveCount(0);
  expect(calls.completions()).toBe(0);
});

test("a conflicting association or changed session offers retry without silently confirming", async ({
  page,
}) => {
  const calls = await mockRecovery(page, false, "complete");
  await page.goto(`/recover#grant=${grant}`);
  await page
    .getByRole("button", { name: "Confirm and open scorecard" })
    .click();
  await expect(page.getByRole("alert")).toContainText(
    "already has another competitor",
  );
  expect(calls.completions()).toBe(1);
  await page.reload();
  await expect(page.getByRole("alert")).toContainText("scan it again");
  expect(calls.exchanges()).toBe(1);
  expect(calls.completions()).toBe(1);
});

test("organizers verify identity before generating recovery QR codes and explicitly revoke associations", async ({
  page,
}) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "clipboard", {
      value: {
        writeText: async (value: string) => {
          Object.assign(window, { copiedGrant: value });
        },
      },
    });
  });
  let issues = 0;
  let revocations = 0;
  let linked = true;
  await page.clock.install({ time: now });
  await page.addInitScript(() => {
    const streams: EventSource[] = [];
    Object.assign(window, { accessStreams: streams });
    window.EventSource = class extends EventTarget {
      readyState = 1;
      constructor() {
        super();
        streams.push(this as unknown as EventSource);
      }
      close() {
        this.readyState = 2;
      }
    } as unknown as typeof EventSource;
  });
  const accessUpdate = (
    granted: boolean,
    competitorId = scorecardCompetitor.id,
  ) =>
    page.evaluate(
      ({ granted, competitorId }) => {
        for (const stream of (
          window as unknown as { accessStreams: EventSource[] }
        ).accessStreams) {
          if (stream.readyState !== 2) {
            stream.dispatchEvent(
              new MessageEvent("COMPETITOR_ACCESS_UPDATED", {
                data: JSON.stringify({ competitorId, granted }),
              }),
            );
          }
        }
      },
      { granted, competitorId },
    );
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(
      /^\/admin(?=\/api\/)/,
      "",
    );
    if (path === `/api/competitors/${scorecardCompetitor.id}/recovery`) {
      expect(request.method()).toBe("POST");
      issues++;
      await route.fulfill({
        json: {
          token: `${grant}-${issues}`,
          expiresAt: new Date(
            (await page.evaluate(() => Date.now())) + 120_000,
          ).toISOString(),
        },
      });
    } else if (path.endsWith(`/associations/${identity.id}`)) {
      expect(request.method()).toBe("DELETE");
      revocations++;
      linked = false;
      await route.fulfill({ status: 204 });
    } else if (path.endsWith("/associations")) {
      await route.fulfill({
        json: linked ? [{ identityId: identity.id }] : [],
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
        [`/api/competitions/${competition.id}/categories`, categories],
        [`/api/competitions/${competition.id}/problems`, problems],
        [`/api/competitors/${scorecardCompetitor.id}`, scorecardCompetitor],
        [`/api/competitors/${scorecardCompetitor.id}/ticks`, scorecardTicks],
        [`/api/competitors/${scorecardCompetitor.id}/points`, pointValues],
      ]);
      if (!responses.has(path)) {
        throw new Error(`Unexpected admin request: ${path}`);
      }
      await route.fulfill({ json: responses.get(path) });
    }
  });
  await page.goto(
    `http://localhost:4174/admin/competitions/${competition.id}/competitors/${scorecardCompetitor.id}`,
  );
  await expect(
    page.getByText("Anonymous identity", { exact: false }),
  ).toBeVisible();
  linked = false;
  await accessUpdate(false);
  await expect(
    page.getByRole("heading", {
      name: "No identity associations",
      exact: true,
    }),
  ).toBeVisible();
  linked = true;
  await accessUpdate(true);
  await expect(
    page.getByText("Anonymous identity", { exact: false }),
  ).toBeVisible();
  expect(issues).toBe(0);
  await page
    .getByRole("button", { name: "Restore access", exact: true })
    .click();
  await expect(page.locator("wa-stepper")).toHaveAttribute(
    "orientation",
    "horizontal",
  );
  await expect(page.locator("wa-stepper")).toHaveAttribute("size", "s");
  await expect(
    page.getByRole("button", { name: "Continue", exact: true }),
  ).toBeEnabled();
  expect(issues).toBe(0);
  await expect(page.getByRole("checkbox")).toHaveCount(0);
  await expect(page.locator("article")).toContainText(scorecardCompetitor.name);
  await expect(page.locator("article")).toContainText(competition.name);
  await page.getByRole("button", { name: "Continue", exact: true }).click();
  const qr = page.locator("[data-qr-value]");
  await expect(qr).toHaveAttribute(
    "data-qr-value",
    `http://localhost:4174/recover#grant=${grant}-1`,
  );
  await expect(page.locator("wa-copy-button")).toHaveCount(0);
  await page
    .getByRole("button", { name: "Copy recovery link", exact: true })
    .click();
  await page.clock.runFor(1500);
  expect(
    await page.evaluate(
      () => (window as unknown as { copiedGrant: string }).copiedGrant,
    ),
  ).toBe(`http://localhost:4174/recover#grant=${grant}-1`);
  await expect(
    page.getByRole("heading", {
      name: "Restore access",
      exact: true,
    }),
  ).toBeVisible();
  await expect(page.getByRole("progressbar")).toHaveCount(0);
  await page.screenshot({
    path: ".local/recovery-page.png",
    fullPage: true,
    animations: "disabled",
  });
  await page.clock.runFor(121_000);
  await expect(page.locator("wa-callout")).toHaveCount(0);
  await expect(
    page.getByRole("img", { name: "Expired recovery QR code", exact: true }),
  ).toBeVisible();
  await expect(page.locator(".qr-content.expired")).toHaveCSS(
    "filter",
    "grayscale(1)",
  );
  await expect(
    page.getByRole("button", { name: "Copy as link", exact: true }),
  ).toHaveCount(0);
  expect(issues).toBe(1);
  await page
    .getByRole("button", { name: "Generate new recovery QR code", exact: true })
    .click();
  await expect(qr).toHaveAttribute(
    "data-qr-value",
    `http://localhost:4174/recover#grant=${grant}-2`,
  );
  expect(issues).toBe(2);
  await expect(
    page.getByRole("button", { name: "Copy recovery link", exact: true }),
  ).toBeEnabled();
  await expect(page.locator("wa-callout")).toHaveCount(0);
  await expect(
    page.getByRole("button", { name: "Done", exact: true }),
  ).toHaveCount(0);
  await accessUpdate(true, scorecardCompetitor.id + 1);
  await expect(qr).toHaveCount(1);
  await accessUpdate(false);
  await expect(qr).toHaveCount(1);
  await accessUpdate(true);
  await expect(page.locator("wa-stepper")).toHaveAttribute(
    "active",
    "complete",
  );
  await expect(page.locator("wa-callout[variant='success']")).toContainText(
    "regained access",
  );
  await expect(qr).toHaveCount(0);
  await page.getByRole("link", { name: "Competitor", exact: true }).click();
  await expect(page).toHaveURL(
    `http://localhost:4174/admin/competitions/${competition.id}/competitors/${scorecardCompetitor.id}`,
  );
  await page
    .getByRole("button", { name: "Revoke access", exact: true })
    .click();
  expect(revocations).toBe(0);
  await page
    .locator('wa-dialog[label="Revoke competitor association"]')
    .getByRole("button", { name: "Revoke access", exact: true })
    .click();
  await expect(
    page.getByRole("heading", {
      name: "No identity associations",
      exact: true,
    }),
  ).toBeVisible();
  expect(revocations).toBe(1);
});
