import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro grouping with several people", { tag: ["@retro"] }, () => {
  let retro = { id: "" };

  test.beforeAll(async ({ registeredPage }) => {
    retro = await registeredPage.createRetro({
      retroName: "e2e retro claims",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
  });

  test("others see who is moving a card or renaming a group", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro claims");

    await facilitator.retroPhaseBrainstormBtn.click();
    await facilitator.retroWorkedWellInput.fill("claim test item 1");
    await facilitator.retroWorkedWellInput.press("Enter");
    await facilitator.retroWorkedWellInput.fill("claim test item 2");
    await facilitator.retroWorkedWellInput.press("Enter");
    await facilitator.retroPhaseGroupBtn.click();

    // the participant follows the facilitator into the group phase
    await expect(participant.page.getByTestId("retro-feedback-item")).toHaveCount(2);
    const card = facilitator.page.locator('[data-testid="retro-feedback-item"]', {
      hasText: "claim test item 1",
    });
    const sameCard = participant.page.locator('[data-testid="retro-feedback-item"]', {
      hasText: "claim test item 1",
    });
    await expect(card).toBeVisible();

    // the board is rebuilt as events arrive, so wait until the card has a place on the page
    await expect.poll(async () => await card.boundingBox()).not.toBeNull();

    // pick the card up and hold it
    const box = (await card.boundingBox())!;
    const x = box.x + box.width / 2;
    const y = box.y + 20;
    await facilitator.page.mouse.move(x, y);
    await facilitator.page.mouse.down();
    await facilitator.page.mouse.move(x + 10, y + 10, { steps: 4 });
    await facilitator.page.mouse.move(x + 60, y + 60, { steps: 8 });

    // the participant sees who has it, and can't pick it up
    const badge = sameCard.getByTestId("retro-item-claimed");
    await expect(badge).toBeVisible();
    await expect(badge).toContainText(`${registeredPage.user.name} is moving this card`);
    await expect(sameCard).toHaveAttribute("inert", "");

    // it stays claimed for as long as it is held, beyond the point the server would drop an unrenewed claim
    await participant.page.waitForTimeout(11000);
    await expect(badge).toBeVisible();

    // and is free again once it is dropped
    await facilitator.page.mouse.up();
    await expect(sameCard.getByTestId("retro-item-claimed")).toHaveCount(0);
    await expect(sameCard).not.toHaveAttribute("inert", "");

    // a group name is claimed while it has focus
    const groupName = facilitator.retroGroupNameInput.first();
    await groupName.focus();
    const groupBadge = participant.page.getByTestId("retro-group-claimed").first();
    await expect(groupBadge).toContainText(`${registeredPage.user.name} is renaming this group`);
    await expect(participant.page.locator('input[name="groupName"]').first()).toBeDisabled();

    await groupName.blur();
    await expect(participant.page.getByTestId("retro-group-claimed")).toHaveCount(0);
  });
});
