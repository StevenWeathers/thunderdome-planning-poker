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
