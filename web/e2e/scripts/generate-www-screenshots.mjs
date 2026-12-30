import { chromium } from "@playwright/test";
import { mkdir } from "node:fs/promises";
import {
  categories,
  competition,
  now,
  pointValues,
  problems,
  scorecardCompetitor,
  scorecardTicks,
  scoreboard,
  ticks,
} from "./www-sample-data.mjs";

const adminUrl = process.env.ADMIN_URL ?? "http://localhost:4174";
const scorecardUrl = process.env.SCORECARD_URL ?? "http://localhost:4175";
const output = new URL("../../www/public/screenshots/", import.meta.url);
await mkdir(output, { recursive: true });

const browser = await chromium.launch();
try {
  const context = await browser.newContext({
    colorScheme: "light",
    deviceScaleFactor: 2,
    locale: "en-US",
    timezoneId: "UTC",
  });

  await context.addInitScript(() => {
    window.EventSource = class extends EventTarget {
      readyState = 1;
      constructor() {
        super();
        setTimeout(() => this.onopen?.(new Event("open")), 0);
      }
      close() {
        this.readyState = 2;
      }
    };
  });

  const responses = new Map([
    [
      "/api/auth/identity",
      {
        id: "00000000-0000-4000-8000-000000000001",
        email: "demo@example.com",
        createdAt: "2026-01-01T00:00:00Z",
      },
    ],
    [
      "/api/identities/self",
      {
        id: "00000000-0000-4000-8000-000000000001",
        username: "Demo organizer",
        admin: false,
        organizers: [],
      },
    ],
    [`/api/competitions/${competition.id}`, competition],
    [`/api/competitions/${competition.id}/categories`, categories],
    [`/api/competitions/${competition.id}/problems`, problems],
    [`/api/competitions/${competition.id}/ticks`, ticks],
    [`/api/competitions/${competition.id}/scoreboard`, scoreboard],
    [
      `/api/codes/${scorecardCompetitor.registrationCode}/ticket`,
      {
        id: scorecardCompetitor.id,
        competitionId: scorecardCompetitor.competitionId,
        registrationCode: scorecardCompetitor.registrationCode,
        competitorId: scorecardCompetitor.id,
        createdAt: scorecardCompetitor.entered,
        claimedAt: scorecardCompetitor.entered,
      },
    ],
    [`/api/competitors/${scorecardCompetitor.id}`, scorecardCompetitor],
    [`/api/competitors/${scorecardCompetitor.id}/ticks`, scorecardTicks],
    [`/api/competitors/${scorecardCompetitor.id}/points`, pointValues],
  ]);

  await context.route("**/api/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (!responses.has(path)) {
      throw new Error(`Unexpected screenshot API request: ${path}`);
    }
    await route.fulfill({ json: responses.get(path) });
  });

  const capture = async (url, viewport, ready, filename) => {
    const page = await context.newPage();
    const errors = [];
    page.on("pageerror", (error) => errors.push(error));
    await page.setViewportSize(viewport);
    await page.clock.setFixedTime(now);
    await page.goto(url);
    await ready(page);
    await page.evaluate(async () => {
      await document.fonts.ready;
      await Promise.all(
        [...document.querySelectorAll("wa-icon")].map(
          (icon) => icon.updateComplete,
        ),
      );
      await Promise.all(
        document.getAnimations({ subtree: true }).map((animation) => {
          if (animation.effect?.getTiming().iterations !== Infinity) {
            return animation.finished.catch(() => undefined);
          }
        }),
      );
    });
    if (errors.length > 0) {
      throw new AggregateError(errors, `Failed to render ${url}`);
    }
    await page.screenshot({
      path: new URL(filename, output).pathname,
      type: "jpeg",
      quality: 90,
      animations: "disabled",
      style: ".tsqd-open-btn-container { visibility: hidden; }",
    });
    await page.close();
  };

  await capture(
    `${adminUrl}/admin/competitions/${competition.id}/results`,
    { width: 1366, height: 1024 },
    (page) => page.getByText(scoreboard[0].name, { exact: true }).waitFor(),
    "admin-results.jpg",
  );
  await capture(
    `${scorecardUrl}/${scorecardCompetitor.registrationCode}`,
    { width: 390, height: 844 },
    (page) =>
      page.getByRole("region", { name: "Problem 1", exact: true }).waitFor(),
    "scorecard.jpg",
  );
} finally {
  await browser.close();
}
