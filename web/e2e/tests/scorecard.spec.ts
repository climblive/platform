import { expect, test } from "@playwright/test";
import {
  MariaDbContainer,
  StartedMariaDbContainer,
} from "@testcontainers/mariadb";
import { readFile } from "fs/promises";
import { Connection, createConnection } from "mariadb";
import path from "path";
import {
  GenericContainer,
  Network,
  StartedTestContainer,
  Wait,
} from "testcontainers";

let dbConnection: Connection | undefined;
let startedDbContainer: StartedMariaDbContainer | undefined;
let startedAppContainer: StartedTestContainer | undefined;

test.describe.configure({ mode: "serial" });

test.beforeAll(async () => {
  const network = await new Network().start();

  startedDbContainer = await new MariaDbContainer("mariadb:11.4")
    .withUsername("climblive")
    .withUserPassword("secretpassword")
    .withDatabase("climblive")
    .withExposedPorts(3306)
    .withNetwork(network)
    .withNetworkAliases("e2e")
    .start();

  dbConnection = await createConnection({
    host: startedDbContainer.getHost(),
    port: startedDbContainer.getMappedPort(3306),
    user: "climblive",
    password: "secretpassword",
    database: "climblive",
    multipleStatements: true,
  });

  const schema = await readFile("../../backend/database/climblive.sql", "utf8");
  const samples = await readFile("./samples.sql", "utf8");

  await dbConnection.query(schema);
  await dbConnection.query(samples);

  const appContainer = new GenericContainer("climblive-api:latest")
    .withEnvironment({
      DB_USERNAME: "climblive",
      DB_PASSWORD: "secretpassword",
      DB_HOST: "e2e",
      DB_PORT: "3306",
      DB_DATABASE: "climblive",
      RUN_AS_USER: "climblive",
      TLS_APP_CERT_FILE: "/certs/cert.pem",
      TLS_APP_KEY_FILE: "/certs/key.pem",
      TLS_WWW_CERT_FILE: "/certs/cert.pem",
      TLS_WWW_KEY_FILE: "/certs/key.pem",
    })
    .withNetwork(network)
    .withCopyDirectoriesToContainer([
      {
        source: path.resolve(__dirname, "../.local/certs"),
        target: "/certs",
      },
    ])
    .withExposedPorts({ container: 443, host: 8443 })
    .withWaitStrategy(Wait.forLogMessage(/score engine started/));

  startedAppContainer = await appContainer.start();
});

test.afterAll(async () => {
  await startedAppContainer?.stop();
  await dbConnection?.end();
  await startedDbContainer?.stop();
});

test("enter competition by entering registration code", async ({ page }) => {
  await page.goto("/");

  await expect(page).toHaveTitle(/ClimbLive/);

  const codeInput = page.getByRole("textbox", { name: "Registration code *" });
  await codeInput.pressSequentially("abcd0002");

  await page.waitForURL("/ABCD0002/register");

  await page
    .getByRole("textbox", { name: "Name *" })
    .pressSequentially("Dwight Schrute");
  const category = page.getByRole("combobox", { name: "Category *" });
  await category.click();
  await page
    .getByRole("option", { name: "Males 16 years and older", exact: true })
    .click();

  await page.getByRole("button", { name: "Register" }).click();

  await page.waitForURL("/ABCD0002");
});

test("registration code is saved until 12 hours after competition ends", async ({
  page,
}) => {
  await page.clock.install({ time: new Date() });
  await page.goto("/");

  const codeInput = page.getByRole("textbox", { name: "Registration code *" });
  await codeInput.pressSequentially("abcd0001");

  await page.waitForURL("/ABCD0001");
  await expect(page.getByText("Albert Einstein")).toBeVisible();

  await page.goto("/");
  await page.waitForURL("/");

  const region = await page.getByRole("region", {
    name: "Saved session ABCD0001",
  });

  await region.getByRole("button", { name: "Restore" }).click();

  await page.waitForURL("/ABCD0001");
  await expect(page.getByText("Albert Einstein")).toBeVisible();

  await page.clock.setFixedTime(new Date("2027-01-01T12:00:00"));

  await page.goto("/");
  await page.waitForURL("/");

  await expect(page.getByRole("button", { name: "Restore" })).not.toBeVisible();
});

