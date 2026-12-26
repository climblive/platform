import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import {
  MariaDbContainer,
  StartedMariaDbContainer,
} from "@testcontainers/mariadb";
import {
  GenericContainer,
  Network,
  StartedTestContainer,
  Wait,
} from "testcontainers";
import { createSamples } from "../samples";

let startedDbContainer: StartedMariaDbContainer | undefined;
let startedAppContainer: StartedTestContainer | undefined;
let samples: Awaited<ReturnType<typeof createSamples>>;
let codes: typeof samples.codes;

async function openScorecard(
  page: Page,
  name: keyof typeof samples.sessions,
  suffix = "",
  basic = false,
) {
  await page.context().addCookies([
    {
      name: "__Host-session",
      value: samples.sessions[name],
      url:
        new URL(test.info().project.use.baseURL as string).origin.replace(
          "http:",
          "https:",
        ) + "/",
      secure: true,
      httpOnly: true,
      sameSite: "Strict",
    },
  ]);
  await page.goto(
    `${basic ? "/failsafe" : ""}/scorecards/${samples.scorecards[name]}${suffix}`,
  );
}

test.describe.configure({ mode: "serial" });
test.use({ trace: "off", screenshot: "off" });

test.beforeAll(async ({ baseURL }) => {
  if (!baseURL) {
    throw new Error("The E2E base URL must be configured");
  }
  const network = await new Network().start();

  startedDbContainer = await new MariaDbContainer("mariadb:11.4")
    .withUsername("climblive")
    .withUserPassword("secretpassword")
    .withDatabase("climblive")
    .withExposedPorts(3306)
    .withNetwork(network)
    .withNetworkAliases("e2e")
    .start();

  const appContainer = new GenericContainer("climblive-api:latest")
    .withEnvironment({
      DB_USERNAME: "climblive",
      DB_PASSWORD: "secretpassword",
      DB_HOST: "e2e",
      DB_PORT: "3306",
      DB_DATABASE: "climblive",
      RUN_AS_USER: "climblive",
      NO_TLS: "true",
      APP_ORIGIN: new URL(baseURL).origin,
      GRANT_SIGNING_KEY: Buffer.alloc(32, 6).toString("base64"),
    })
    .withNetwork(network)
    .withExposedPorts({ container: 8090, host: 8090 })
    .withWaitStrategy(Wait.forHttp("/api/health/ok", 8090));

  startedAppContainer = await appContainer.start();
  const username = process.env.E2E_ADMIN_COGNITO_USERNAME;
  if (!username) {
    throw new Error(
      "The E2E Cognito username must be established by global setup",
    );
  }
  const identityID = randomUUID();
  const usernameSQL = `CONVERT(0x${Buffer.from(username).toString("hex")} USING utf8mb4)`;
  const seeded = await startedDbContainer.exec([
    "mariadb",
    "-uclimblive",
    "-psecretpassword",
    "climblive",
    "-e",
    `START TRANSACTION;
     INSERT INTO user (id, username, admin) VALUES (1, ${usernameSQL}, 0);
     INSERT INTO identity (id, email) VALUES ('${identityID}', 'organizer@example.invalid');
     INSERT INTO legacy_identity (user_id, identity_id) VALUES (1, '${identityID}');
     INSERT INTO cognito_identity (identity_id, username) VALUES ('${identityID}', ${usernameSQL});
     COMMIT;`,
  ]);
  expect(seeded.exitCode).toBe(0);
  samples = await createSamples(baseURL);
  codes = samples.codes;
});

test.afterAll(async () => {
  await startedAppContainer?.stop();
  await startedDbContainer?.stop();
});

