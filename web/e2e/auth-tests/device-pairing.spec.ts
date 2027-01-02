import { expect, test, type Page } from "@playwright/test";
import { competition, now } from "../scripts/www-sample-data.mjs";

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

test("pairing stays on separate kiosk, resumes, names and remotely revokes manual issuance", async ({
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
  let issues = 0;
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
      if (request.method() === "POST") {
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
    } else if (path === `/api/competitions/${competition.id}/registration`) {
      issues++;
      await route.fulfill({
        json: {
          token: `fictional-grant-${issues}`,
          expiresAt: new Date(now.getTime() + 30000).toISOString(),
        },
      });
    } else {
      throw new Error(`Unexpected kiosk API: ${path}`);
    }
  });
  await organizer.route("**/api/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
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
      await route.fulfill({ json: competition });
    } else if (path === `/api/competitions/${competition.id}/devices`) {
      if (request.method() === "POST") {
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
    "ABCD·EFGH",
  );
  await expect(
    kiosk.getByRole("heading", { name: "Pair this kiosk", exact: true }),
  ).toBeVisible();
  await expect(
    kiosk.getByText("Waiting for pairing", { exact: true }),
  ).toBeVisible();
  await expect(kiosk.getByRole("status", { name: "Pairing code" })).toHaveCSS(
    "box-shadow",
    "none",
  );
  expect(starts).toBe(1);
  await organizer.goto(
    `http://localhost:4174/admin/competitions/${competition.id}/devices`,
  );
  await organizer
    .getByRole("textbox", { name: "Pairing code" })
    .fill("ABCDEFGH");
  await organizer
    .getByRole("textbox", { name: "Device name" })
    .fill("Entrance iPad");
  await organizer
    .getByRole("button", { name: "Approve registration kiosk" })
    .click();
  await expect(
    organizer.getByText("Registration kiosk paired.", { exact: true }),
  ).toContainText("Registration kiosk paired");
  await kiosk.clock.runFor(3500);
  await expect(
    kiosk.getByRole("heading", { name: competition.name, exact: true }),
  ).toBeVisible();
  await kiosk.reload();
  await expect(
    kiosk.getByRole("heading", { name: competition.name, exact: true }),
  ).toBeVisible();
  expect(starts).toBe(1);
  await kiosk
    .getByRole("button", { name: "Generate registration QR", exact: true })
    .click();
  await expect(kiosk.locator("[data-qr-value]")).toHaveAttribute(
    "data-qr-value",
    "http://localhost:4175/register#grant=fictional-grant-1",
  );
  await kiosk.clock.runFor(5000);
  await expect(kiosk.locator("[data-qr-value]")).toHaveAttribute(
    "data-qr-value",
    "http://localhost:4175/register#grant=fictional-grant-1",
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
  await organizer.getByRole("button", { name: "Save name" }).click();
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
  await kioskContext.close();
  await organizerContext.close();
});

test("personal browser rejection preserves its session without pairing or reset", async ({
  page,
}) => {
  await prepare(page);
  let starts = 0;
  let resets = 0;
  await page.route("**/api/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (path === "/api/auth/identity") {
      await route.fulfill({
        json: { ...identity, email: "personal@example.invalid" },
      });
    } else if (path === "/api/devices/pairing") {
      if (request.method() === "GET") {
        await route.fulfill({ status: 404 });
      } else {
        starts++;
        await route.fulfill({
          status: 409,
          json: { code: "dedicated_device_required" },
        });
      }
    } else if (path === "/api/auth/logout") {
      resets++;
      await route.fulfill({ status: 204 });
    } else {
      throw new Error(`Unexpected personal browser API: ${path}`);
    }
  });
  await page.goto("http://localhost:4175/kiosk");
  expect(starts).toBe(0);
  await expect(page.locator("wa-callout")).toContainText(
    "already signed in and cannot be used as a kiosk",
  );
  expect(starts).toBe(0);
  await expect(
    page.getByRole("button", { name: "Reset this device" }),
  ).toHaveCount(0);
  expect(resets).toBe(0);
  await expect(page).toHaveURL("http://localhost:4175/kiosk");
});
