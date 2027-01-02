import { expect, test, type Page } from "@playwright/test";
import { competition, categories, now } from "../scripts/www-sample-data.mjs";

const code = "ABCDEFGH";
const identity = {
  id: "00000000-0000-4000-8000-000000000001",
  createdAt: now.toISOString(),
};
const expiresAt = new Date(now.getTime() + 300_000).toISOString();
const secret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";

async function prepare(page: Page) {
  await page.clock.install({ time: now });
  await page.addInitScript(() => {
    Object.assign(window, { kioskWakeRequests: 0, kioskWakeReleases: 0 });
    Object.defineProperty(navigator, "wakeLock", {
      value: {
        request: async () => {
          const state = window as unknown as {
            kioskWakeRequests: number;
            kioskWakeReleases: number;
          };
          state.kioskWakeRequests++;
          const lock = new EventTarget();
          Object.assign(lock, {
            release: async () => {
              state.kioskWakeReleases++;
              lock.dispatchEvent(new Event("release"));
            },
          });
          return lock;
        },
      },
    });
    const streams: EventSource[] = [];
    Object.assign(window, { registrationStreams: streams });
    window.EventSource = class extends EventTarget {
      static CLOSED = 2;
      readyState = 1;
      timer?: ReturnType<typeof setInterval>;
      onerror: (() => void) | null = null;
      constructor(url: string) {
        super();
        if (url.endsWith("/registration/stream")) {
          streams.push(this as unknown as EventSource);
          let issued = 0;
          const send = () => {
            this.dispatchEvent(
              new MessageEvent("grant", {
                data: JSON.stringify({
                  token: `fictional-grant-${++issued}`,
                  expiresAt: new Date(Date.now() + 30000).toISOString(),
                }),
              }),
            );
          };
          setTimeout(send, 0);
          this.timer = setInterval(send, 5000);
        }
        this.addEventListener("error", () => this.onerror?.());
      }
      close() {
        this.readyState = 2;
        clearInterval(this.timer);
      }
    } as unknown as typeof EventSource;
  });
}

