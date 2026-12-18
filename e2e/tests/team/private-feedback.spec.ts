import { expect, test } from "@fixtures/user-sessions";
import { PrivateFeedbackPage } from "@fixtures/pages/private-feedback-page";
import { setupDB } from "@fixtures/db/setup";
import { ThunderdomeSeeder } from "@fixtures/db/seeder";

test.describe("Private feedback", { tag: ["@team", "@registered"] }, () => {
  test("feedback is asked for, given, and can't be withdrawn once opened", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const team = await registeredPage.createTeam("E2E FEEDBACK TEAM");
    const pool = setupDB();
    await new ThunderdomeSeeder(pool).addUserToTeam(verifiedPage.user.id, team.id);
    await pool.end();

    const about = `How was my demo ${team.id}`;
    const answer = `Clear and short ${team.id}`;
    const asker = new PrivateFeedbackPage(registeredPage.page);
    await asker.goto();
    await asker.ask(verifiedPage.user.id, about);
    await expect(asker.form.locator("textarea")).toHaveValue("");

    const giver = new PrivateFeedbackPage(verifiedPage.page);
    await giver.goto("?tab=requests");
    const request = giver.requests.filter({ hasText: about });
    await request.getByRole("button", { name: "Write feedback" }).click();
    await giver.send(answer);
    await expect(request).toHaveCount(0);
    await giver.show("Sent");
    const sent = giver.entries.filter({ hasText: answer });
    await expect(sent.getByTestId("private-feedback-withdraw")).toBeVisible();

    await asker.goto();
    const received = asker.entries.filter({ hasText: about });
    await expect(received).not.toContainText(answer);
    await received.getByTestId("private-feedback-open").click();
    await expect(received).toContainText(answer);

    await giver.goto();
    await giver.show("Sent");
    await expect(sent).toContainText("Read");
    await expect(sent.getByTestId("private-feedback-withdraw")).toHaveCount(0);
  });
});
