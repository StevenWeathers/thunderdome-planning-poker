import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

test.describe("Storyboard and Poker Planning", { tag: ["@storyboard", "@poker"] }, () => {
  test("a column is sent to a new game, and the points it is finalized with come back to the cards", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e send to poker", [
      "First story",
      "Second story",
    ]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await expect(bp.page.getByTestId("column-story")).toHaveCount(2);

    await bp.page.getByTestId("column-actions-menu").click();
    await bp.page.getByTestId("send-column-to-poker-action").click();
    await expect(bp.page.getByTestId("send-to-poker-summary")).toContainText("2 stories");
    await bp.page.getByLabel("Game name").fill("e2e sprint game");
    await bp.page.getByTestId("send-to-poker-submit").click();
    await expect(bp.page.getByTestId("send-to-poker-done")).toBeVisible();

    const gamePath = await bp.page.getByTestId("send-to-poker-open").getAttribute("href");
    const gameId = gamePath!.split("/").pop()!;
    const game = await (await registeredPage.page.request.get(`/api/battles/${gameId}`)).json();
    expect(game.data.name).toBe("e2e sprint game");
    expect(game.data.plans.map((plan: { name: string }) => plan.name)).toEqual([
      "First story",
      "Second story",
    ]);

    await bp.page.keyboard.press("Escape");
    await expect(bp.page.getByTestId("story-poker-link")).toHaveCount(2);
    await expect(bp.page.getByTestId("story-points")).toHaveCount(0);

    // the facilitator of the game finalizes a story, which the open storyboard is told of
    const planId = game.data.plans[0].id;
    await registeredPage.page.evaluate(
      ({ gameId, planId }) =>
        new Promise<void>((resolve, reject) => {
          const socket = new WebSocket(
            `${location.protocol === "https:" ? "wss" : "ws"}://${location.host}/api/arena/${gameId}`,
          );
          socket.onopen = () => {
            socket.send(
              JSON.stringify({
                type: "finalize_plan",
                value: JSON.stringify({ planId, planPoints: "5" }),
              }),
            );
            setTimeout(() => {
              socket.close();
              resolve();
            }, 500);
          };
          socket.onerror = () => reject(new Error("socket"));
        }),
      { gameId, planId },
    );

    await expect(bp.page.getByTestId("story-points")).toHaveText("5");
    await expect(bp.page.getByTestId("story-points")).toHaveCount(1);
  });

  test("a story is added to a game the facilitator already has, and only once", async ({
    registeredPage,
  }) => {
    const { id, storyIds } = await seedStoryboard(registeredPage, "e2e add to game", [
      "One",
      "Two",
    ]);
    const game = await registeredPage.createPokerGame({
      name: "e2e existing game",
      pointValuesAllowed: ["1", "2", "3"],
      pointAverageRounding: "ceil",
      plans: [],
      autoFinishVoting: false,
    });
    const send = (ids: string[]) =>
      registeredPage.page.request.post(`/api/storyboards/${id}/poker`, {
        data: { storyIds: ids, gameId: game.id },
      });

    const first = await send([storyIds[0]]);
    expect(first.ok()).toBeTruthy();
    expect((await first.json()).data.added).toBe(1);
    const second = await send(storyIds);
    expect((await second.json()).data.added).toBe(1);

    const plans = (await (await registeredPage.page.request.get(`/api/battles/${game.id}`)).json())
      .data.plans;
    expect(plans.map((plan: { name: string }) => plan.name)).toEqual(["One", "Two"]);
  });

  test("stories are only sent by a facilitator, and only the stories of the storyboard", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id, storyIds } = await seedStoryboard(registeredPage, "e2e send refused", ["One"]);
    const other = await seedStoryboard(registeredPage, "e2e other board", ["Other"]);

    const guest = await verifiedPage.page.request.post(`/api/storyboards/${id}/poker`, {
      data: { storyIds, name: "Not allowed" },
    });
    expect(guest.ok()).toBeFalsy();

    const foreign = await registeredPage.page.request.post(`/api/storyboards/${id}/poker`, {
      data: { storyIds: other.storyIds, name: "Wrong board" },
    });
    expect(foreign.status()).toBe(400);
  });

  test("goals and releases show how much of their points are closed", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(
      registeredPage,
      "e2e progress",
      [
        { name: "Done one", points: "3", status: "done" },
        { name: "Open one", points: "5" },
      ],
      ["MVP"],
    );
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await expect(bp.page.getByTestId("story-progress-percent")).toHaveText("38%");
    await expect(bp.page.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "38");

    await bp.page.getByTestId("view-releases").click();
    await expect(
      bp.page
        .getByRole("region", { name: "Unscheduled" })
        .getByTestId("story-progress-percent")
        .first(),
    ).toHaveText("38%");
  });
});
