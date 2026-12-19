import { expect, test } from "@fixtures/test-setup";
import { FakeWebhookReceiver } from "@fixtures/fake-webhook-receiver";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Organization outbound webhooks", { tag: ["@organization"] }, () => {
  test("an organization tells an address who joined, by ID only", async ({
    page,
    testDatabase,
  }) => {
    // the sender looks at what has changed every few seconds
    test.setTimeout(120_000);

    const receiver = new FakeWebhookReceiver();
    await receiver.start();

    try {
      const { seeder, pool } = testDatabase;
      const run = `o${uniqueSuffix()}`;
      const admin = await seeder.createUser(`OW ${run}`, `org-webhook-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
      const joiner = await seeder.createUser(`Joiner ${run}`, `org-joiner-${run}@thunderdome.dev`);
      const {
        rows: [organization],
      } = await pool.query("INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id", [
        `Webhook Org ${run}`,
      ]);
      await pool.query(
        "INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')",
        [organization.id, admin.id],
      );

      const login = new LoginPage(page);
      await login.goto();
      await login.login(admin.email, password);
      await expect(page.locator("h1")).toContainText("Welcome back");

      await page.goto(`/organization/${organization.id}/settings`);
      await page.getByTestId("webhook-add").click();
      await page.getByTestId("webhook-url").fill(receiver.address);
      await page.getByTestId("webhook-save").click();

      // the secret is only shown when it is made
      await expect(page.getByTestId("webhook-secret")).toHaveValue(/^whsec_[0-9a-f]{48}$/);
      await expect(page.getByTestId("webhook-row-url")).toHaveText(receiver.address);

      await pool.query(
        "INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')",
        [organization.id, joiner.id],
      );

      await expect.poll(() => receiver.of("member.joined").length, { timeout: 40_000 }).toBe(1);
      const joined = receiver.of("member.joined")[0];
      expect(joined.json.organization.id).toBe(organization.id);
      expect(joined.json.member.id).toBe(joiner.id);
      expect(joined.body).not.toContain(joiner.email);
      expect(joined.body).not.toContain(`Joiner ${run}`);
    } finally {
      await receiver.stop();
    }
  });
});
