import { expect, test } from "@fixtures/user-sessions";
import { PokerGamePage } from "@fixtures/pages/poker-game-page";

test.describe("Async Poker Game", { tag: ["@poker"] }, () => {
  test("collects votes on every story and then reviews them", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const game = await registeredPage.createPokerGame({
      name: "e2e async poker",
      pointValuesAllowed: ["1", "2", "3", "5", "?"],
      pointAverageRounding: "ceil",
      plans: [
        { name: "Defeat Loki", type: "Story" },
        { name: "Defeat Thanos", type: "Epic" },
      ],
      autoFinishVoting: true,
      votingMode: "async",
    });
    const facilitator = new PokerGamePage(registeredPage.page);
    const voter = new PokerGamePage(verifiedPage.page);

    await facilitator.goto(game.id);
    await voter.goto(game.id);
    await expect(voter.asyncSetup).toBeVisible();

    await facilitator.openVotingBtn.click();
    await expect(voter.asyncVoting).toBeVisible();

    // the voter works through both stories and sees their own choices
    await voter.asyncPoint("Defeat Loki", "3").click();
    await expect(voter.asyncPoint("Defeat Loki", "3")).toHaveAttribute("aria-pressed", "true");
    await voter.asyncPoint("Defeat Thanos", "2").click();
    await expect(voter.asyncOwnProgress).toContainText("2 of 2");

    // the facilitator sees progress but not the values, and disagrees on one story
    await expect(facilitator.asyncProgressFor(verifiedPage.user.id)).toContainText("2 / 2");
    await facilitator.asyncPoint("Defeat Loki", "3").click();
    await facilitator.asyncPoint("Defeat Thanos", "5").click();
    await expect(facilitator.asyncOwnProgress).toContainText("2 of 2");

    // votes survive a reload
    await verifiedPage.page.reload();
    await expect(voter.asyncPoint("Defeat Thanos", "2")).toHaveAttribute("aria-pressed", "true");

    await facilitator.closeVotingBtn.click();
    await expect(voter.asyncReview).toContainText("1 of 2 stories need discussion");
    await expect(voter.savePointsBtn).toHaveCount(0);

    // the agreed value is suggested, the other story has to be chosen
    const loki = facilitator.asyncReviewStory("Defeat Loki");
    await loki.getByTestId("async-save-points").click();
    await expect(
      voter.asyncReviewStory("Defeat Loki").getByTestId("async-review-points"),
    ).toHaveText("3");

    const thanos = facilitator.asyncReviewStory("Defeat Thanos");
    await thanos.getByRole("combobox").selectOption("5");
    await thanos.getByTestId("async-save-points").click();
    await expect(
      voter.asyncReviewStory("Defeat Thanos").getByTestId("async-review-points"),
    ).toHaveText("5");
  });
});
