import { expect, signInNewUser, test } from "@fixtures/integration-setup";
import { AgreementPage } from "@fixtures/pages/agreement-page";
import { RetroPage } from "@fixtures/pages/retro-page";
import { TeamPage } from "@fixtures/pages/team-page";

test.describe("Team working agreement", { tag: ["@team"] }, () => {
  test("a team makes an agreement, acknowledges it and is asked again when it changes", async ({
    page,
    member,
    testDatabase,
    browser,
  }) => {
    const teamResponse = await page.request.post(`/api/users/${member.id}/teams`, {
      data: { name: "e2e agreement" },
    });
    const team = (await teamResponse.json()).data;

    // made from the starter set, which its author has acknowledged by making it
    const teamPage = new TeamPage(page);
    await teamPage.goto(team.id);
    await page.getByTestId("team-agreement-create").click();
    const agreement = new AgreementPage(page);
    await agreement.startFromSet();
    await expect(agreement.items).toHaveCount(6);
    await expect(agreement.acknowledgedCount).toContainText("1 of 1");

    // someone who joins is asked to on the team page
    const context = await browser.newContext();
    const otherPage = await context.newPage();
    const other = await signInNewUser(otherPage, testDatabase.seeder, "Agree");
    await testDatabase.pool.query(
      "INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')",
      [team.id, other.id],
    );
    await new TeamPage(otherPage).goto(team.id);
    await otherPage.getByTestId("team-agreement-asked").click();
    const others = new AgreementPage(otherPage);
    await expect(others.acknowledgedCount).toContainText("1 of 2");
    await others.acknowledge.click();
    await expect(others.acknowledgedCount).toContainText("2 of 2");
    await expect(others.acknowledge).toBeHidden();

    // a change asks them again, and notifies them
    await page.getByTestId("agreement-edit").click();
    await agreement.titles.first().fill("Meetings start on time");
    await page.getByTestId("agreement-remove").last().click();
    await page.getByTestId("agreement-note").fill("After the last retro");
    await agreement.save.click();
    await expect(agreement.items).toHaveCount(5);
    await expect(agreement.acknowledgedCount).toContainText("1 of 2");
    const notices = await otherPage.request.get(`/api/users/${other.id}/notifications`);
    const kinds = (await notices.json()).data.map((notice: { type: string }) => notice.type);
    expect(kinds).toContain("TEAM_AGREEMENT_ACKNOWLEDGE");
    await otherPage.reload();
    await expect(others.acknowledge).toBeVisible();

    // and the history tells what changed
    await page.getByTestId("agreement-history-toggle").click();
    const version = page.getByTestId("agreement-version-2");
    await expect(version).toContainText("After the last retro");
    await expect(version.getByTestId("agreement-change")).toHaveCount(2);

    await context.close();
  });

  test("a review that is due is prompted for in the team's retro", async ({
    page,
    member,
    testDatabase,
  }) => {
    const teamResponse = await page.request.post(`/api/users/${member.id}/teams`, {
      data: { name: "e2e agreement review" },
    });
    const team = (await teamResponse.json()).data;
    const agreement = new AgreementPage(page);
    await agreement.goto(team.id);
    await agreement.startFromSet();

    await page.getByTestId("agreement-cadence").selectOption("3");
    await expect(page.getByTestId("agreement-next-review")).toBeVisible();
    await page.getByText("Prompt for a review at the start of a retro").click();
    await expect(page.locator("#agreement-retro-prompt")).toBeChecked();
    await expect
      .poll(async () => {
        const response = await page.request.get(`/api/teams/${team.id}/agreement`);
        return (await response.json()).data.retroPrompt;
      })
      .toBe(true);
    await testDatabase.pool.query(
      "UPDATE thunderdome.team_agreement SET next_review_on = CURRENT_DATE WHERE team_id = $1",
      [team.id],
    );

    const retroResponse = await page.request.post(
      `/api/teams/${team.id}/users/${member.id}/retros`,
      { data: { retroName: "e2e agreement retro", brainstormVisibility: "visible", maxVotes: 3 } },
    );
    await new RetroPage(page).goto((await retroResponse.json()).data.id);
    const opened = page.waitForEvent("popup");
    await page.getByTestId("retro-agreement-open").click();
    const review = await opened;

    await review.getByTestId("agreement-review-due-done").click();
    await expect(review.getByTestId("agreement-last-review")).toContainText(member.name);
    await expect(review.getByTestId("agreement-review-due")).toBeHidden();
  });
});
