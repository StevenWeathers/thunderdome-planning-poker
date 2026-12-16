import { expect, signInNewUser, test } from "@fixtures/integration-setup";
import { OnboardingPage } from "@fixtures/pages/onboarding-page";

test.describe("Team onboarding checklists", { tag: ["@team"] }, () => {
  test("an admin starts a checklist with a buddy and both follow it to the end", async ({
    page,
    member,
    testDatabase,
    browser,
  }) => {
    const teamResponse = await page.request.post(`/api/users/${member.id}/teams`, {
      data: { name: "e2e onboarding" },
    });
    const team = (await teamResponse.json()).data;

    const context = await browser.newContext();
    const newPage = await context.newPage();
    const newcomer = await signInNewUser(newPage, testDatabase.seeder, "Newcomer");
    await testDatabase.pool.query(
      "INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')",
      [team.id, newcomer.id],
    );

    // a template, started for the newcomer with the admin as the buddy
    const onboarding = new OnboardingPage(page);
    await onboarding.goto(team.id);
    await onboarding.addTemplate("First week", [
      { text: "Read the handbook", days: 3 },
      { text: "Set up your laptop" },
    ]);
    await expect(onboarding.templates).toHaveCount(1);
    await page.getByTestId("onboarding-start").click();
    await page.getByLabel("New member").selectOption(newcomer.id);
    await page.getByLabel("Buddy", { exact: true }).selectOption(member.id);
    await page.getByTestId("onboarding-start-submit").click();
    await expect(onboarding.checklists).toHaveCount(1);
    await expect(page.getByTestId("onboarding-progress")).toContainText("0 of 2 steps done");

    // the newcomer sees what is left in My Work and checks a step off
    await newPage.goto("/my-work");
    const mine = newPage.getByTestId("my-onboarding");
    await expect(mine).toContainText("Read the handbook");
    await mine.getByRole("checkbox", { name: "Read the handbook" }).click();
    await expect(mine.getByTestId("onboarding-progress")).toContainText("1 of 2 steps done");

    // the admin sees it was checked, and an overdue step is counted
    await page.reload();
    await expect(page.getByTestId("onboarding-progress")).toContainText("1 of 2 steps done");
    await testDatabase.pool.query(
      "UPDATE thunderdome.onboarding_step SET due_on = CURRENT_DATE - 1 WHERE text = 'Set up your laptop' AND onboarding_id IN (SELECT id FROM thunderdome.onboarding WHERE team_id = $1)",
      [team.id],
    );
    await page.reload();
    await expect(page.getByTestId("onboarding-summary")).toContainText("Overdue steps: 1");

    // finishing the last step completes it, and it is no longer in progress
    await page.getByRole("checkbox", { name: "Set up your laptop" }).click();
    await expect(onboarding.checklists).toHaveCount(0);

    await context.close();
  });

  test("a template that starts itself does for each member who accepts an invite", async ({
    page,
    member,
    testDatabase,
    browser,
  }) => {
    const teamResponse = await page.request.post(`/api/users/${member.id}/teams`, {
      data: { name: "e2e onboarding auto" },
    });
    const team = (await teamResponse.json()).data;
    const created = await page.request.post(`/api/teams/${team.id}/onboarding/templates`, {
      data: { name: "Welcome", autoStart: true, steps: [{ text: "Say hello" }] },
    });
    expect(created.ok()).toBe(true);

    const context = await browser.newContext();
    const joinerPage = await context.newPage();
    const joiner = await signInNewUser(joinerPage, testDatabase.seeder, "Joiner");
    const invited = await page.request.post(`/api/teams/${team.id}/invites`, {
      data: { email: joiner.email, role: "MEMBER" },
    });
    expect(invited.ok()).toBe(true);
    const invites = await (await page.request.get(`/api/teams/${team.id}/invites`)).json();
    const accepted = await joinerPage.request.post(
      `/api/users/${joiner.id}/invite/team/${invites.data[0].invite_id}`,
    );
    expect(accepted.ok()).toBe(true);

    const mine = await joinerPage.request.get(`/api/users/${joiner.id}/onboarding`);
    const checklists = (await mine.json()).data;
    expect(checklists).toHaveLength(1);
    expect(checklists[0].title).toBe("Welcome");

    await context.close();
  });
});
