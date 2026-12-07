import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro facilitator controls", { tag: ["@retro"] }, () => {
  // each test gets its own retro so they can run in parallel
  const newRetro = (registeredPage: { createRetro: (retro: object) => Promise<{ id: string }> }) =>
    registeredPage.createRetro({
      retroName: "e2e retro facilitator controls",
      maxVotes: 3,
      brainstormVisibility: "visible",
      phaseTimeLimits: { group: 10, vote: 5 },
    });

  test("feedback is edited by its author while brainstorming and by a facilitator afterwards", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await newRetro(registeredPage);
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);
    const card = (page: RetroPage, text: string) =>
      page.page.locator('[data-testid="retro-feedback-item"]', { hasText: text });

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro facilitator controls");

    await facilitator.retroPhaseBrainstormBtn.click();
    await participant.retroWorkedWellInput.fill("participant first draft");
    await participant.retroWorkedWellInput.press("Enter");
    await facilitator.retroWorkedWellInput.fill("facilitator words");
    await facilitator.retroWorkedWellInput.press("Enter");

    // while brainstorming everyone edits only their own feedback, facilitators included
    await expect(card(facilitator, "participant first draft")).toBeVisible();
    await expect(
      card(facilitator, "participant first draft").getByTestId("retro-feedback-item-edit"),
    ).toHaveCount(0);

    // the card's text is replaced by the form while editing, so find the form on the page
    await card(participant, "participant first draft")
      .getByTestId("retro-feedback-item-edit")
      .click();
    await participant.page
      .getByTestId("retro-feedback-item-edit-input")
      .fill("participant second draft");
    await participant.page.getByTestId("retro-feedback-item-edit-save").click();

    await expect(card(participant, "participant second draft")).toBeVisible();
    await expect(card(facilitator, "participant second draft")).toBeVisible();
    await expect(card(facilitator, "participant first draft")).toHaveCount(0);

    // once grouping starts, only a facilitator can change feedback
    await facilitator.retroPhaseGroupBtn.click();
    await expect(card(participant, "participant second draft")).toBeVisible();
    await expect(
      card(participant, "participant second draft").getByTestId("retro-feedback-item-edit"),
    ).toHaveCount(0);
    await expect(
      card(participant, "participant second draft").getByRole("button", {
        name: "Delete feedback",
      }),
    ).toHaveCount(0);

    await card(facilitator, "participant second draft")
      .getByTestId("retro-feedback-item-edit")
      .click();
    await facilitator.page.getByTestId("retro-feedback-item-edit-input").fill("moderated words");
    await facilitator.page.getByTestId("retro-feedback-item-edit-save").click();

    await expect(card(participant, "moderated words")).toBeVisible();
    await expect(card(participant, "participant second draft")).toHaveCount(0);
  });

  test("each timed phase has its own countdown and participants can't change the phase", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await newRetro(registeredPage);
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro facilitator controls");

    await facilitator.retroPhaseGroupBtn.click();
    await expect(facilitator.page.getByTestId("phase-timer")).toContainText(/(09|10)m/);
    await expect(participant.page.getByTestId("phase-timer")).toContainText(/(09|10)m/);

    // participants only see the phases, and are told who moves things along
    await expect(participant.page.getByTestId("retro-phase-vote")).toBeDisabled();
    await expect(participant.page.getByTestId("retro-phase-guidance")).toContainText(
      "The facilitator moves the retro on",
    );
    await expect(participant.page.getByTestId("retro-phase-group")).toHaveAttribute(
      "aria-current",
      "step",
    );

    await facilitator.retroPhaseVoteBtn.click();
    await expect(facilitator.page.getByTestId("phase-timer")).toContainText(/0[45]m/);
    await expect(participant.page.getByTestId("phase-timer")).toContainText(/0[45]m/);
  });

  test("going back from voting asks the facilitator first", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await newRetro(registeredPage);
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro facilitator controls");

    await facilitator.retroPhaseVoteBtn.click();
    await expect(participant.page.getByTestId("retro-phase-vote")).toHaveAttribute(
      "aria-current",
      "step",
    );

    await facilitator.retroPhaseGroupBtn.click();
    await expect(facilitator.page.getByTestId("confirm-confirm")).toBeVisible();
    await facilitator.page.getByTestId("confirm-cancel").click();
    await expect(facilitator.page.getByTestId("retro-phase-vote")).toHaveAttribute(
      "aria-current",
      "step",
    );

    await facilitator.retroPhaseGroupBtn.click();
    await facilitator.page.getByTestId("confirm-confirm").click();
    await expect(participant.page.getByTestId("retro-phase-group")).toHaveAttribute(
      "aria-current",
      "step",
    );
  });
});