test("enter competition by entering registration code", async ({ page }) => {
  await page.goto("/");

  await expect(page).toHaveTitle(/ClimbLive/);

  const codeInput = page.getByRole("textbox", { name: "Registration code *" });
  await codeInput.pressSequentially(codes.dwight.toLowerCase());

  await page.waitForURL(`/${codes.dwight}`);

  await page
    .getByRole("textbox", { name: "Name *" })
    .pressSequentially("Dwight Schrute");
  const category = page.getByRole("combobox", { name: "Category *" });
  await category.click();
  await page
    .getByRole("option", { name: "Males 16 years and older", exact: true })
    .click();

  const claimed = page.waitForResponse(
    (response) =>
      response.url().endsWith(":claim") &&
      response.request().method() === "POST",
  );
  await page.getByRole("button", { name: "Register" }).click();
  samples.scorecards.dwight = (await (await claimed).json()).id;
  await page.waitForURL(`/scorecards/${samples.scorecards.dwight}`);
});

test("authenticated scorecards can be reopened without ticket codes", async ({
  page,
}) => {
  await openScorecard(page, "albert");
  await page.goto("/");
  await page.getByRole("link", { name: /Albert Einstein/ }).click();
  await page.waitForURL(`/scorecards/${samples.scorecards.albert}`);
  await expect(page.getByText("Albert Einstein")).toBeVisible();
});

test("claimed tickets cannot open a scorecard", async ({ page }) => {
  await page.goto(`/${codes.albert}`);
  await expect(page.getByRole("alert")).toContainText("already been claimed");
});

test("scorecard links do not grant access on a different device", async ({
  page,
}) => {
  await page.goto(`/scorecards/${samples.scorecards.albert}`);
  await expect(page.getByRole("alert")).toContainText(
    "cannot open this scorecard",
  );
});

test("one organizer recovery grant restores the existing scorecard on independent devices", async ({
  browser,
  baseURL,
}) => {
  const grant = await samples.issueRecovery(samples.scorecards.albert);
  for (const basic of [false, true]) {
    const context = await browser.newContext({ baseURL });
    try {
      const page = await context.newPage();
      const prefix = basic ? "/failsafe" : "";
      await page.goto(
        `${prefix}/recover#grant=${encodeURIComponent(grant.token)}`,
      );
      await expect(
        page.getByText("Albert Einstein", { exact: true }),
      ).toBeVisible();
      await expect(page).toHaveURL(new URL(`${prefix}/recover`, baseURL).href);
      await page
        .getByRole("button", { name: "Confirm and open scorecard" })
        .click();
      await page.waitForURL(
        `${prefix}/scorecards/${samples.scorecards.albert}`,
      );
      await page.reload();
      await expect(
        page.getByText("Albert Einstein", { exact: true }).first(),
      ).toBeVisible();
    } finally {
      await context.close();
    }
  }
});

test("edit name", async ({ page }) => {
  await openScorecard(page, "michael", "");

  const header = page.locator("main > .sticky header");

  await expect(header).toContainText("Michael Scott");

  await page
    .getByRole("button", { name: "Edit profile" })
    .click({ force: true });

  await page.waitForURL(`/scorecards/${samples.scorecards.michael}/edit`);

  const nameInput = page.getByRole("textbox", { name: "Name *" });
  await nameInput.fill("");
  await nameInput.pressSequentially("Phyllis Lapin-Vance");

  await page.getByRole("button", { name: "Save" }).click();

  await page.waitForURL(`/scorecards/${samples.scorecards.michael}`);

  await expect(header).toContainText("Phyllis Lapin-Vance");
});

test("change category", async ({ page }) => {
  await openScorecard(page, "michael", "/edit");

  const category = page.getByRole("combobox", { name: "Category *" });
  await expect(category).toHaveValue("Males");
  await category.click();
  await page
    .getByRole("option", { name: "Females 16 years and older", exact: true })
    .click();

  await expect(
    page
      .getByRole("region", { name: "Category", exact: true })
      .getByRole("status"),
  ).toContainText("Saved");
  await page.getByRole("link", { name: "Scorecard", exact: true }).click();

  await page.waitForURL(`/scorecards/${samples.scorecards.michael}`);

  const header = page.locator("main > .sticky header");
  await expect(header).toContainText("Females");
});