test("the three most recently used registration codes can be restored", async ({
  page,
}) => {
  await page.clock.install({ time: new Date() });

  for (const code of ["ABCD0001", "ABCD0002", "ABCD0003", "ABCD0004"]) {
    await page.goto(`/${code}`);
    await expect
      .poll(() =>
        page.evaluate(() => {
          const sessions = JSON.parse(localStorage.getItem("sessions") || "[]");
          return sessions[0]?.registrationCode;
        }),
      )
      .toBe(code);

    await page.clock.fastForward("00:00:01");
  }

  await page.goto("/");
  await page.waitForURL("/");

  await expect(
    page.getByRole("region", { name: "Saved session ABCD0001" }),
  ).not.toBeVisible();

  await expect(
    page.getByRole("region", { name: "Saved session ABCD0002" }),
  ).toBeVisible();
  await expect(
    page.getByRole("region", { name: "Saved session ABCD0003" }),
  ).toBeVisible();
  await expect(
    page.getByRole("region", { name: "Saved session ABCD0004" }),
  ).toBeVisible();
});

test("deep link into scorecard", async ({ page }) => {
  await page.goto("/abcd0001");

  await expect(page.getByText("Albert Einstein")).toBeVisible();
});

test("garbage session value in local storage is thrown out", async ({
  page,
}) => {
  await page.goto("/");

  await page.evaluate(() => localStorage.setItem("sessions", "bad_data"));

  await page.goto("/");

  await expect(
    page.getByRole("textbox", { name: "Registration code *" }),
  ).toHaveValue("");
});

test("edit name", async ({ page }) => {
  await page.goto("/ABCD0003");

  const header = page.locator("main > .sticky header");

  await expect(header).toContainText("Michael Scott");

  await page
    .getByRole("button", { name: "Edit profile" })
    .click({ force: true });

  await page.waitForURL("/ABCD0003/edit");

  const nameInput = page.getByRole("textbox", { name: "Name *" });
  await nameInput.fill("");
  await nameInput.pressSequentially("Phyllis Lapin-Vance");

  await page.getByRole("button", { name: "Save" }).click();

  await page.waitForURL("/ABCD0003");

  await expect(header).toContainText("Phyllis Lapin-Vance");
});

test("change category", async ({ page }) => {
  await page.goto("/ABCD0003/edit");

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

  await page.waitForURL("/ABCD0003");

  const header = page.locator("main > .sticky header");
  await expect(header).toContainText("Females");
});

test("withdraw from finals and reenter", async ({ page }) => {
  await page.goto("/ABCD0003/edit");
  const settings = page.getByRole("region", { name: "Settings", exact: true });

  await expect(
    page.getByRole("switch", { name: "Opt out of finals" }),
  ).not.toBeChecked();
  await page
    .getByRole("switch", { name: "Opt out of finals" })
    .check({ force: true });

  await expect(settings.getByRole("status")).toContainText("Saved");
  await page.getByRole("link", { name: "Scorecard", exact: true }).click();

  await page.waitForURL("/ABCD0003");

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

  await page.waitForURL("/ABCD0003");

  await page
    .getByRole("button", { name: "Edit profile" })
    .click({ force: true });

  await expect(
    page.getByRole("switch", { name: "Opt out of finals" }),
  ).not.toBeChecked();
});

test("back to scorecard discards unsaved profile changes", async ({ page }) => {
  await page.goto("/ABCD0001/edit");

  await page.getByRole("textbox", { name: "Name *" }).fill("Unsaved name");
  await page.getByRole("link", { name: "Scorecard", exact: true }).click();

  await page.waitForURL("/ABCD0001");

  await expect(page.getByText("Albert Einstein")).toBeVisible();
});

