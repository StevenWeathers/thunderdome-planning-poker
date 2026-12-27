import { expect, test } from "@fixtures/user-sessions";
import { PokerGamePage } from "@fixtures/pages/poker-game-page";

test.describe("Affinity Estimation Poker Game", { tag: ["@poker"] }, () => {
  test("sorts stories into columns and points them all at once", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const game = await registeredPage.createPokerGame({
      name: "e2e affinity poker",
      pointValuesAllowed: ["1", "2", "3", "5", "?"],
      pointAverageRounding: "ceil",
      plans: [
        { name: "Defeat Loki", type: "Story" },
        { name: "Defeat Thanos", type: "Epic" },
      ],
      autoFinishVoting: true,
      votingMode: "affinity",
    });
    const facilitator = new PokerGamePage(registeredPage.page);
    const player = new PokerGamePage(verifiedPage.page);

    await facilitator.goto(game.id);
    await player.goto(game.id);
    await expect(player.affinitySetup).toBeVisible();

    await facilitator.startSortingBtn.click();

    // a move is seen by everyone
    await player.moveAffinityCard("Defeat Loki", "3");
    await expect(facilitator.affinityColumn("3").getByText("Defeat Loki")).toBeVisible();

    // cards can also be dragged by keyboard, tabbing on past the card's own controls to the next column
    const keyboard = registeredPage.page.keyboard;
    await facilitator.affinityCard("Defeat Thanos").focus();
    await keyboard.press("Enter");
    for (const key of ["Tab", "Tab", "Tab", "Enter"]) {
      await keyboard.press(key);
    }
    await expect(player.affinityColumn("1").getByText("Defeat Thanos")).toBeVisible();

    await player.moveAffinityCard("Defeat Thanos", "5");
    await expect(facilitator.affinityColumn("5").getByText("Defeat Thanos")).toBeVisible();

    // in turns only the person on turn moves cards
    await facilitator.page.getByTestId("affinity-style-turns").check();
    await expect(player.page.getByTestId("affinity-turn")).toBeVisible();
    await expect(facilitator.page.getByTestId("affinity-turn")).toBeVisible();
    const mine = await player.page.getByTestId("affinity-pass").isVisible();
    const [onTurn, waiting] = mine ? [player, facilitator] : [facilitator, player];
    await expect(onTurn.page.getByTestId("affinity-turn")).toHaveText("Your turn");
    await expect(waiting.page.getByTestId("affinity-card-move")).toHaveCount(0);
    await onTurn.page.getByTestId("affinity-pass").click();
    await expect(waiting.page.getByTestId("affinity-turn")).toHaveText("Your turn");
    await waiting.moveAffinityCard("Defeat Loki", "2");
    await expect(onTurn.page.getByTestId("affinity-turn")).toHaveText("Your turn");
    await expect(onTurn.affinityColumn("2").getByText("Defeat Loki")).toBeVisible();
    await onTurn.moveAffinityCard("Defeat Loki", "3");
    await facilitator.page.getByTestId("affinity-style-free").check();
    await expect(player.page.getByTestId("affinity-turn")).toHaveCount(0);

    // only the facilitator moves cards in review
    await facilitator.startReviewBtn.click();
    await expect(player.page.getByTestId("affinity-card-move")).toHaveCount(0);
    await facilitator.moveAffinityCard("Defeat Thanos", "2");

    // the facilitator can send the board back to everyone, with the cards where they were
    await facilitator.page.getByTestId("affinity-back-to-sorting").click();
    await expect(player.affinityColumn("2").getByText("Defeat Thanos")).toBeVisible();
    await player.moveAffinityCard("Defeat Loki", "1");
    await expect(facilitator.affinityColumn("1").getByText("Defeat Loki")).toBeVisible();
    await facilitator.startReviewBtn.click();

    // one card can be put to a vote, which freezes the board until it is placed
    await facilitator.page.getByRole("button", { name: "Vote on Defeat Loki" }).click();
    await expect(facilitator.page.getByTestId("affinity-card-move")).toHaveCount(0);
    await player.page.getByRole("radio", { name: "5", exact: true }).click();
    await facilitator.page.getByTestId("affinity-vote-end").click();
    await expect(
      facilitator.page.getByRole("combobox", { name: "Column for this card" }),
    ).toHaveValue("5");
    await facilitator.page
      .getByRole("combobox", { name: "Column for this card" })
      .selectOption("3");
    await facilitator.page.getByTestId("affinity-vote-place").click();
    await expect(player.page.getByTestId("affinity-vote")).toHaveCount(0);

    await facilitator.confirmEstimatesBtn.click();
    await player.page.getByTestId("plans-all").click();
    await expect(player.page.getByTestId("plan-points")).toHaveText(["3", "2"]);

    // the board survives a reload
    await verifiedPage.page.reload();
    await expect(player.affinityColumn("2").getByText("Defeat Thanos")).toBeVisible();

    // a confirmed game can be reopened and confirmed again
    await facilitator.page.getByTestId("affinity-reopen").click();
    await facilitator.moveAffinityCard("Defeat Loki", "5");
    await facilitator.confirmEstimatesBtn.click();
    await player.page.getByTestId("plans-all").click();
    await expect(player.page.getByTestId("plan-points")).toHaveText(["5", "2"]);

    // ending a reopened game puts its cards back where they were last confirmed
    await facilitator.page.getByTestId("affinity-reopen").click();
    await facilitator.moveAffinityCard("Defeat Loki", "1");
    await expect(player.affinityColumn("1").getByText("Defeat Loki")).toBeVisible();
    await facilitator.page.getByRole("button", { name: "Game Settings" }).click();
    await facilitator.page.getByTestId("end-game").click();
    await facilitator.page.locator("#endGameReason").selectOption("Completed");
    await facilitator.page.getByRole("button", { name: "End Game" }).last().click();
    await expect(
      player.page.getByTestId("summary-sorted").getByRole("row", { name: "Defeat Loki 5" }),
    ).toBeVisible();
  });

  test("starts sorting in turns when created that way", async ({ registeredPage }) => {
    const game = await registeredPage.createPokerGame({
      name: "e2e affinity turns",
      pointValuesAllowed: ["1", "2", "3"],
      pointAverageRounding: "ceil",
      plans: [{ name: "Defeat Loki", type: "Story" }],
      autoFinishVoting: true,
      votingMode: "affinity",
      affinitySortStyle: "turns",
    });
    const facilitator = new PokerGamePage(registeredPage.page);

    await facilitator.goto(game.id);
    await expect(facilitator.page.getByTestId("affinity-style-turns")).toBeChecked();
    await facilitator.startSortingBtn.click();

    await expect(facilitator.page.getByTestId("affinity-turn")).toHaveText("Your turn");
  });
});
