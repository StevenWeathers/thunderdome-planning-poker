import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

const openSetup = async (bp: StoryboardPage) => {
  await bp.page.getByTestId("storyboard-settings").click();
  await bp.page.getByTestId("board-setup").click();
  await expect(bp.page.getByTestId("board-setup-modal")).toBeVisible();
};

const closeSetup = async (bp: StoryboardPage) => {
  await bp.page.keyboard.press("Escape");
  await expect(bp.page.getByTestId("board-setup-modal")).toHaveCount(0);
};

test.describe("Storyboard journey and templates", { tag: ["@storyboard"] }, () => {
  test("a storyboard started from the user journey template has its columns, persona and journey rows", async ({
    registeredPage,
  }) => {
    const list = await registeredPage.page.request.get("/api/storyboard-templates");
    expect(list.ok()).toBeTruthy();
    const templates = (await list.json()).data;
    const names = templates.map((t: { name: string }) => t.name);
    expect(names).toEqual(expect.arrayContaining(["Story map", "User journey", "Impact map"]));
    const journey = templates.find((t: { name: string }) => t.name === "User journey");

    const { id } = await registeredPage.createStoryboard({
      storyboardName: "e2e journey template",
      templateId: journey.id,
    });
    const board = new StoryboardPage(registeredPage.page);
    await board.goto(id);

    await expect(board.page.getByTestId("column-name")).toHaveCount(5);
    await expect(board.page.getByTestId("journey-rows")).toBeVisible();
    await expect(board.page.getByTestId("journey-cell")).toHaveCount(25);
    // the template has a persona that none of its columns speak for yet
    await expect(board.page.getByTestId("column-no-persona")).toHaveCount(5);
  });

  test("the facilitator turns the journey on and what is written in it reaches everyone", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e journey rows", ["One"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await expect(guest.page.getByTestId("column-story")).toHaveCount(1);
    await expect(guest.page.getByTestId("journey-rows")).toHaveCount(0);

    await openSetup(facilitator);
    await facilitator.page.getByTestId("journey-toggle").check();
    await closeSetup(facilitator);
    await expect(guest.page.getByTestId("journey-rows")).toBeVisible();

    const activity = guest.page
      .getByTestId("journey-cell")
      .and(guest.page.locator('[data-row="activity"]'))
      .getByTestId("journey-text");
    await activity.fill("Compares plans");
    await activity.blur();

    await expect(
      facilitator.page
        .locator('[data-testid="journey-cell"][data-row="activity"]')
        .getByTestId("journey-text"),
    ).toHaveValue("Compares plans");

    // a person who comes in later is given it too
    await guest.page.reload();
    await expect(
      guest.page
        .locator('[data-testid="journey-cell"][data-row="activity"]')
        .getByTestId("journey-text"),
    ).toHaveValue("Compares plans");

    await openSetup(facilitator);
    await facilitator.page.getByTestId("journey-toggle").uncheck();
    await closeSetup(facilitator);
    await expect(guest.page.getByTestId("journey-rows")).toHaveCount(0);
  });

  test("a story starts from the story template when the board is set to", async ({
    registeredPage,
  }) => {
    const { id, goalId, columnId } = await seedStoryboard(registeredPage, "e2e story template", []);
    const board = new StoryboardPage(registeredPage.page);
    await board.goto(id);

    await openSetup(board);
    await board.page.getByTestId("story-template-toggle").check();
    await closeSetup(board);

    const added = await registeredPage.page.request.post(`/api/storyboards/${id}/stories`, {
      data: { goalId, columnId },
    });
    expect(added.ok()).toBeTruthy();
    await expect(board.page.getByTestId("column-story")).toHaveCount(1);
    await board.page.getByTestId("column-story").click();

    await expect(board.page.getByText("so that [the benefit].")).toBeVisible();
  });

  test("only an admin saves a template for everyone", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e template scope", ["One"]);

    const global = await registeredPage.page.request.post("/api/admin/storyboard-templates", {
      data: { storyboardId: id, name: "Not for everyone" },
    });
    expect(global.status()).toBe(403);
  });
});
