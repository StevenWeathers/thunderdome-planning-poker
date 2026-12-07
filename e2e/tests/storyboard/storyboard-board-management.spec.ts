import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

const stories = (bp: StoryboardPage) => bp.page.getByTestId("column-story");

test.describe("Storyboard board management", { tag: ["@storyboard"] }, () => {
  test("a goal has a description that everyone sees", async ({ registeredPage, verifiedPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e goal description", ["One"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);

    await facilitator.page.getByTestId("goal-settings").click();
    await facilitator.page.getByTestId("goal-edit").click();
    await facilitator.page.getByLabel("Description (optional)").fill("Get people signed up");
    await facilitator.page.getByRole("button", { name: "Save" }).click();

    await expect(facilitator.page.getByTestId("goal-description")).toHaveText(
      "Get people signed up",
    );
    await expect(guest.page.getByTestId("goal-description")).toHaveText("Get people signed up");
  });

  test("a goal description can't be longer than a thousand characters", async ({
    registeredPage,
  }) => {
    const { id, goalId } = await seedStoryboard(registeredPage, "e2e goal description limit", [
      "One",
    ]);

    const res = await registeredPage.page.request.put(`/api/storyboards/${id}/goals/${goalId}`, {
      data: { name: "Sign up", description: "x".repeat(1001) },
    });

    expect(res.status()).toBe(400);
  });

  test("a facilitator duplicates a storyboard and gets a copy with its stories", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e duplicate", ["Alpha", "Beta"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await bp.page.getByTestId("storyboard-settings").click();
    await bp.page.getByTestId("storyboard-duplicate").click();
    await expect(bp.page.getByTestId("duplicate-name")).toHaveValue("e2e duplicate (copy)");
    await bp.page.getByTestId("duplicate-run").click();

    await expect(bp.page).toHaveURL(new RegExp(`/storyboard/(?!${id})[0-9a-f-]{36}$`));
    await expect(stories(bp)).toHaveCount(2);
    await expect(bp.page.getByText("Alpha")).toBeVisible();
    await expect(bp.page.getByText("Beta")).toBeVisible();
  });

  test("only a facilitator can duplicate", async ({ registeredPage, verifiedPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e duplicate facilitator", ["One"]);

    const res = await verifiedPage.page.request.post(`/api/storyboards/${id}/duplicate`, {
      data: {},
    });

    expect(res.status()).toBe(403);
  });

  test("stories are copied to another storyboard, and moved", async ({ registeredPage }) => {
    const source = await seedStoryboard(registeredPage, "e2e transfer source", ["A", "B", "C"]);
    const target = await seedStoryboard(registeredPage, "e2e transfer target", ["Existing"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(source.id);
    await expect(stories(bp)).toHaveCount(3);

    await bp.page.keyboard.press("s");
    await stories(bp).nth(0).click();
    await stories(bp).nth(1).click();
    await bp.page.getByTestId("bulk-transfer").click();
    await bp.page.getByTestId("transfer-board").selectOption({ label: "e2e transfer target" });
    await bp.page.getByTestId("transfer-run").click();

    await expect(bp.page.getByTestId("bulk-bar")).toHaveCount(0);
    await expect(stories(bp)).toHaveCount(3);
    const copied = await registeredPage.page.request.get(`/api/storyboards/${target.id}`);
    const names = (await copied.json()).data.goals[0].columns[0].stories.map(
      (story: { name: string }) => story.name,
    );
    expect(names).toEqual(["Existing", "A", "B"]);

    await bp.page.keyboard.press("s");
    await stories(bp).nth(2).click();
    await bp.page.getByTestId("bulk-transfer").click();
    await bp.page.getByTestId("transfer-move").click();
    await bp.page.getByTestId("transfer-board").selectOption({ label: "e2e transfer target" });
    await bp.page.getByTestId("transfer-run").click();

    await expect(stories(bp)).toHaveCount(2);
    const moved = await registeredPage.page.request.get(`/api/storyboards/${target.id}`);
    const after = (await moved.json()).data.goals[0].columns[0].stories.map(
      (story: { name: string }) => story.name,
    );
    expect(after).toEqual(["Existing", "A", "B", "C"]);
  });

  test("stories can't be sent to a storyboard the person doesn't facilitate", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const source = await seedStoryboard(registeredPage, "e2e transfer denied", ["A"]);
    const other = await seedStoryboard(verifiedPage, "e2e transfer other", ["Theirs"]);

    const res = await registeredPage.page.request.post(
      `/api/storyboards/${source.id}/stories/transfer`,
      {
        data: {
          targetStoryboardId: other.id,
          goalId: other.goalId,
          columnId: other.columnId,
          storyIds: source.storyIds,
          move: false,
        },
      },
    );

    expect(res.status()).toBe(403);
  });
});
