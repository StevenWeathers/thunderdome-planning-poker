import { expect, signInNewUser, test } from "@fixtures/integration-setup";
import { TeamCheckinPage } from "@fixtures/pages/checkin-page";

test.describe("Offering help on a check-in blocker", { tag: ["@checkin"] }, () => {
  test("a teammate offers help, the author is told, and the offer is withdrawn", async ({
    page,
    member,
    testDatabase,
    browser,
  }) => {
    const teamResponse = await page.request.post(`/api/users/${member.id}/teams`, {
      data: { name: "e2e help" },
    });
    const team = (await teamResponse.json()).data;

    // the author checks in with a blocker, which they can't offer help on
    const author = new TeamCheckinPage(page);
    await author.goto(team.id);
    await page.locator('[data-testid="check-in"]').click();
    await page.locator("#blockers >> p").fill("Waiting on the API keys");
    await page.locator("data-testid=save").click();
    await expect(page.getByTestId("checkin-blockers")).toContainText("Waiting on the API keys");
    await expect(page.getByTestId("checkin-help-offer")).toHaveCount(0);

    // a teammate offers
    const context = await browser.newContext();
    const otherPage = await context.newPage();
    const other = await signInNewUser(otherPage, testDatabase.seeder, "Helper");
    await testDatabase.pool.query(
      "INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')",
      [team.id, other.id],
    );
    await new TeamCheckinPage(otherPage).goto(team.id);
    await otherPage.getByTestId("checkin-help-offer").click();
    await expect(otherPage.getByTestId("checkin-help-offers")).toContainText(other.name);
    await expect(otherPage.getByTestId("checkin-help-withdraw")).toBeVisible();

    // which the author sees as it happens, and is notified of
    await expect(page.getByTestId("checkin-help-offers")).toContainText(other.name);
    const notices = await page.request.get(`/api/users/${member.id}/notifications`);
    const kinds = (await notices.json()).data.map((notice: { type: string }) => notice.type);
    expect(kinds).toContain("CHECKIN_HELP_OFFERED");

    // and stays across a reload, until it is withdrawn
    await otherPage.reload();
    await expect(otherPage.getByTestId("checkin-help-offers")).toContainText(other.name);
    await otherPage.getByTestId("checkin-help-withdraw").click();
    await expect(otherPage.getByTestId("checkin-help-offers")).toHaveCount(0);
    await expect(otherPage.getByTestId("checkin-help-offer")).toBeVisible();
    await expect(page.getByTestId("checkin-help-offers")).toHaveCount(0);

    await context.close();
  });
});