test("withdraw from finals and reenter", async ({ page }) => {
  await openScorecard(page, "michael", "/edit");
  const settings = page.getByRole("region", { name: "Settings", exact: true });

  await expect(
    page.getByRole("switch", { name: "Opt out of finals" }),
  ).not.toBeChecked();
  await page
    .getByRole("switch", { name: "Opt out of finals" })
    .check({ force: true });

  await expect(settings.getByRole("status")).toContainText("Saved");
  await page.getByRole("link", { name: "Scorecard", exact: true }).click();

  await page.waitForURL(`/scorecards/${samples.scorecards.michael}`);

  await page
    .getByRole("button", { name: "Edit profile" })
    .click({ force: true });

  await expect(
    page.getByRole("switch", { name: "Opt out of finals" }),
  ).toBeChecked();
  await page
    .getByRole("switch", { name: "Opt out of finals" })
    .uncheck({ force: true });

  await expect(settings.getByRole("status")).toContainText("Saved");
  await page.getByRole("link", { name: "Scorecard", exact: true }).click();

  await page.waitForURL(`/scorecards/${samples.scorecards.michael}`);

  await page
    .getByRole("button", { name: "Edit profile" })
    .click({ force: true });

  await expect(
    page.getByRole("switch", { name: "Opt out of finals" }),
  ).not.toBeChecked();
});

test("back to scorecard discards unsaved profile changes", async ({ page }) => {
  await openScorecard(page, "albert", "/edit");

  await page.getByRole("textbox", { name: "Name *" }).fill("Unsaved name");
  await page.getByRole("link", { name: "Scorecard", exact: true }).click();

  await page.waitForURL(`/scorecards/${samples.scorecards.albert}`);

  await expect(page.getByText("Albert Einstein")).toBeVisible();
});

test("tick and untick all problems", async ({ page }) => {
  await openScorecard(page, "michael", "");
  const summary = page.locator(".summary");

  for (let p = 1; p <= 5; p++) {
    const problem = page.getByRole("region", { name: `Problem ${p}` });
    await expect(problem).toBeVisible();

    await problem.getByRole("button", { name: "Tick" }).click();
    await problem.getByRole("button", { name: "Top" }).click();

    await expect(problem.getByText(`+${p * 100}p`)).toBeVisible();
  }

  await expect(summary.getByText("1,500p", { exact: true })).toBeVisible();
  await expect(page.getByText("1st").first()).toBeVisible();

  for (let p = 1; p <= 5; p++) {
    const problem = page.getByRole("region", { name: `Problem ${p}` });
    await expect(problem).toBeVisible();

    await problem.getByRole("button", { name: "Edit" }).click();
    await problem.getByRole("button", { name: "Remove" }).click();

    await expect(problem.getByText(`+${p * 100}p`)).not.toBeVisible();
  }

  await expect(summary.getByText("0p", { exact: true })).toBeVisible();
  await expect(page.getByText("1st").first()).toBeVisible();
});

test("tick a problem as a flash", async ({ page }) => {
  await openScorecard(page, "michael", "");

  const problem = page.getByRole("region", { name: "Problem 1" });
  await expect(problem).toBeVisible();

  await problem.getByRole("button", { name: "Tick" }).click();
  await problem.getByRole("button", { name: "Flash" }).click();

  await expect(problem.getByText("+110p")).toBeVisible();

  await problem.getByRole("button", { name: "Edit" }).click();
  await problem.getByRole("button", { name: "Remove" }).click();

  await expect(problem.getByText("+110p")).not.toBeVisible();
});

test("tick the first zone", async ({ page }) => {
  await openScorecard(page, "michael", "");

  const problem = page.getByRole("region", { name: "Problem 1" });
  await expect(problem).toBeVisible();

  await problem.getByRole("button", { name: "Tick" }).click();
  await problem.getByRole("button", { name: "Zone 1" }).click();

  await expect(problem.getByText("+10p")).toBeVisible();

  await problem.getByRole("button", { name: "Edit" }).click();
  await problem.getByRole("button", { name: "Remove" }).click();

  await expect(problem.getByText("+10p")).not.toBeVisible();
});

