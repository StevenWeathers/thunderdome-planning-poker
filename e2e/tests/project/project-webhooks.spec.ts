import { createHmac } from "node:crypto";
import { expect, test } from "@fixtures/test-setup";
import { FakeWebhookReceiver } from "@fixtures/fake-webhook-receiver";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project outbound webhooks", { tag: ["@project"] }, () => {
  test("a project tells an address of what happens to its work items, signed with the secret it was given", async ({
    page,
    testDatabase,
  }) => {
    // the sender looks at what is waiting every few seconds
    test.setTimeout(120_000);

    const receiver = new FakeWebhookReceiver();
    await receiver.start();

    try {
      const { seeder, pool } = testDatabase;
      const run = `w${uniqueSuffix()}`;
      const user = await seeder.createUser(`WH ${run}`, `webhook-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      const team = await seeder.createUserTeam(`Webhook Team ${run}`, user.id);
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WHK', $1, $2) RETURNING id`,
        [`Webhooks ${run}`, team.id],
      );
      const projectId: string = rows[0].id;

      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);
      await expect(page.locator("h1")).toContainText("Welcome back");

      await page.goto(`/projects/${projectId}/settings?settings=integrations`);
      await page.getByTestId("webhook-add").click();
      await page.getByTestId("webhook-url").fill(receiver.address);
      await page.getByTestId("webhook-save").click();

      // the secret is only shown when it is made
      const secret = await page.getByTestId("webhook-secret").inputValue();
      expect(secret).toMatch(/^whsec_[0-9a-f]{48}$/);
      await expect(page.getByTestId("webhook-row-url")).toHaveText(receiver.address);

      // a test event gets through, signed
      await page.getByTestId("webhook-ping").click();
      await expect.poll(() => receiver.of("ping").length, { timeout: 40_000 }).toBe(1);
      const ping = receiver.of("ping")[0];
      const stamp = ping.headers["x-thunderdome-timestamp"] as string;
      const signature =
        "sha256=" + createHmac("sha256", secret).update(`${stamp}.${ping.body}`).digest("hex");
      expect(ping.headers["x-thunderdome-signature"]).toBe(signature);
      expect(ping.json.project.key).toBe("WHK");

      // work items created after it is set up are told of
      const items = new ProjectItemsPage(page);
      await items.goto(projectId);
      await items.create("Tell the world");
      await expect.poll(() => receiver.of("item.created").length, { timeout: 40_000 }).toBe(1);
      const created = receiver.of("item.created")[0].json;
      expect(created.item.title).toBe("Tell the world");
      expect(created.item.key).toMatch(/^WHK-\d+$/);
      expect(created.actor.name).toBe(`WH ${run}`);

      // each delivery can be looked at
      await page.goto(`/projects/${projectId}/settings?settings=integrations`);
      await page.getByTestId("webhook-deliveries-open").click();
      await expect(page.getByTestId("webhook-delivery")).toHaveCount(2);
      await expect(page.getByTestId("webhook-delivery-outcome").first()).toHaveText("Delivered");
    } finally {
      await receiver.stop();
    }
  });

  test("a wiki page being created, changed and deleted is told of without its body", async ({
    page,
    testDatabase,
  }) => {
    // changes wait half a minute to be joined, then the sender looks every few seconds
    test.setTimeout(180_000);

    const receiver = new FakeWebhookReceiver();
    await receiver.start();

    try {
      const { seeder, pool } = testDatabase;
      const run = `x${uniqueSuffix()}`;
      const user = await seeder.createUser(`WW ${run}`, `webhook-wiki-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      const team = await seeder.createUserTeam(`Webhook Wiki Team ${run}`, user.id);
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WWK', $1, $2) RETURNING id`,
        [`Webhook Wiki ${run}`, team.id],
      );
      const projectId: string = rows[0].id;

      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);
      await expect(page.locator("h1")).toContainText("Welcome back");

      await page.goto(`/projects/${projectId}/settings?settings=integrations`);
      await page.getByTestId("webhook-add").click();
      await page.getByTestId("webhook-url").fill(receiver.address);
      await page.getByLabel("Wiki page created").click({ force: true });
      await page.getByLabel("Wiki page changed").click({ force: true });
      await page.getByLabel("Wiki page deleted").click({ force: true });
      await page.getByTestId("webhook-save").click();
      await expect(page.getByTestId("webhook-secret")).toBeVisible();

      const wiki = new ProjectWikiPage(page);
      await wiki.goto(projectId);
      await wiki.addPageButton.click();
      await wiki.write("Runbook", "Secret body text");

      await expect.poll(() => receiver.of("wiki.page_created").length, { timeout: 40_000 }).toBe(1);
      const created = receiver.of("wiki.page_created")[0];
      expect(created.json.page.title).toBe("Runbook");
      expect(created.json.page.url).toContain(
        `/projects/${projectId}/wiki/${created.json.page.id}`,
      );
      expect(created.json.wiki.owner).toBe("project");
      expect(created.json.actor.name).toBe(`WW ${run}`);
      expect(created.body).not.toContain("Secret body text");

      // saves close together become one change
      await wiki.editButton.click();
      await wiki.write("Runbook v2", "Still secret");
      await expect.poll(() => receiver.of("wiki.page_updated").length, { timeout: 90_000 }).toBe(1);
      const updated = receiver.of("wiki.page_updated")[0];
      expect(updated.json.page.id).toBe(created.json.page.id);
      expect(updated.json.page.title).toBe("Runbook v2");
      expect(updated.body).not.toContain("Still secret");

      await wiki.moreMenu.click();
      await wiki.deleteButton.click();
      await page.getByTestId("confirm-confirm").click();
      await expect.poll(() => receiver.of("wiki.page_deleted").length, { timeout: 40_000 }).toBe(1);
      expect(receiver.of("wiki.page_deleted")[0].json.page.id).toBe(created.json.page.id);
      // restoring was not chosen, so it isn't sent
      expect(receiver.of("wiki.page_restored")).toHaveLength(0);
    } finally {
      await receiver.stop();
    }
  });
});
