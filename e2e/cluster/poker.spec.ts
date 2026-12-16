import { expect, test } from "./fixtures";
import { PokerGamePage } from "@fixtures/pages/poker-game-page";

const points = ["1", "2", "3", "5", "8"];

test.describe("Poker game across two instances", { tag: ["@cluster"] }, () => {
  test("people on different instances see each other and each other's events", async ({
    registeredPage,
    onNodeB,
  }) => {
    const game = await registeredPage.createPokerGame({
      name: "e2e cluster poker",
      pointValuesAllowed: points,
      pointAverageRounding: "ceil",
      plans: [{ name: "Cross instance story", type: "Story" }],
      autoFinishVoting: false,
    });
    const facilitator = new PokerGamePage(registeredPage.page);
    const verified = await onNodeB("storage/verifiedStorageState.json");
    const participant = new PokerGamePage(verified.page);

    await facilitator.goto(game.id);
    await participant.goto(game.id);

    // each is told of the other, though their sockets are on different instances
    const names = (page: PokerGamePage) => page.page.getByTestId("user-name");
    await expect(names(facilitator)).toContainText([registeredPage.user.name, verified.user.name], {
      ignoreCase: false,
    });
    await expect(names(participant)).toContainText([registeredPage.user.name, verified.user.name]);

    // starting a vote on the first instance reaches the second
    await facilitator.page.getByTestId("plan-activate").click();
    await expect(participant.page.getByTestId("currentplan-name")).toContainText(
      "Cross instance story",
    );
    await expect(
      participant.page.locator('[data-testid="pointCard"][data-locked="false"]'),
    ).toHaveCount(points.length);

    // a vote on the second instance reaches the first, which can then end the vote and show the result
    await participant.page.locator('[data-testid="pointCard"][data-point="5"]').click();
    await facilitator.page.getByTestId("voting-finish").click();
    await expect(facilitator.page.getByTestId("voteresult-total")).toBeVisible();
    await expect(participant.page.getByTestId("voteresult-total")).toBeVisible();
    // the one vote counted is the second instance's, a 5
    await expect(facilitator.page.getByTestId("voteresult-total")).toContainText("1");
    await expect(facilitator.page.getByTestId("voteresult-average")).toContainText("5");
  });

  test("someone leaving on one instance is gone from the room on the other", async ({
    registeredPage,
    onNodeB,
  }) => {
    const game = await registeredPage.createPokerGame({
      name: "e2e cluster poker leave",
      pointValuesAllowed: points,
      pointAverageRounding: "ceil",
      plans: [],
      autoFinishVoting: false,
    });
    const facilitator = new PokerGamePage(registeredPage.page);
    const verified = await onNodeB("storage/verifiedStorageState.json");
    const participant = new PokerGamePage(verified.page);
    await facilitator.goto(game.id);
    await participant.goto(game.id);
    await expect(facilitator.page.getByTestId("user-card")).toHaveCount(2);

    await verified.context.close();

    await expect(facilitator.page.getByTestId("user-card")).toHaveCount(1);
  });
});