test("tick the second zone", async ({ page }) => {
  await openScorecard(page, "michael", "");

  const problem = page.getByRole("region", { name: "Problem 1" });
  await expect(problem).toBeVisible();

  await problem.getByRole("button", { name: "Tick" }).click();
  await problem.getByRole("button", { name: "Zone 2" }).click();

  await expect(problem.getByText("+20p")).toBeVisible();

  await problem.getByRole("button", { name: "Edit" }).click();
  await problem.getByRole("button", { name: "Remove" }).click();

  await expect(problem.getByText("+20p")).not.toBeVisible();
});

test("update a problem through all scoring states", async ({ page }) => {
  await openScorecard(page, "michael", "");

  const problem = page.getByRole("region", { name: "Problem 1" });
  await expect(problem).toBeVisible();

  await problem.getByRole("button", { name: "Tick" }).click();
  await problem.getByRole("button", { name: "Zone 1" }).click();

  await expect(problem.getByText("+10p")).toBeVisible();

  await problem.getByRole("button", { name: "Edit" }).click();
  await expect(problem.getByRole("button", { name: "Zone 1" })).toBeDisabled();
  await expect(problem.getByRole("button", { name: "Flash" })).toBeDisabled();
  await problem.getByRole("button", { name: "Zone 2" }).click();

  await expect(problem.getByText("+20p")).toBeVisible();

  await problem.getByRole("button", { name: "Edit" }).click();
  await expect(problem.getByRole("button", { name: "Zone 1" })).toBeDisabled();
  await expect(problem.getByRole("button", { name: "Zone 2" })).toBeDisabled();
  await expect(problem.getByRole("button", { name: "Flash" })).toBeDisabled();
  await problem.getByRole("button", { name: "Top" }).click();

  await expect(problem.getByText("+100p")).toBeVisible();

  await problem.getByRole("button", { name: "Edit" }).click();
  for (const name of ["Zone 1", "Zone 2", "Top", "Flash"]) {
    await expect(problem.getByRole("button", { name })).toBeDisabled();
  }
  await problem.getByRole("button", { name: "Remove" }).click();

  await expect(problem.getByText("+100p")).not.toBeVisible();

  await problem.getByRole("button", { name: "Tick" }).click();
  for (const name of ["Zone 1", "Zone 2", "Top", "Flash"]) {
    await expect(problem.getByRole("button", { name })).toBeEnabled();
  }
  await problem.getByRole("button", { name: "Flash" }).click();

  await expect(problem.getByText("+110p")).toBeVisible();

  await problem.getByRole("button", { name: "Edit" }).click();
  await problem.getByRole("button", { name: "Remove" }).click();

  await expect(problem.getByText("+110p")).not.toBeVisible();
});