test("problem page loads anonymous ticks on demand and supports simple ticking", async ({
  page,
}) => {
  const tickRequests: string[] = [];
  page.on("request", (request) => {
    if (/\/problems\/\d+\/ticks$/.test(request.url())) {
      tickRequests.push(request.url());
    }
  });
  await page.goto("/ABCD0003");
  const problem = page.getByRole("region", { name: "Problem 1", exact: true });
  await expect(problem).toBeVisible();
  expect(tickRequests).toHaveLength(0);

  const responsePromise = page.waitForResponse((response) =>
    response.url().endsWith("/problems/1/ticks"),
  );
  await problem
    .getByRole("link", { name: "View problem #1", exact: true })
    .click();
  await page.waitForURL("/ABCD0003/problems/1");
  await expect(
    page.getByRole("heading", { name: "Problem #1", exact: true }),
  ).toBeVisible();
  await expect(page.getByText("Very slippery")).toBeVisible();
  await expect(page.locator("header svg circle")).toHaveAttribute(
    "fill",
    "#ef4444",
  );
  await expect(page.locator("header svg path")).toHaveAttribute(
    "fill",
    "#eab308",
  );

  const response = await responsePromise;
  expect(response.ok()).toBe(true);
  const ticks = await response.json();
  expect(ticks).toHaveLength(1);
  expect(Object.keys(ticks[0]).sort()).toEqual(
    [
      "id",
      "timestamp",
      "problemId",
      "revision",
      "zone1",
      "attemptsZone1",
      "zone2",
      "attemptsZone2",
      "top",
      "attemptsTop",
    ].sort(),
  );
  const table = page.getByRole("table", { name: "All ticks for problem #1" });
  await expect(table.getByRole("row")).toHaveCount(2);
  await expect(table).not.toContainText("Albert Einstein");
  await expect(table).not.toContainText("Phyllis Lapin-Vance");

  await page.getByRole("button", { name: "Flash", exact: true }).click();
  await expect(table.getByRole("row")).toHaveCount(3);
  await expect(
    table.getByRole("cell", { name: "Flash", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Remove tick", exact: true }).click();
  await expect(table.getByRole("row")).toHaveCount(2);

  await page.getByRole("link", { name: "Scorecard", exact: true }).click();
  await page.waitForURL("/ABCD0003");
  await expect(problem).toBeVisible();
});

test("problem deep link supports advanced ticking and an empty tick table", async ({
  page,
}) => {
  await page.goto("/ABCD0006/problems/6");
  await expect(
    page.getByRole("heading", { name: "Problem #1", exact: true }),
  ).toBeVisible();
  await expect(page.getByText("No ticks yet", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Add failed attempt" }).click();
  await expect(page.getByRole("status", { name: "Attempts" })).toContainText(
    "1",
  );
  const table = page.getByRole("table", { name: "All ticks for problem #1" });
  await expect(table.getByRole("row")).toHaveCount(2);
  await expect(
    table.getByRole("columnheader", { name: "Attempts", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Remove tick", exact: true }).click();
  await expect(page.getByText("No ticks yet", { exact: true })).toBeVisible();
});

test("problem page disables ticking after the category ends", async ({
  page,
}) => {
  await page.clock.install({ time: new Date("2027-01-01T01:00:00") });
  await page.goto("/ABCD0003/problems/1");
  await expect(
    page.getByText("Ticking is closed for your category."),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Flash", exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "Top", exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByRole("table", { name: "All ticks for problem #1" }),
  ).toBeVisible();
});

test("problem page handles an unknown problem", async ({ page }) => {
  await page.goto("/ABCD0003/problems/999999");
  await expect(
    page.getByText("Problem not found", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Scorecard", exact: true }),
  ).toBeVisible();
});

test("tick and untick all problems", async ({ page }) => {
  await page.goto("/ABCD0003");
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
  await page.goto("/ABCD0003");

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
  await page.goto("/ABCD0003");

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
  await page.goto("/ABCD0003");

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
  await page.goto("/ABCD0003");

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
  await page.goto("/ABCD0006");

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
  await page.goto("/ABCD0001");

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
    await page.clock.setFixedTime(new Date("2023-11-01T00:00:00"));
  });

  test("before competition has started", async ({ page }) => {
    await page.goto("/ABCD0001");

    const timer = page.getByRole("timer", { name: "Starting in" });
    await expect(timer).toHaveText("2 months");

    await expect(
      page.getByRole("button", { name: "Edit profile" }),
    ).toBeEnabled();

    const problem = page.getByRole("region", { name: "Problem 5" });
    await expect(problem).toBeVisible();

    await expect(problem.getByRole("button", { name: "Tick" })).toBeDisabled();
  });

  test("while competition is running", async ({ page }) => {
    await page.goto("/ABCD0001");

    await page.clock.setFixedTime(new Date("2024-01-01T00:00:00"));

    const timer = page.getByRole("timer", { name: "Time left" });
    await expect(timer).toHaveText("almost 3 years");

    await expect(
      page.getByRole("button", { name: "Edit profile" }),
    ).toBeEnabled();

    const problem = page.getByRole("region", { name: "Problem 5" });
    await expect(problem).toBeVisible();

    await expect(problem.getByRole("button", { name: "Tick" })).toBeEnabled();
  });

  test("during grace period", async ({ page }) => {
    await page.goto("/ABCD0001");

    await page.clock.setFixedTime(new Date("2027-01-01T00:00:00"));

    const timer = page.getByRole("timer", { name: "Time left" });
    await expect(timer).toHaveText("00:00:00");

    await expect(
      page.getByRole("button", { name: "Edit profile" }),
    ).toBeEnabled();

    const problem = page.getByRole("region", { name: "Problem 5" });
    await expect(problem).toBeVisible();

    await expect(problem.getByRole("button", { name: "Tick" })).toBeEnabled();
  });

  test("after competition has ended", async ({ page }) => {
    await page.goto("/ABCD0001");

    await page.clock.setFixedTime(new Date("2027-01-01T00:05:00"));

    const timer = page.getByRole("timer", { name: "Time left" });
    await expect(timer).toHaveText("00:00:00");

    await expect(
      page.getByRole("button", { name: "Edit profile" }),
    ).toBeEnabled();

    const problem = page.getByRole("region", { name: "Problem 5" });
    await expect(problem).toBeVisible();

    await expect(problem.getByRole("button", { name: "Tick" })).toBeDisabled();
  });
});

test("scrub name", async ({ page }) => {
  await page.goto("/ABCD0001");

  await expect(page.getByText("Albert Einstein")).toBeVisible();

  await page
    .getByRole("button", { name: "Edit profile" })
    .click({ force: true });

  await page.waitForURL("/ABCD0001/edit");

  await page
    .getByRole("button", { name: "Remove my name" })
    .click({ force: true });

  await page.getByRole("button", { name: "Remove my name anyway" }).click();

  await page.waitForURL("/ABCD0001");

  await expect(page.getByText("Unknown Crusher 824515495")).toBeVisible();
});

test.describe("failsafe mode", () => {
  test("enter competition by entering registration code", async ({ page }) => {
    await page.goto("/failsafe");

    await expect(page.getByRole("heading", { name: "Welcome!" })).toBeVisible();

    const codeInput = page.getByRole("textbox", { name: "Registration code" });
    await codeInput.pressSequentially("abcd0005");

    await page.getByRole("button", { name: "Enter" }).click();

    await expect(page.getByRole("heading", { name: "Profile" })).toBeVisible();

    await page
      .getByRole("textbox", { name: "Name" })
      .pressSequentially("Andy Bernard");
    await page
      .getByRole("combobox", { name: "Category" })
      .selectOption({ label: "Females" });

    await page.getByRole("button", { name: "Register" }).click();

    await expect(
      page.getByRole("heading", { name: "Scorecard" }),
    ).toBeVisible();
  });

  test("deep link into scorecard", async ({ page }) => {
    await page.goto("/failsafe/abcd0005");

    await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue(
      "Andy Bernard",
    );
    await expect(page.getByRole("combobox", { name: "Category" })).toHaveValue(
      "2",
    );
  });

  test("tick and untick all problems", async ({ page }) => {
    await page.goto("/failsafe/ABCD0005");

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
    await page.goto("/failsafe/ABCD0006");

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
