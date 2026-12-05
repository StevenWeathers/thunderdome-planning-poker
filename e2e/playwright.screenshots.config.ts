import type { PlaywrightTestConfig } from "@playwright/test";
import { devices } from "@playwright/test";
import { baseUrl } from "./playwright.config";

/**
 * Captures the product previews used by the landing pages, see screenshots/README.md. Not part of the test suite.
 */
const config: PlaywrightTestConfig = {
  testDir: "./screenshots",
  testMatch: "*.capture.ts",
  timeout: 3 * 60 * 1000,
  expect: { timeout: 15000 },
  fullyParallel: false,
  workers: 1,
  reporter: [["list"]],
  use: {
    ...devices["Desktop Chrome"],
    baseURL: baseUrl,
    actionTimeout: 15000,
    navigationTimeout: 30000,
    screenshot: "only-on-failure",
  },
};

export default config;
