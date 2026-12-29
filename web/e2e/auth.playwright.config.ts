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
      command:
        "pnpm --filter admin build && pnpm --filter admin exec vite preview --host 127.0.0.1 --port 4174 --strictPort",
      url: "http://localhost:4174/admin/",
      env: { NODE_ENV: "development" },
      reuseExistingServer: false,
    },
    {
      command:
        "pnpm --filter scorecard build && pnpm --filter scorecard exec vite preview --host 127.0.0.1 --port 4175 --strictPort",
      url: "http://localhost:4175/",
      env: { NODE_ENV: "development" },
      reuseExistingServer: false,
    },
  ],
});
