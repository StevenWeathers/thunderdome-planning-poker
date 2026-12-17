import { expect, test } from "@fixtures/user-sessions";

test.describe("Team retros preview and full list", { tag: ["@team", "@registered"] }, () => {
  test("the team page shows the latest five retros and links to all of them", async ({
    registeredPage,
  }) => {
    const team = await registeredPage.createTeam("e2e team lists");
    for (let i = 1; i <= 7; i++) {
      const res = await registeredPage.page.request.post(
        `/api/teams/${team.id}/users/${registeredPage.user.id}/retros`,
        {
          data: { retroName: `e2e list retro ${i}`, brainstormVisibility: "visible", maxVotes: 3 },
        },
      );
      expect(res.ok()).toBeTruthy();
    }

    await registeredPage.page.goto(`/team/${team.id}`);
    await expect(registeredPage.page.getByText("e2e list retro", { exact: false })).toHaveCount(5);

    await registeredPage.page.getByTestId("team-view-all-retros").click();
    await expect(registeredPage.page).toHaveURL(`/team/${team.id}/retros`);
    await expect(registeredPage.page.getByText("e2e list retro", { exact: false })).toHaveCount(7);
  });

  test("the team page has no link when the retros fit the preview", async ({ registeredPage }) => {
    const team = await registeredPage.createTeam("e2e team lists short");
    const res = await registeredPage.page.request.post(
      `/api/teams/${team.id}/users/${registeredPage.user.id}/retros`,
      { data: { retroName: "e2e only retro", brainstormVisibility: "visible", maxVotes: 3 } },
    );
    expect(res.ok()).toBeTruthy();

    await registeredPage.page.goto(`/team/${team.id}`);
    await expect(registeredPage.page.getByText("e2e only retro")).toBeVisible();
    await expect(registeredPage.page.getByTestId("team-view-all-retros")).toHaveCount(0);
  });
});