test("pairing stays on separate kiosk, resumes, names and remotely revokes rotating issuance", async ({
  browser,
}) => {
  const kioskContext = await browser.newContext();
  const organizerContext = await browser.newContext();
  const kiosk = await kioskContext.newPage();
  const organizer = await organizerContext.newPage();
  let started = false;
  let paired = false;
  let revoked = false;
  let starts = 0;
  let approvals = 0;
  let name = "Entrance iPad";
  const device = () => ({
    identityId: identity.id,
    competitionId: competition.id,
    competitionName: competition.name,
    name,
    createdAt: now.toISOString(),
    expiresAt: new Date(now.getTime() + 3_600_000).toISOString(),
    active: !revoked,
    ...(revoked ? { revokedAt: now.toISOString() } : {}),
  });
  await prepare(kiosk);
  await prepare(organizer);
  await kiosk.route("**/api/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    expect((await request.allHeaders()).authorization).toBeUndefined();
    expect(request.url()).not.toContain(code);
    if (path === "/api/auth/identity") {
      await route.fulfill(started ? { json: identity } : { status: 401 });
    } else if (path === "/api/devices/pairing") {
      if (request.method() === "DELETE") {
        paired = revoked = false;
        await route.fulfill({ status: 204 });
      } else if (request.method() === "POST") {
        starts++;
        started = true;
        await route.fulfill({
          json: { code, expiresAt },
          headers: {
            "Set-Cookie": `__Host-session=${secret}; Secure; HttpOnly; SameSite=Strict; Path=/; Max-Age=31536000`,
          },
        });
      } else {
        await route.fulfill(
          started
            ? { json: { expiresAt, ...(paired ? { device: device() } : {}) } }
            : { status: 403 },
        );
      }
    } else {
      if (path === "/api/auth/logout") {
        started = paired = revoked = false;
        await route.fulfill({
          status: 204,
          headers: {
            "Set-Cookie":
              "__Host-session=; Secure; HttpOnly; SameSite=Strict; Path=/; Max-Age=0",
          },
        });
      } else {
        throw new Error(`Unexpected kiosk API: ${path}`);
      }
    }
  });
  await organizer.route("**/api/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(
      /^\/admin(?=\/api\/)/,
      "",
    );
    expect((await request.allHeaders()).authorization).toBeUndefined();
    if (path === "/api/auth/identity") {
      await route.fulfill({
        json: { ...identity, email: "organizer@example.invalid" },
      });
    } else if (path === "/api/identities/self") {
      await route.fulfill({
        json: {
          id: "00000000-0000-4000-8000-000000000001",
          username: "Organizer",
          admin: false,
          organizers: [],
        },
      });
    } else if (path === `/api/competitions/${competition.id}`) {
      await route.fulfill({
        json: { ...competition, gracePeriod: 300_000_000_000 },
      });
    } else if (path === `/api/competitions/${competition.id}/categories`) {
      await route.fulfill({ json: categories });
    } else if (path === `/api/competitions/${competition.id}/tickets`) {
      await route.fulfill({ json: [] });
    } else if (path === `/api/competitions/${competition.id}/devices`) {
      if (request.method() === "POST") {
        if (++approvals === 1) {
          await route.fulfill({ status: 400 });
          return;
        }
        expect(request.postDataJSON()).toEqual({
          code: "ABCDEFGH",
          name: "Entrance iPad",
        });
        paired = true;
        await route.fulfill({ status: 204 });
      } else {
        await route.fulfill({ json: paired ? [device()] : [] });
      }
    } else if (path.endsWith(`/devices/${identity.id}`)) {
      if (request.method() === "PATCH") {
        name = request.postDataJSON().name;
      } else {
        expect(request.method()).toBe("DELETE");
        revoked = true;
      }
      await route.fulfill({ status: 204 });
    } else {
      throw new Error(`Unexpected organizer API: ${path}`);
    }
  });
  await kiosk.goto("http://localhost:4175/kiosk");
  await expect(kiosk.getByRole("status", { name: "Pairing code" })).toHaveText(
    "ABCD-EFGH",
  );
  await expect(kiosk.locator("wa-breadcrumb")).toHaveCount(0);
  await expect(
    kiosk.getByRole("heading", {
      name: "Set up a registration kiosk",
      exact: true,
    }),
  ).toHaveCount(0);
  await expect(kiosk.locator("wa-callout[variant='neutral']")).toContainText(
    "Add kiosk",
  );
  await expect(
    kiosk.getByText("Waiting for organizer approval…", { exact: true }),
  ).toHaveCount(0);
  await expect(kiosk.locator("wa-progress-bar")).toHaveCount(0);
  const logoBox = await kiosk
    .getByRole("link", { name: "ClimbLive home", exact: true })
    .boundingBox();
  const pairingCode = kiosk.getByRole("status", { name: "Pairing code" });
  const pairingBox = await pairingCode.boundingBox();
  expect(Math.abs(logoBox!.x - pairingBox!.x)).toBeLessThan(1);
  await expect(pairingCode).toHaveCSS("box-shadow", "none");
  const labelBox = await kiosk
    .locator('label[for="pairing-code"]')
    .boundingBox();
  expect(labelBox!.y + labelBox!.height).toBeLessThan(pairingBox!.y);
  const headingBox = await kiosk
    .getByRole("heading", { name: "Pair registration kiosk", exact: true })
    .boundingBox();
  expect(headingBox!.y).toBeLessThan(100);
  const instructionsBox = await kiosk
    .locator("wa-callout[variant='neutral']")
    .boundingBox();
  expect(
    instructionsBox!.y - headingBox!.y - headingBox!.height,
  ).toBeGreaterThanOrEqual(16);
  expect(starts).toBe(1);
  await organizer.goto(
    `http://localhost:4174/admin/competitions/${competition.id}/devices`,
  );
  await organizer
    .getByRole("button", { name: "Add kiosk", exact: true })
    .click();
  await expect(
    organizer.getByRole("textbox", { name: "Device name" }),
  ).toHaveValue("Entrance iPad");
  await organizer
    .getByRole("textbox", { name: "Pairing code" })
    .fill("ABCDEFGH");
  await organizer
    .getByRole("textbox", { name: "Device name" })
    .fill("Entrance iPad");
  await organizer.getByRole("button", { name: "Pair", exact: true }).click();
  await expect(organizer.getByRole("alert")).toContainText("Pairing failed.");
  await organizer.getByRole("button", { name: "Pair", exact: true }).click();
  await expect(
    organizer.getByText("Registration kiosk paired.", { exact: true }),
  ).toContainText("Registration kiosk paired");
  await kiosk.clock.runFor(3500);
  await kiosk.getByRole("button", { name: "Not now", exact: true }).click();
  await expect(
    kiosk.getByRole("heading", { name: competition.name, exact: true }),
  ).toBeVisible();
  await kiosk.reload();
  await expect(
    kiosk.getByRole("dialog", { name: "Use fullscreen mode", exact: true }),
  ).toHaveCount(0);
  await expect(
    kiosk.getByRole("heading", { name: competition.name, exact: true }),
  ).toBeVisible();
  expect(starts).toBe(1);
  await expect(kiosk.locator("[data-qr-value]")).toHaveAttribute(
    "data-qr-value",
    "http://localhost:4175/register#grant=fictional-grant-1",
  );
  await kiosk.getByRole("button", { name: "Close kiosk", exact: true }).click();
  const closeDialog = kiosk.locator('wa-dialog[label="Close kiosk?"]');
  await expect(closeDialog).toContainText(
    "This kiosk will stop registering competitors",
  );
  await expect(closeDialog.locator("wa-callout")).toHaveCount(0);
  await closeDialog
    .getByRole("button", { name: "Cancel", exact: true })
    .click();
  await kiosk.clock.runFor(5000);
  await expect(kiosk.locator("[data-qr-value]")).toHaveAttribute(
    "data-qr-value",
    "http://localhost:4175/register#grant=fictional-grant-2",
  );
  await organizer
    .getByRole("button", { name: "Actions for Entrance iPad" })
    .click();
  await organizer
    .getByRole("menuitem", { name: "Rename", exact: true })
    .click();
  await organizer
    .locator('wa-dialog[label="Rename kiosk"]')
    .getByRole("textbox", { name: "Device name" })
    .fill("Front desk");
  await organizer.getByRole("button", { name: "Save", exact: true }).click();
  await expect(
    organizer.getByRole("cell", { name: "Front desk", exact: true }),
  ).toBeVisible();
  await organizer
    .getByRole("button", { name: "Actions for Front desk" })
    .click();
  await organizer
    .getByRole("menuitem", { name: "Revoke", exact: true })
    .click();
  await organizer
    .locator('wa-dialog[label="Revoke kiosk"]')
    .getByRole("button", { name: "Revoke", exact: true })
    .click();
  await expect(organizer.getByText("Revoked", { exact: true })).toBeVisible();
  await kiosk.clock.runFor(3500);
  await expect(
    kiosk.getByText(
      "This kiosk is no longer active. Ask the organizer for help.",
    ),
  ).toBeVisible();
  await expect(
    kiosk.getByRole("button", {
      name: "Generate registration QR",
      exact: true,
    }),
  ).toHaveCount(0);
  await expect(kiosk.locator("[data-qr-value]")).toHaveCount(0);
  expect(
    await kiosk.evaluate(() =>
      (
        window as unknown as { registrationStreams: EventSource[] }
      ).registrationStreams.every((stream) => stream.readyState === 2),
    ),
  ).toBe(true);
  await kiosk.getByRole("button", { name: "Pair again", exact: true }).click();
  await expect(kiosk.getByRole("status", { name: "Pairing code" })).toHaveText(
    "ABCD-EFGH",
  );
  expect(starts).toBe(2);
  paired = true;
  await kiosk.clock.runFor(3500);
  await kiosk.getByRole("button", { name: "Close kiosk", exact: true }).click();
  await closeDialog
    .getByRole("button", { name: "Close kiosk", exact: true })
    .click();
  await expect.poll(() => starts).toBe(3);
  await organizer.clock.setSystemTime(
    new Date(new Date(competition.timeEnd).getTime() - 299_999),
  );
  await organizer.clock.runFor(1000);
  await expect(
    organizer.getByText("Registration closes within five minutes.", {
      exact: false,
    }),
  ).toBeVisible();
  await organizer.clock.runFor(300_000);
  await expect(
    organizer.getByText("All categories have ended.", { exact: false }),
  ).toBeVisible();
  await kioskContext.close();
  await organizerContext.close();
});

