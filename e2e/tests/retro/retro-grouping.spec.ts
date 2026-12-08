import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro grouping", { tag: ["@retro"] }, () => {
  test("cards move between groups from a menu, and a facilitator merges and ungroups", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro grouping",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro grouping");

    await facilitator.retroPhaseBrainstormBtn.click();
    for (const content of ["alpha", "beta"]) {
      await facilitator.retroWorkedWellInput.fill(content);
      await facilitator.retroWorkedWellInput.press("Enter");
      await expect(facilitator.page.getByText(content, { exact: true })).toBeVisible();
    }

    await facilitator.retroPhaseGroupBtn.click();
    const groups = (page: RetroPage) => page.page.getByTestId("retro-group");
    for (const person of [facilitator, participant]) {
      await expect(groups(person)).toHaveCount(2);
    }

    // anyone can move a card with the menu, here the participant
    const beta = participant.page.locator('[data-testid="retro-feedback-item"]', {
      hasText: "beta",
    });
    await beta.getByTestId("retro-move-to-group").selectOption({ index: 1 });

    for (const person of [facilitator, participant]) {
      await expect(groups(person)).toHaveCount(1);
      await expect(person.page.getByTestId("retro-group-count")).toHaveText("2 cards");
    }

    // only the facilitator can take the group apart
    await expect(participant.page.getByTestId("retro-group-ungroup")).toHaveCount(0);
    await facilitator.page.getByTestId("retro-group-ungroup").click();
    await facilitator.page.getByTestId("confirm-confirm").click();
    for (const person of [facilitator, participant]) {
      await expect(groups(person)).toHaveCount(2);
    }

    // and put two together again
    await facilitator.page.getByTestId("retro-group-merge").first().selectOption({ index: 1 });
    await facilitator.page.getByTestId("confirm-confirm").click();
    for (const person of [facilitator, participant]) {
      await expect(groups(person)).toHaveCount(1);
      await expect(person.page.getByTestId("retro-group-count")).toHaveText("2 cards");
    }
  });
});
