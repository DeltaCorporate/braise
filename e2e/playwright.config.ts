import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "tests",
  outputDir: "../test-results",
  fullyParallel: true,
  workers: process.env.CI ? 2 : 4,
  timeout: 25_000,
  expect: { timeout: 6000 },
  reporter: process.env.CI ? [["list"], ["html", { outputFolder: "../playwright-report", open: "never" }]] : "list",
  use: { ...devices["Desktop Chrome"], viewport: { width: 1440, height: 900 }, ignoreHTTPSErrors: true, locale: "fr-FR", timezoneId: "Europe/Paris", trace: "retain-on-failure", actionTimeout: 6000 },
});
