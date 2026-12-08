import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro discussion", { tag: ["@retro"] }, () => {
  test("the facilitator walks everyone through the groups, most votes first", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro discussion",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro discussion");

    await facilitator.retroPhaseBrainstormBtn.click();
    await facilitator.retroWorkedWellInput.fill("alpha idea");
    await facilitator.retroWorkedWellInput.press("Enter");
    await participant.retroWorkedWellInput.fill("beta idea");
    await participant.retroWorkedWellInput.press("Enter");
    await expect(facilitator.page.getByTestId("retro-feedback-item")).toHaveCount(2);

    await facilitator.retroPhaseGroupBtn.click();
    await facilitator.retroPhaseVoteBtn.click();

    // everyone votes for the beta idea
    for (const page of [facilitator.page, participant.page]) {
      await page
        .getByRole("article")
        .filter({ hasText: "beta idea" })
        .getByRole("button", { name: /^Vote for/ })
        .click();
    }
    await expect(
      facilitator.page
        .getByRole("article")
        .filter({ hasText: "beta idea" })
        .getByLabel("2 total votes"),
    ).toBeVisible();

    await facilitator.retroNextPhaseBtn.click();

    // the group with the most votes is the first to be discussed, for everyone
    for (const page of [facilitator.page, participant.page]) {
      await expect(page.getByTestId("retro-discuss")).toBeVisible();
      await expect(page.getByTestId("retro-discuss-group")).toHaveCount(2);
      await expect(page.getByTestId("retro-discuss-now")).toHaveCount(1);
      await expect(page.getByTestId("retro-feedback-item")).toHaveCount(1);
      await expect(page.getByTestId("retro-feedback-item")).toContainText("beta idea");
    }
    // a participant has no controls
    await expect(participant.page.getByTestId("retro-discuss-toggle")).toHaveCount(0);

    // moving on takes everyone to the next group
    await facilitator.page.getByTestId("retro-discuss-next").click();
    for (const page of [facilitator.page, participant.page]) {
      await expect(page.getByTestId("retro-feedback-item")).toContainText("alpha idea");
    }

    // it is marked as discussed for everyone
    await facilitator.page.getByTestId("retro-discuss-toggle").click();
    for (const page of [facilitator.page, participant.page]) {
      await expect(page.getByTestId("retro-discuss-done")).toHaveCount(1);
    }

    // a participant can look at another group without moving anyone else
    await participant.page
      .getByTestId("retro-discuss-group")
      .filter({ hasNot: participant.page.getByTestId("retro-discuss-now") })
      .click();
    await expect(participant.page.getByTestId("retro-discuss-looking")).toBeVisible();
    await expect(participant.page.getByTestId("retro-feedback-item")).toContainText("beta idea");
    await expect(facilitator.page.getByTestId("retro-feedback-item")).toContainText("alpha idea");
    await participant.page.getByTestId("retro-discuss-back").click();
    await expect(participant.page.getByTestId("retro-feedback-item")).toContainText("alpha idea");

    // the action items are added while discussing and survive moving on
    await participant.page.getByTestId("retro-discuss-add-action").click();
    await expect(participant.retroActionItemInput).toBeFocused();
    await participant.retroActionItemInput.fill("fix the deploys");
    await participant.retroActionItemInput.press("Enter");
    await expect(facilitator.page.getByText("fix the deploys")).toBeVisible();
    await facilitator.retroNextPhaseBtn.click();
    await expect(participant.page.getByText("fix the deploys")).toBeVisible();
    await expect(participant.page.getByTestId("retro-discuss")).toHaveCount(0);
  });

  test("a retro created without a discussion goes from the vote to the action items", async ({
    registeredPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro no discussion",
      maxVotes: 3,
      brainstormVisibility: "visible",
      discussionPhase: false,
    });
    const facilitator = new RetroPage(registeredPage.page);

    await facilitator.goto(retro.id);
    await expect(facilitator.retroPhaseVoteBtn).toBeVisible();
    await expect(facilitator.retroPhaseDiscussBtn).toHaveCount(0);

    await facilitator.retroPhaseVoteBtn.click();
    await facilitator.retroNextPhaseBtn.click();

    await expect(
      facilitator.page.getByText("Add action items. Grouping and voting are now closed."),
    ).toBeVisible();
  });
});
