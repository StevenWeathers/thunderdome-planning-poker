import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

const openWorkshop = async (bp: StoryboardPage) => {
  await bp.page.getByTestId("storyboard-settings").click();
  await bp.page.getByTestId("workshop-manage").click();
  await expect(bp.page.getByTestId("workshop-modal")).toBeVisible();
};

const closeWorkshop = async (bp: StoryboardPage) => {
  await bp.page.keyboard.press("Escape");
  await expect(bp.page.getByTestId("workshop-modal")).toHaveCount(0);
};

test.describe("Storyboard workshop", { tag: ["@storyboard"] }, () => {
  test("a countdown the facilitator starts runs for everyone until it is stopped", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e workshop timer", ["One"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await expect(guest.page.getByTestId("column-story")).toHaveCount(1);
    await expect(guest.page.getByTestId("workshop-banner")).toHaveCount(0);

    await openWorkshop(facilitator);
    await facilitator.page.getByTestId("workshop-timer-preset").first().click();
    await closeWorkshop(facilitator);

    await expect(guest.page.getByTestId("workshop-timer")).toBeVisible();
    await expect(guest.page.getByTestId("workshop-timer-stop")).toHaveCount(0);
    const remaining = Number(
      await guest.page.getByTestId("workshop-timer").getAttribute("data-remaining"),
    );
    expect(remaining).toBeGreaterThan(0);
    expect(remaining).toBeLessThanOrEqual(60);

    // a person who comes in later is told of it too
    await guest.page.reload();
    await expect(guest.page.getByTestId("workshop-timer")).toBeVisible();

    await facilitator.page.getByTestId("workshop-timer-stop").click();
    await expect(guest.page.getByTestId("workshop-timer")).toHaveCount(0);
    await expect(facilitator.page.getByTestId("workshop-timer")).toHaveCount(0);
  });

  test("pausing editing stops everyone but the facilitator from changing the board", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e workshop pause", ["One"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await expect(guest.page.getByTestId("column-story")).toHaveCount(1);

    await openWorkshop(facilitator);
    await facilitator.page.getByTestId("workshop-pause-toggle").check();
    await closeWorkshop(facilitator);
    await expect(guest.page.getByTestId("workshop-paused")).toBeVisible();

    const board = (page: StoryboardPage["page"]) => `/api/storyboards/${id}/goals`;
    const blocked = await verifiedPage.page.request.post(board(guest.page), {
      data: { name: "Not now" },
    });
    expect(blocked.ok()).toBeFalsy();
    const allowed = await registeredPage.page.request.post(board(facilitator.page), {
      data: { name: "Go on" },
    });
    expect(allowed.ok()).toBeTruthy();

    await facilitator.page.getByTestId("workshop-resume").click();
    await expect(guest.page.getByTestId("workshop-paused")).toHaveCount(0);
    const resumed = await verifiedPage.page.request.post(board(guest.page), {
      data: { name: "Now" },
    });
    expect(resumed.ok()).toBeTruthy();
  });

  test("a brainstorm keeps new stories to their author until the facilitator reveals them", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id, goalId, columnId } = await seedStoryboard(
      registeredPage,
      "e2e workshop brainstorm",
      [],
    );
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await expect(guest.page.getByTestId("workshop-banner")).toHaveCount(0);

    await openWorkshop(facilitator);
    await facilitator.page.getByTestId("workshop-brainstorm-toggle").check();
    await closeWorkshop(facilitator);
    await expect(guest.page.getByTestId("workshop-brainstorm")).toBeVisible();

    const add = await verifiedPage.page.request.post(`/api/storyboards/${id}/stories`, {
      data: { goalId, columnId },
    });
    expect(add.ok()).toBeTruthy();
    const story = (await add.json()).data;
    const named = await verifiedPage.page.request.put(
      `/api/storyboards/${id}/stories/${story.id}/name`,
      {
        data: { name: "The guest's secret idea" },
      },
    );
    expect(named.ok()).toBeTruthy();

    // the author sees their own idea, the facilitator only that there is one
    await expect(guest.page.getByTestId("story-name")).toHaveText("The guest's secret idea");
    await expect(facilitator.page.getByTestId("story-masked")).toHaveCount(1);
    await expect(facilitator.page.getByText("The guest's secret idea")).toHaveCount(0);
    await expect(facilitator.page.getByTestId("workshop-reveal-stories")).toBeVisible();

    await facilitator.page.getByTestId("workshop-reveal-stories").click();

    await expect(facilitator.page.getByTestId("story-name")).toHaveText("The guest's secret idea");
    await expect(facilitator.page.getByTestId("story-masked")).toHaveCount(0);
    await expect(facilitator.page.getByTestId("workshop-reveal-stories")).toHaveCount(0);
  });

  test("dot voting hides the counts until the facilitator reveals them", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e workshop dots", ["Alpha", "Beta"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await expect(guest.page.getByTestId("column-story")).toHaveCount(2);

    await openWorkshop(facilitator);
    await facilitator.page.getByTestId("workshop-dots-start").click();
    await closeWorkshop(facilitator);
    await expect(guest.page.getByTestId("workshop-dots-left")).toHaveText(/5 of 5/);

    const alpha = (page: StoryboardPage["page"]) =>
      page.getByTestId("column-story").filter({ hasText: "Alpha" });
    await alpha(guest.page).getByTestId("story-dot-add").click();
    await alpha(guest.page).getByTestId("story-dot-add").click();
    await alpha(facilitator.page).getByTestId("story-dot-add").click();
    await expect(guest.page.getByTestId("workshop-dots-left")).toHaveText(/3 of 5/);
    await expect(alpha(guest.page).getByTestId("story-dot-mine")).toHaveText("2");
    // what other people put is not shown while voting
    await expect(alpha(facilitator.page).getByTestId("story-dot-mine")).toHaveText("1");
    await expect(guest.page.getByTestId("story-dot-count")).toHaveCount(0);

    await facilitator.page.getByTestId("workshop-reveal-dots").click();

    await expect(alpha(guest.page).getByTestId("story-dot-count")).toContainText("3");
    await expect(alpha(facilitator.page).getByTestId("story-dot-count")).toContainText("3");

    await facilitator.page.getByTestId("workshop-end-dots").click();
    await expect(guest.page.getByTestId("workshop-dots")).toHaveCount(0);
    await expect(guest.page.getByTestId("story-dot-count")).toHaveCount(0);
  });
});