test("tick and remove a problem with zones and attempts", async ({ page }) => {
  await openScorecard(page, "jim", "");

  await expect(page.getByText("Jim Halpert")).toBeVisible();

  const problem = page.getByRole("region", { name: "Problem 1", exact: true });
  const dialog = problem.getByRole("dialog");
  const featureCheckbox = (name: string) =>
    problem.getByRole("group", { name, exact: true }).locator("label");
  const top = featureCheckbox("Top");
  const zone1 = featureCheckbox("Zone 1");
  const zone2 = featureCheckbox("Zone 2");
  const addAttempt = problem.getByRole("button", {
    name: "Add failed attempt",
  });
  const subtractAttempt = problem.getByRole("button", {
    name: "Subtract failed attempt",
  });

  const expectAttempts = async (attempts: number) => {
    await expect(problem.getByRole("status", { name: "Attempts" })).toHaveText(
      `${attempts} ${attempts === 1 ? "attempt" : "attempts"}`,
    );
  };

  const expectFeature = async (name: string, attempt: string) => {
    const feature = problem.getByRole("group", { name, exact: true });
    const checkbox = feature.getByRole("checkbox", { name, exact: true });
    await expect(checkbox).toBeChecked();
    await expect(feature.getByText(attempt, { exact: true })).toBeVisible();
  };

  await problem.getByRole("button", { name: "Tick", exact: true }).click();
  await expect(dialog).toBeVisible();
  await expect(top).not.toBeChecked();
  await expect(zone1).not.toBeChecked();
  await expect(zone2).not.toBeChecked();
  await top.check();

  await expectAttempts(1);
  await expectFeature("Top", "1st attempt");
  await expectFeature("Zone 1", "1st attempt");
  await expectFeature("Zone 2", "1st attempt");
  await expect(problem.getByText("+1t", { exact: true })).toBeVisible();
  await expect(page.getByText("1t 1z₂ 1z₁", { exact: true })).toBeVisible();

  await problem.getByRole("button", { name: "Remove" }).click();
  await expect(problem.getByText("+1t", { exact: true })).not.toBeVisible();
  await expect(page.getByText("0t 0z₂ 0z₁", { exact: true })).toBeVisible();

  await problem.getByRole("button", { name: "Tick", exact: true }).click();
  await expect(dialog).toBeVisible();
  await expect(top).not.toBeChecked();
  await expect(zone1).not.toBeChecked();
  await expect(zone2).not.toBeChecked();

  await zone1.check();
  await expectAttempts(1);
  await expectFeature("Zone 1", "1st attempt");
  await expect(problem.getByText("+1z₁", { exact: true })).toBeVisible();
  await expect(page.getByText("0t 0z₂ 1z₁", { exact: true })).toBeVisible();

  await addAttempt.click();
  await expectAttempts(2);

  await zone2.check();
  await expectAttempts(3);
  await expectFeature("Zone 1", "1st attempt");
  await expectFeature("Zone 2", "3rd attempt");
  await expect(problem.getByText("+1z₂", { exact: true })).toBeVisible();
  await expect(page.getByText("0t 1z₂ 1z₁", { exact: true })).toBeVisible();

  await addAttempt.click();
  await expectAttempts(4);
  await addAttempt.click();
  await expectAttempts(5);
  await subtractAttempt.click();
  await expectAttempts(4);

  await top.check();
  await expectAttempts(5);
  await expectFeature("Zone 1", "1st attempt");
  await expectFeature("Zone 2", "3rd attempt");
  await expectFeature("Top", "5th attempt");
  await expect(addAttempt).toBeDisabled();
  await expect(subtractAttempt).toBeDisabled();
  await expect(problem.getByText("+1t", { exact: true })).toBeVisible();
  await expect(page.getByText("1t 1z₂ 1z₁", { exact: true })).toBeVisible();

  await problem.getByRole("button", { name: "Remove" }).click();
});

test("info tab", async ({ page }) => {
  await openScorecard(page, "albert", "");

  await page.getByRole("tab", { name: "Info" }).click();

  await expect(
    page.getByText("Competition World Testing Championships"),
  ).toBeVisible();
  await expect(
    page.getByText(
      "Description The world's number one competition for testing",
    ),
  ).toBeVisible();
  await expect(page.getByText("Location On the web")).toBeVisible();
  await expect(page.getByText("Categories Males, Females")).toBeVisible();
  await expect(page.getByText("Number of problems 5")).toBeVisible();
  await expect(
    page.getByRole("listitem").filter({ hasText: "Hardest 10 problems count" }),
  ).toBeVisible();
  await expect(page.getByText("Number of finalists 7")).toBeVisible();

  await page.getByRole("button", { name: "General info" }).click();

  await expect(
    page.getByText(
      "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum.",
    ),
  ).toBeVisible();
});

