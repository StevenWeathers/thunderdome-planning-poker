import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro export", { tag: ["@retro"] }, () => {
  test("the results list the groups by votes without naming authors in an anonymous retro", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro export",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro export");

    await facilitator.retroPhaseBrainstormBtn.click();
    await facilitator.retroWorkedWellInput.fill("slow deploys");
    await facilitator.retroWorkedWellInput.press("Enter");
    await expect(facilitator.page.getByTestId("retro-feedback-item")).toHaveCount(1);

    await facilitator.retroPhaseGroupBtn.click();
    await facilitator.page.getByRole("textbox", { name: "Group Name" }).fill("Deploys");
    await facilitator.page.getByRole("textbox", { name: "Group Name" }).press("Enter");

    await facilitator.retroPhaseVoteBtn.click();
    await facilitator.page.getByRole("button", { name: /Vote for Deploys/ }).click();

    const roti = facilitator.page.getByTestId("retro-roti");
    for (let step = 0; step < 6 && !(await roti.isVisible()); step++) {
      await facilitator.retroNextPhaseBtn.click();
      await facilitator.page.waitForTimeout(300);
    }
    await expect(roti).toBeVisible();

    // the results are listed under the group with its votes, and the card says who wrote it
    const groups = facilitator.page.getByTestId("retro-export-groups");
    await expect(groups).toContainText("Deploys");
    await expect(groups).toContainText("1 vote, 1 card");
    await expect(groups).toContainText("slow deploys");
    // a new retro is anonymous, so the export does not say who wrote the card
    await expect(facilitator.page.getByText(`— ${registeredPage.user.name}`)).toHaveCount(0);
  });

  test("a team's retro is published to the team's wiki", async ({ registeredPage }) => {
    const team = await registeredPage.createTeam("e2e retro wiki");
    const response = await registeredPage.page.request.post(
      `/api/teams/${team.id}/users/${registeredPage.user.id}/retros`,
      { data: { retroName: "e2e wiki retro", maxVotes: 3, brainstormVisibility: "visible" } },
    );
    const retro = (await response.json()).data;
    const facilitator = new RetroPage(registeredPage.page);
    await facilitator.goto(retro.id);

    await facilitator.retroPhaseBrainstormBtn.click();
    await facilitator.retroWorkedWellInput.fill("quick reviews");
    await facilitator.retroWorkedWellInput.press("Enter");
    await expect(facilitator.page.getByTestId("retro-feedback-item")).toHaveCount(1);
    await facilitator.retroPhaseGroupBtn.click();
    const roti = facilitator.page.getByTestId("retro-roti");
    for (let step = 0; step < 6 && !(await roti.isVisible()); step++) {
      await facilitator.retroNextPhaseBtn.click();
      await facilitator.page.waitForTimeout(300);
    }

    await facilitator.page.getByTestId("retro-export-wiki").click();
    await facilitator.page.getByTestId("retro-publish-wiki-submit").click();
    await facilitator.page.getByTestId("retro-published-wiki-link").click();

    await expect(facilitator.page.getByTestId("wiki-body")).toContainText("quick reviews");
  });
});
