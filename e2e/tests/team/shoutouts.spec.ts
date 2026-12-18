import { expect, test } from "@fixtures/user-sessions";
import { ShoutoutsPage } from "@fixtures/pages/shoutouts-page";
import { setupDB } from "@fixtures/db/setup";
import { ThunderdomeSeeder } from "@fixtures/db/seeder";

test.describe("Shoutouts", { tag: ["@team", "@registered"] }, () => {
  test("praise is given to a teammate, who reacts, hides their name, and it is deleted", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const team = await registeredPage.createTeam("E2E SHOUTOUT TEAM");
    const pool = setupDB();
    await new ThunderdomeSeeder(pool).addUserToTeam(verifiedPage.user.id, team.id);
    await pool.end();

    const message = `Shipped the release ${team.id}`;
    const author = new ShoutoutsPage(registeredPage.page);
    await author.gotoTeam(team.id);
    await author.give(verifiedPage.user.id, message);
    await expect(author.entry(message)).toContainText(verifiedPage.user.name);

    const praised = new ShoutoutsPage(verifiedPage.page);
    await praised.goto();
    const received = praised.entry(message);
    await expect(received).toContainText("E2E SHOUTOUT TEAM");
    await received.getByTestId("shoutout-reaction-toggle").click();
    await praised.page
      .getByTestId("shoutout-reaction-popover")
      .getByRole("button", { name: /clap/i })
      .click();
    await expect(received).toContainText("👏");
    await received.getByRole("button", { name: "Hide my name" }).click();
    await expect(received.getByRole("button", { name: "Show my name" })).toBeVisible();

    await author.gotoTeam(team.id);
    await author.entry(message).getByTestId("shoutout-delete").click();
    await author.page.getByTestId("confirm-confirm").click();
    await expect(author.entry(message)).toHaveCount(0);
  });
});

test.describe("Company values", { tag: ["@organization", "@registered"] }, () => {
  test("an admin lists a value, which a shoutout carries and the feed filters by", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const pool = setupDB();
    const orgId = (
      await pool.query(`INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`, [
        `E2E VALUES ORG ${Date.now()}`,
      ])
    ).rows[0].id as string;
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`,
      [orgId, registeredPage.user.id, verifiedPage.user.id],
    );
    await pool.end();

    const page = registeredPage.page;
    await page.goto(`/organization/${orgId}/settings`);
    const settings = page.getByTestId("org-company-values");
    await settings.getByLabel("New value").fill("Customer care");
    await settings.getByRole("button", { name: "Add value" }).click();
    await expect(settings.getByTestId("company-value")).toContainText("Customer care");

    await page.goto(`/organization/${orgId}/shoutouts`);
    const form = page.getByTestId("shoutout-form");
    await form.getByTestId("shoutout-recipient").selectOption(verifiedPage.user.id);
    await form.getByLabel("What did they do?").fill("Stayed with the customer");
    await form.getByRole("checkbox", { name: "Customer care" }).check();
    await form.getByTestId("shoutout-give").click();

    const entry = page
      .getByTestId("shoutout-entry")
      .filter({ hasText: "Stayed with the customer" });
    await entry.getByRole("button", { name: "Show shoutouts for Customer care" }).click();
    await expect(page.getByLabel("Value", { exact: true })).toHaveValue(/.+/);
    await expect(entry).toBeVisible();
  });
});
