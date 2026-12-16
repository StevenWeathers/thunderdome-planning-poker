import type { PlaywrightTestConfig } from "@playwright/test";
import { devices } from "@playwright/test";

/**
 * Tests of two instances of the app that share websocket rooms through a bus: two people in one room on different
 * instances, a person removed on one instance and disconnected on the other, and claims that contend across them.
 * They run against two servers on one database, started with the same WS_BUS_DRIVER, see the cluster job of
 * .github/workflows/e2e.yml. `npm run test:cluster` runs them.
 *
 * E2E_HOST and E2E_PORT point at the first instance and E2E_CLUSTER_PORT_B at the second, 8080 and 8081 by default.
 */
export const nodeAUrl = `http://${process.env.E2E_HOST || "localhost"}:${process.env.E2E_PORT || "8080"}`;
export const nodeBUrl = `http://${process.env.E2E_HOST || "localhost"}:${process.env.E2E_CLUSTER_PORT_B || "8081"}`;

const config: PlaywrightTestConfig = {
  testDir: "./cluster",
  timeout: 60 * 1000,
  expect: { timeout: 10 * 1000 },
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 2 : undefined,
  reporter: [["list"], ["html", { outputFolder: "playwright-report-cluster" }]],
  use: {
    actionTimeout: 10 * 1000,
    baseURL: nodeAUrl,
    trace: "on-first-retry",
  },
  // the same users as the other tests, written to the database both instances share
  globalSetup: require.resolve("./global-setup"),
  globalTeardown: require.resolve("./global-teardown"),
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
};

export default config;