test.describe("competition states", () => {
  test.beforeEach(async ({ page }) => {
    await page.clock.setFixedTime(new Date("2026-10-01T00:00:00Z"));
  });

  test("before competition has started", async ({ page }) => {
    await openScorecard(page, "albert", "");

    const timer = page.getByRole("timer", { name: "Starting in" });
    await expect(timer).toHaveText("2 months");
    await expect(page.getByText("Climbing has ended")).not.toBeVisible();

    await expect(
      page.getByRole("button", { name: "Edit profile" }),
    ).toBeEnabled();

    const problem = page.getByRole("region", { name: "Problem 5" });
    await expect(problem).toBeVisible();

    await expect(problem.getByRole("button", { name: "Tick" })).toBeDisabled();
  });

  test("while competition is running", async ({ page }) => {
    await openScorecard(page, "albert", "");

    await page.clock.setFixedTime(new Date("2026-12-01T00:00:00Z"));

    const timer = page.getByRole("timer", { name: "Time left", exact: true });
    await expect(timer).toHaveText("about 1 month");
    await expect(page.getByText("Climbing has ended")).not.toBeVisible();

    await expect(
      page.getByRole("button", { name: "Edit profile" }),
    ).toBeEnabled();

    const problem = page.getByRole("region", { name: "Problem 5" });
    await expect(problem).toBeVisible();

    await expect(problem.getByRole("button", { name: "Tick" })).toBeEnabled();
  });

  test("during grace period", async ({ page }) => {
    await openScorecard(page, "albert", "");

    await page.clock.setFixedTime(new Date("2027-01-01T00:00:00"));

    const timer = page.getByRole("timer", { name: "Time left", exact: true });
    await expect(timer).toHaveText("00:00:00");

    const callout = page.locator("wa-callout").filter({
      hasText: "Climbing has ended",
    });
    await expect(callout).toContainText(
      "You can still register or correct your results for 5 minutes.",
    );

    const graceTimer = callout.getByRole("timer", {
      name: "Time left to register results",
    });

    await page.clock.setFixedTime(new Date("2027-01-01T00:01:00"));
    await expect(graceTimer).toHaveText("4 minutes");

    await page.clock.setFixedTime(new Date("2027-01-01T00:04:45"));
    await expect(graceTimer).toHaveText("less than a minute");

    await expect(
      page.getByRole("button", { name: "Edit profile" }),
    ).toBeEnabled();

    const problem = page.getByRole("region", { name: "Problem 5" });
    await expect(problem).toBeVisible();

    await expect(problem.getByRole("button", { name: "Tick" })).toBeEnabled();
  });

  test("after competition has ended", async ({ page }) => {
    await openScorecard(page, "albert", "");

    await page.clock.setFixedTime(new Date("2027-01-01T00:05:00"));

    const timer = page.getByRole("timer", { name: "Time left", exact: true });
    await expect(timer).toHaveText("00:00:00");
    await expect(page.getByText("Climbing has ended")).not.toBeVisible();

    await expect(
      page.getByRole("button", { name: "Edit profile" }),
    ).toBeEnabled();

    const problem = page.getByRole("region", { name: "Problem 5" });
    await expect(problem).toBeVisible();

    await expect(problem.getByRole("button", { name: "Tick" })).toBeDisabled();
  });
});

test("scrub name", async ({ page }) => {
  await openScorecard(page, "albert", "");

  await expect(page.getByText("Albert Einstein")).toBeVisible();

  await page
    .getByRole("button", { name: "Edit profile" })
    .click({ force: true });

  await page.waitForURL(`/scorecards/${samples.scorecards.albert}/edit`);

  await page
    .getByRole("button", { name: "Remove my name" })
    .click({ force: true });

  await page.getByRole("button", { name: "Remove my name anyway" }).click();

  await page.waitForURL(`/scorecards/${samples.scorecards.albert}`);

  await expect(page.getByText(/Unknown Crusher/).first()).toBeVisible();
});