test("personal browsers can pair as kiosks without signing out or resetting", async ({
  page,
}) => {
  await prepare(page);
  let starts = 0;
  let resets = 0;
  let named = true;
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (path === "/api/auth/identity") {
      await route.fulfill({
        json: {
          ...identity,
          ...(named ? { email: "personal@example.invalid" } : {}),
        },
      });
    } else if (path === "/api/devices/pairing") {
      if (request.method() === "GET") {
        await route.fulfill({ status: 404 });
      } else {
        starts++;
        await route.fulfill({ json: { code, expiresAt } });
      }
    } else if (path === "/api/auth/logout") {
      resets++;
      await route.fulfill({ status: 204 });
    } else if (path === "/api/scorecards") {
      await route.fulfill({ json: [] });
    } else {
      throw new Error(`Unexpected personal browser API: ${path}`);
    }
  });
  await page.goto("http://localhost:4175/kiosk");
  await expect(page.getByRole("status", { name: "Pairing code" })).toHaveText(
    "ABCD-EFGH",
  );
  expect(starts).toBe(1);
  await expect(
    page.getByRole("button", { name: "Sign out", exact: true }),
  ).toBeVisible();
  expect(resets).toBe(0);
  await expect(page).toHaveURL("http://localhost:4175/kiosk");
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  const signOut = page.locator('wa-dialog[label="Sign out?"]');
  await expect(signOut).toContainText("personal@example.invalid");
  await signOut.getByRole("button", { name: "Cancel", exact: true }).click();
  expect(resets).toBe(0);
  named = false;
  await page.reload();
  await expect(page.getByRole("status", { name: "Pairing code" })).toHaveText(
    "ABCD-EFGH",
  );
  expect(starts).toBe(2);
  expect(resets).toBe(0);
});

