import { expect, test } from "./fixtures";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro claims across two instances", { tag: ["@cluster"] }, () => {
  test.setTimeout(90 * 1000);

  test("a card held on one instance can't be picked up on the other", async ({
    registeredPage,
    onNodeB,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e cluster retro claims",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const verified = await onNodeB("storage/verifiedStorageState.json");
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verified.page);
    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e cluster retro claims");

    await facilitator.retroPhaseBrainstormBtn.click();
    await facilitator.retroWorkedWellInput.fill("cluster claim item");
    await facilitator.retroWorkedWellInput.press("Enter");
    await facilitator.retroPhaseGroupBtn.click();

    // the phase and the cards come from the first instance's events
    await expect(participant.page.getByTestId("retro-feedback-item")).toHaveCount(1);
    const card = facilitator.page.locator('[data-testid="retro-feedback-item"]', {
      hasText: "cluster claim item",
    });
    const sameCard = participant.page.locator('[data-testid="retro-feedback-item"]', {
      hasText: "cluster claim item",
    });
    await expect.poll(async () => await card.boundingBox()).not.toBeNull();

    const box = (await card.boundingBox())!;
    const x = box.x + box.width / 2;
    const y = box.y + 20;
    await facilitator.page.mouse.move(x, y);
    await facilitator.page.mouse.down();
    await facilitator.page.mouse.move(x + 10, y + 10, { steps: 4 });
    await facilitator.page.mouse.move(x + 60, y + 60, { steps: 8 });

    // the claim is in the database both instances use, so the second sees it and refuses a second hand
    const badge = sameCard.getByTestId("retro-item-claimed");
    await expect(badge).toBeVisible();
    await expect(badge).toContainText(`${registeredPage.user.name} is moving this card`);
    await expect(sameCard).toHaveAttribute("inert", "");

    // and keeps it past the point the claim would lapse unrenewed
    await participant.page.waitForTimeout(11000);
    await expect(badge).toBeVisible();

    await facilitator.page.mouse.up();
    await expect(sameCard.getByTestId("retro-item-claimed")).toHaveCount(0);
    await expect(sameCard).not.toHaveAttribute("inert", "");
  });
});
