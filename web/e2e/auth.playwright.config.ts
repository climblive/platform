import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./auth-tests",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: 0,
  workers: 2,
  expect: { timeout: 15_000 },
  use: {
    baseURL: "http://localhost:4174",
    ...devices["Desktop Chrome"],
    trace: "off",
  },
  webServer: [
    {
      command: "pnpm --filter admin dev --host 127.0.0.1 --port 4174",
      url: "http://localhost:4174/admin/",
      reuseExistingServer: !process.env.CI,
    },
    {
      command: "pnpm --filter scorecard dev --host 127.0.0.1 --port 4175",
      url: "http://localhost:4175/",
      reuseExistingServer: !process.env.CI,
    },
  ],
});
