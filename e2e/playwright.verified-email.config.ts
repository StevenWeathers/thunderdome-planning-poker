import type { PlaywrightTestConfig } from "@playwright/test";
import { devices } from "@playwright/test";

/**
 * Tests of `auth.email_verification.required`. The setting is for the whole instance and is kept in the database, so
 * these run against their own server and database, started with AUTH_EMAIL_VERIFICATION_REQUIRED=true, see
 * e2e/README or the build workflow. `npm run test:verified-email` runs them.
 */
process.env.DB_NAME = process.env.E2E_VERIFIED_DB_NAME || "thunderdome_verified";

export const verifiedEmailBaseUrl = `http://${process.env.E2E_HOST || "localhost"}:${process.env.E2E_VERIFIED_PORT || "8081"}`;

const config: PlaywrightTestConfig = {
  testDir: "./verified-email",
  timeout: 30 * 1000,
  expect: { timeout: 5000 },
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 4 : undefined,
  reporter: [["list"], ["html", { outputFolder: "playwright-report-verified-email" }]],
  use: {
    ...devices["Desktop Chrome"],
    actionTimeout: 10 * 1000,
    baseURL: verifiedEmailBaseUrl,
    trace: "on-first-retry",
  },
};

export default config;