test.describe("failsafe mode", () => {
  test("enter competition by entering registration code", async ({ page }) => {
    await page.goto("/failsafe");

    await expect(page.getByRole("heading", { name: "Welcome!" })).toBeVisible();

    const codeInput = page.getByRole("textbox", { name: "Registration code" });
    await codeInput.pressSequentially(codes.andy.toLowerCase());

    await page.getByRole("button", { name: "Enter" }).click();

    await expect(
      page.getByRole("heading", { name: "Register", exact: true }),
    ).toBeVisible();

    await page
      .getByRole("textbox", { name: "Name" })
      .pressSequentially("Andy Bernard");
    await page
      .getByRole("combobox", { name: "Category" })
      .selectOption({ label: "Females" });

    const claimed = page.waitForResponse(
      (response) =>
        response.url().endsWith(":claim") &&
        response.request().method() === "POST",
    );
    await page.getByRole("button", { name: "Register" }).click();
    samples.scorecards.andy = (await (await claimed).json()).id;
    samples.sessions.andy =
      (await page.context().cookies()).find(
        (cookie) => cookie.name === "__Host-session",
      )?.value ?? "";

    await expect(
      page.getByRole("heading", { name: "Scorecard" }),
    ).toBeVisible();
  });

  test("deep link into scorecard", async ({ page }) => {
    await openScorecard(page, "andy", "", true);

    await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue(
      "Andy Bernard",
    );
    await expect(page.getByRole("combobox", { name: "Category" })).toHaveValue(
      String(samples.categories.females.id),
    );
  });

  test("tick and untick all problems", async ({ page }) => {
    await openScorecard(page, "andy", "", true);

    for (let p = 1; p <= 5; p++) {
      const problem = page.getByRole("region", { name: `Problem ${p}` });
      await expect(problem).toBeVisible();

      await expect(
        problem.getByRole("button", { name: "Zone 1" }),
      ).toBeVisible();
      await expect(
        problem.getByRole("button", { name: "Zone 2" }),
      ).toBeVisible();
      await expect(
        problem.getByRole("button", { name: "Flash" }),
      ).toBeVisible();
      await problem.getByRole("button", { name: "Top" }).click();

      await expect(
        problem.getByRole("button", { name: "Unsend" }),
      ).toBeVisible();
    }

    for (let p = 1; p <= 5; p++) {
      const problem = page.getByRole("region", { name: `Problem ${p}` });
      await expect(problem).toBeVisible();

      await problem.getByRole("button", { name: "Unsend" }).click();

      await expect(problem.getByRole("button", { name: "Top" })).toBeVisible();
      await expect(
        problem.getByRole("button", { name: "Flash" }),
      ).toBeVisible();
    }
  });

  test("record attempts for each feature", async ({ page }) => {
    await openScorecard(page, "jim", "", true);

    const problem = page.getByRole("region", {
      name: "Problem 1",
      exact: true,
    });
    const top = problem.getByRole("checkbox", { name: /^Top/ });
    const zone1 = problem.getByRole("checkbox", { name: /^Zone 1/ });
    const zone2 = problem.getByRole("checkbox", { name: /^Zone 2/ });
    const addAttempt = problem.getByRole("button", {
      name: "Add failed attempt",
    });
    const subtractAttempt = problem.getByRole("button", {
      name: "Subtract failed attempt",
    });
    const remove = problem.getByRole("button", { name: "Remove" });

    const expectAttempts = async (attempts: number) => {
      await expect(
        problem.getByRole("status", { name: "Attempts" }),
      ).toHaveText(`${attempts} ${attempts === 1 ? "attempt" : "attempts"}`);
    };

    await expectAttempts(0);
    await expect(subtractAttempt).toBeDisabled();

    await top.check();
    await expectAttempts(1);
    await expect(zone1).toBeChecked();
    await expect(zone2).toBeChecked();
    await expect(subtractAttempt).toBeDisabled();
    await expect(addAttempt).toBeDisabled();
    await expect(top).toHaveAccessibleName("Top in 1 attempt");
    await expect(zone2).toHaveAccessibleName("Zone 2 in 1 attempt");
    await expect(zone1).toHaveAccessibleName("Zone 1 in 1 attempt");

    await remove.click();
    await expectAttempts(0);

    await zone1.check();
    await expectAttempts(1);
    await expect(zone1).toHaveAccessibleName("Zone 1 in 1 attempt");

    await addAttempt.click();
    await expectAttempts(2);

    await zone2.check();
    await expectAttempts(3);
    await expect(zone1).toHaveAccessibleName("Zone 1 in 1 attempt");
    await expect(zone2).toHaveAccessibleName("Zone 2 in 3 attempts");

    await addAttempt.click();
    await expectAttempts(4);

    await subtractAttempt.click();
    await expectAttempts(3);

    await top.check();
    await expectAttempts(4);
    await expect(zone1).toHaveAccessibleName("Zone 1 in 1 attempt");
    await expect(zone2).toHaveAccessibleName("Zone 2 in 3 attempts");
    await expect(top).toHaveAccessibleName("Top in 4 attempts");

    await remove.click();
  });
});
