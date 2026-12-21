import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

test.describe("Storyboard story data", { label: ["@storyboard"] }, () => {
  test("a story is given an assignee, a due date, a label and criteria that show on its card", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e story data", ["Detailed"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await bp.page.getByTestId("column-story").first().click();
    const assignee = bp.page.getByLabel("Assignee");
    await assignee.selectOption({ index: 1 });
    await bp.page.getByLabel("Due date").fill("2001-01-01");

    await bp.page.getByTestId("story-label-new").fill("Backend");
    await bp.page.getByTestId("story-label-add").click();
    await expect(bp.page.getByTestId("story-label-toggle")).toHaveAttribute("aria-pressed", "true");

    await bp.page.getByTestId("story-criterion-new").fill("It works");
    await bp.page.getByTestId("story-criterion-add").click();
    await bp.page.getByTestId("story-criterion-new").fill("It is fast");
    await bp.page.getByTestId("story-criterion-add").click();
    await bp.page.getByTestId("story-criterion-done").first().check();
    await expect(bp.page.getByTestId("criteria-progress")).toContainText("1 of 2");

    await bp.page.getByLabel("Kind of note").selectOption("risk");
    await bp.page.getByTestId("story-note-new").fill("Might be slow");
    await bp.page.getByTestId("story-note-add").click();
    await expect(bp.page.getByTestId("story-note")).toHaveCount(1);

    await bp.page.keyboard.press("Escape");

    const card = bp.page.getByTestId("column-story").first();
    await expect(card.getByTestId("story-assignee")).toBeVisible();
    await expect(card.getByTestId("story-due")).toHaveAttribute("data-due", "overdue");
    await expect(card.getByTestId("story-label")).toHaveText("Backend");
    await expect(card.getByTestId("story-criteria")).toContainText("1/2");
    await expect(card.getByTestId("story-note-risk")).toBeVisible();

    // kept for the next visit
    await bp.page.reload();
    await expect(
      bp.page.getByTestId("column-story").first().getByTestId("story-criteria"),
    ).toContainText("1/2");
  });

  test("a story that waits on another is marked blocked and warned about when scheduled first", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(
      registeredPage,
      "e2e story dependencies",
      ["Foundation", "Feature"],
      ["First", "Second"],
    );
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    // Feature waits on Foundation
    await bp.page.getByTestId("column-story").filter({ hasText: "Feature" }).click();
    await bp.page.getByRole("combobox", { name: "Add dependency" }).selectOption({ index: 1 });
    await bp.page.getByTestId("story-dependency-add").click();
    await expect(bp.page.getByTestId("story-dependency")).toContainText("Foundation");
    // scheduled in the first release, while what it waits on is in the second
    await bp.page.getByLabel("Release", { exact: true }).selectOption({ label: "First" });
    await bp.page.keyboard.press("Escape");

    await bp.page.getByTestId("column-story").filter({ hasText: "Foundation" }).click();
    await bp.page.getByLabel("Release", { exact: true }).selectOption({ label: "Second" });
    await expect(bp.page.getByTestId("story-dependent")).toContainText("Feature");
    await bp.page.keyboard.press("Escape");

    const feature = bp.page.getByTestId("column-story").filter({ hasText: "Feature" });
    await expect(feature.getByTestId("story-blocked")).toBeVisible();
    await expect(feature.getByTestId("story-conflict")).toBeVisible();

    // the card it waits on is picked out while the card is hovered
    await feature.hover();
    await expect(
      bp.page.getByTestId("column-story").filter({ hasText: "Foundation" }),
    ).toHaveAttribute("data-relation", "blocks");
  });

  test("the board is filtered by label", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e story label filter", [
      "Labelged",
      "Plain",
    ]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await bp.page.getByTestId("column-story").filter({ hasText: "Labelged" }).click();
    await bp.page.getByTestId("story-label-new").fill("Urgent");
    await bp.page.getByTestId("story-label-add").click();
    await expect(bp.page.getByTestId("story-label-toggle")).toHaveAttribute("aria-pressed", "true");
    await bp.page.keyboard.press("Escape");

    await bp.page.getByTestId("filters-toggle").click();
    await bp.page.getByLabel("Labels").selectOption({ label: "Urgent" });

    await expect(bp.page.getByTestId("column-story")).toHaveCount(1);
    await expect(bp.page.getByTestId("column-story")).toContainText("Labelged");
  });
});
