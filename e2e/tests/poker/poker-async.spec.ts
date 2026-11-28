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

    // the voter works through both stories and sees their own choices
    await voter.asyncPoint("Defeat Loki", "3").click();
    await expect(voter.asyncPoint("Defeat Loki", "3")).toHaveAttribute("aria-pressed", "true");
    await voter.asyncPoint("Defeat Thanos", "2").click();
    await expect(voter.asyncSummary).toContainText("2 of 2");

    // the facilitator sees progress but not the values, and disagrees on one story
    await expect(facilitator.asyncProgressFor(verifiedPage.user.id)).toContainText("2 / 2");
    await facilitator.asyncPoint("Defeat Loki", "3").click();
    await facilitator.asyncPoint("Defeat Thanos", "5").click();
    await expect(facilitator.asyncSummary).toContainText("2 of 2");

    // votes survive a reload
    await verifiedPage.page.reload();
    await expect(voter.asyncPoint("Defeat Thanos", "2")).toHaveAttribute("aria-pressed", "true");

    await facilitator.closeVotingBtn.click();
    await expect(voter.asyncSummary).toContainText("1 of 2 stories need discussion");
    await expect(voter.asyncStory("Defeat Loki")).toHaveCount(1);

    // the agreed value is suggested
    await facilitator.openStory("Defeat Loki");
    await facilitator.asyncStory("Defeat Loki").getByTestId("async-save-points").click();
    await expect(voter.asyncStory("Defeat Loki").getByTestId("plan-points")).toHaveText("3");

    // the other story is revoted in its own row, which opens for everyone
    const thanos = facilitator.asyncStory("Defeat Thanos");
    await facilitator.openStory("Defeat Thanos");
    await thanos.getByTestId("async-revote").click();
    await facilitator.gameDeleteConfirmBtn.click();
    await voter.asyncPoint("Defeat Thanos", "5").click();
    await expect(thanos.getByTestId("async-voted-count")).toHaveText("1 of 2 voted");
    await facilitator.asyncPoint("Defeat Thanos", "5").click();

    // voting finishes itself once everyone voted, and the row offers the agreed value
    await expect(thanos.getByTestId("async-result")).toHaveText("5 × 2");
    await thanos.getByTestId("async-save-points").click();
    await expect(voter.asyncStory("Defeat Thanos").getByTestId("plan-points")).toHaveText("5");
  });
});