test("kiosk clears disconnected, stale and expired codes, reconnects and cleans up on resume and unmount", async ({
  page,
}) => {
  await prepare(page);
  await page.route("**/api/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === "/api/auth/identity") {
      await route.fulfill({ json: identity });
    } else if (path === "/api/devices/pairing") {
      await route.fulfill({
        json: {
          expiresAt,
          device: {
            identityId: identity.id,
            competitionId: competition.id,
            competitionName: competition.name,
            name: "Entrance iPad",
            createdAt: now.toISOString(),
            expiresAt: new Date(now.getTime() + 3600000).toISOString(),
            active: true,
          },
        },
      });
    } else if (path === "/api/scorecards") {
      await route.fulfill({ json: [] });
    } else {
      throw new Error(`Unexpected kiosk request: ${path}`);
    }
  });
  await page.goto("http://localhost:4175/kiosk");
  await page.getByRole("button", { name: "Not now", exact: true }).click();
  await page.clock.runFor(350);
  await expect(page.locator("[data-qr-value]")).toHaveCount(1);
  expect(
    await page.evaluate(
      () =>
        (window as unknown as { kioskWakeRequests: number }).kioskWakeRequests,
    ),
  ).toBe(1);
  await expect(
    page.getByRole("button", { name: "Fullscreen", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Fullscreen", exact: true }).click();
  await expect(page.locator("wa-breadcrumb")).toHaveCount(0);
  await expect
    .poll(() =>
      page
        .locator("main")
        .evaluate((element) => element === document.fullscreenElement),
    )
    .toBe(true);
  expect(
    await page.evaluate(
      () =>
        document.fullscreenElement?.querySelector(
          '[aria-label="ClimbLive home"]',
        ) === null,
    ),
  ).toBe(true);
  const fullscreenBounds = await page.locator("main").boundingBox();
  expect(fullscreenBounds!.y).toBe(0);
  expect(fullscreenBounds!.height).toBe(await page.evaluate(() => innerHeight));
  await page.screenshot({
    path: ".local/kiosk-fullscreen.png",
    animations: "disabled",
  });
  await expect(
    page.getByRole("button", { name: "Close kiosk", exact: true }),
  ).toHaveCount(0);
  await page.evaluate(() => document.exitFullscreen());
  await expect(
    page.getByRole("link", { name: "ClimbLive home", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Close kiosk", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("dialog", { name: "Use fullscreen mode", exact: true }),
  ).not.toBeVisible();
  await expect(page.locator("html")).toHaveClass(/wa-light/);
  await expect(page.locator(".controls")).toHaveCSS("gap", "4px");
  const fullscreenBox = await page
    .getByRole("button", { name: "Fullscreen", exact: true })
    .boundingBox();
  const closeBox = await page
    .getByRole("button", { name: "Close kiosk", exact: true })
    .boundingBox();
  expect(fullscreenBox!.y).toBe(closeBox!.y);
  expect(
    Math.abs(closeBox!.x - fullscreenBox!.x - fullscreenBox!.width - 4),
  ).toBeLessThan(1);
  for (const [name, width, height] of [
    ["desktop", 1280, 900],
    ["mobile", 390, 844],
    ["landscape", 844, 390],
  ] as const) {
    await page.setViewportSize({ width, height });
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= window.innerWidth,
      ),
    ).toBe(true);
    expect(
      await page.evaluate(
        () => document.documentElement.scrollHeight <= innerHeight,
      ),
    ).toBe(true);
    const qrBox = await page.locator("[data-qr-value]").boundingBox();
    expect(qrBox!.y).toBeGreaterThanOrEqual(0);
    expect(qrBox!.y + qrBox!.height).toBeLessThanOrEqual(height);
    expect(qrBox!.width).toBeCloseTo(qrBox!.height, 0);
    await page.screenshot({ path: `.local/kiosk-${name}.png`, fullPage: true });
  }
  await page.evaluate(() => {
    const streams = (
      window as unknown as { registrationStreams: EventSource[] }
    ).registrationStreams;
    streams.at(-1)!.close();
    streams.at(-1)!.dispatchEvent(new Event("error"));
  });
  await expect(page.locator("[data-qr-value]")).toHaveCount(0);
  await expect(page.locator("wa-badge")).toContainText("Reconnecting");
  await expect(
    page.locator("wa-badge").filter({ hasText: "Reconnecting" }),
  ).toHaveAttribute("variant", "warning");
  await expect(
    page.getByRole("heading", { name: competition.name, exact: true }),
  ).toBeVisible();
  await page.clock.runFor(3250);
  await expect(page.locator("[data-qr-value]")).toHaveCount(1);
  await page.context().setOffline(true);
  await expect(page.locator("[data-qr-value]")).toHaveCount(0);
  await expect(
    page.locator("wa-badge").filter({ hasText: "Offline" }),
  ).toHaveAttribute("variant", "danger");
  await expect(
    page.getByRole("heading", { name: "Scan to register", exact: true }),
  ).toBeVisible();
  await page.context().setOffline(false);
  await expect(page.locator("[data-qr-value]")).toHaveCount(1);
  await page.evaluate(() => {
    const streams = (
      window as unknown as {
        registrationStreams: (EventSource & { timer: number })[];
      }
    ).registrationStreams;
    clearInterval(streams.at(-1)!.timer);
  });
  await page.clock.runFor(10001);
  await expect(page.locator("[data-qr-value]")).toHaveCount(0);
  await page.clock.runFor(3250);
  await expect(page.locator("[data-qr-value]")).toHaveCount(1);
  await page.evaluate(() => {
    const streams = (
      window as unknown as { registrationStreams: EventSource[] }
    ).registrationStreams;
    streams.at(-1)!.dispatchEvent(
      new MessageEvent("grant", {
        data: JSON.stringify({
          token: "fictional-expired",
          expiresAt: new Date(Date.now() - 1).toISOString(),
        }),
      }),
    );
  });
  await expect(page.locator("[data-qr-value]")).toHaveCount(0);
  await page.evaluate(() => window.dispatchEvent(new Event("pagehide")));
  await page.clock.runFor(31000);
  await expect(page.locator("[data-qr-value]")).toHaveCount(0);
  await page.evaluate(() => window.dispatchEvent(new Event("pageshow")));
  await expect(page.locator("[data-qr-value]")).toHaveCount(1);
  await page.evaluate(() => {
    const streams = (
      window as unknown as { registrationStreams: EventSource[] }
    ).registrationStreams;
    streams.at(-1)!.dispatchEvent(new MessageEvent("stopped", { data: "{}" }));
  });
  await expect(page.locator("wa-badge")).toContainText("Registration stopped");
  await expect(page.locator("[data-qr-value]")).toHaveCount(0);
  await page.clock.runFor(31000);
  expect(
    await page.evaluate(() =>
      (
        window as unknown as { registrationStreams: EventSource[] }
      ).registrationStreams.every((stream) => stream.readyState === 2),
    ),
  ).toBe(true);
});
