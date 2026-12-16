import { Browser, BrowserContext, Page, mergeTests } from "@playwright/test";
import { test as sessions } from "@fixtures/user-sessions";
import { test as api } from "@fixtures/test-setup";
import { nodeAUrl, nodeBUrl } from "../playwright.cluster.config";

export { expect } from "@playwright/test";
export { nodeAUrl, nodeBUrl };

/** A signed in person's browser on the second instance, as the first instance's fixtures give them on the first */
export type NodeBSession = {
  page: Page;
  context: BrowserContext;
  user: { id: string; name: string; email: string };
};

type ClusterFixtures = {
  /** opens a browser for the person of a storage state on the second instance, closed after the test */
  onNodeB: (storageState: string) => Promise<NodeBSession>;
};

export const test = mergeTests(sessions, api).extend<ClusterFixtures>({
  onNodeB: async ({ browser }: { browser: Browser }, use) => {
    const contexts: BrowserContext[] = [];

    await use(async (storageState: string) => {
      const context = await browser.newContext({ storageState, baseURL: nodeBUrl });
      contexts.push(context);
      const page = await context.newPage();
      const res = await page.request.get("/api/auth/user");
      const user = (await res.json()).data;

      return { page, context, user };
    });

    for (const context of contexts) {
      await context.close();
    }
  },
});
