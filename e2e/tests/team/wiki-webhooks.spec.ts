import { expect, test } from "@fixtures/test-setup";
import { FakeWebhookReceiver } from "@fixtures/fake-webhook-receiver";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Team wiki outbound webhooks", { tag: ["@team", "@wiki"] }, () => {
  test("a team tells an address of a page created in its wiki, without the body", async ({
    page,
    testDatabase,
  }) => {
    // the sender looks at what is waiting every few seconds
    test.setTimeout(120_000);

    const receiver = new FakeWebhookReceiver();
    await receiver.start();

    try {
      const { seeder, pool } = testDatabase;
      const run = `t${uniqueSuffix()}`;
      const user = await seeder.createUser(`TW ${run}`, `team-wiki-webhook-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      const team = await seeder.createUserTeam(`Wiki Webhook Team ${run}`, user.id);

      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);
      await expect(page.locator("h1")).toContainText("Welcome back");

      await page.goto(`/team/${team.id}/wiki`);
      await page.getByTestId("wiki-webhooks-toggle").click();
      await page.getByTestId("webhook-add").click();
      await page.getByTestId("webhook-url").fill(receiver.address);
      await page.getByTestId("webhook-save").click();

      // the secret is only shown when it is made
      await expect(page.getByTestId("webhook-secret")).toHaveValue(/^whsec_[0-9a-f]{48}$/);
      await expect(page.getByTestId("webhook-row-url")).toHaveText(receiver.address);

      const wiki = new ProjectWikiPage(page);
      await wiki.addPageButton.click();
      await wiki.write("Team charter", "Private body text");

      await expect.poll(() => receiver.of("wiki.page_created").length, { timeout: 40_000 }).toBe(1);
      const created = receiver.of("wiki.page_created")[0];
      expect(created.json.page.title).toBe("Team charter");
      expect(created.json.page.url).toContain(`/team/${team.id}/wiki/${created.json.page.id}`);
      expect(created.json.wiki.owner).toBe("team");
      expect(created.json.wiki.id).toBe(team.id);
      expect(created.json.team.id).toBe(team.id);
      expect(created.json.actor.name).toBe(`TW ${run}`);
      expect(created.body).not.toContain("Private body text");
    } finally {
      await receiver.stop();
    }
  });
});
