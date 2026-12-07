import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

const stories = (bp: StoryboardPage) => bp.page.getByTestId("column-story");

test.describe("Storyboard accessibility", { tag: ["@storyboard"] }, () => {
  test("a story is named after itself, and the goal toggle says whether it is open", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e a11y names", ["Pay by card"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await expect(stories(bp)).toHaveAttribute("aria-label", "Pay by card");
    const toggle = bp.page.getByTestId("goal-expand");
    await expect(toggle).toHaveAttribute("aria-expanded", "true");
    await toggle.click();
    await expect(toggle).toHaveAttribute("aria-expanded", "false");
  });

  test("the announcements of dragging are on the page for a screen reader", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e a11y dnd", ["One"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await expect(bp.page.locator("#dnd-zone-active")).toContainText("Tab to one of the items");
  });

  test("a story moved with the keyboard is announced", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e a11y announce", ["First", "Second"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await stories(bp).nth(0).focus();
    await bp.page.keyboard.press("Alt+ArrowDown");

    await expect(bp.page.locator("#dnd-action-aria-alert")).toContainText(
      "Moved First to position 2",
    );
  });

  test("the arrow keys step toward the other side when the page reads right to left", async ({
    registeredPage,
  }) => {
    const { id, goalId, storyIds } = await seedStoryboard(registeredPage, "e2e a11y rtl", [
      "Move me",
    ]);
    const second = await registeredPage.page.request.post(`/api/storyboards/${id}/columns`, {
      data: { goalId, name: "Finish" },
    });
    expect(second.ok()).toBeTruthy();
    const finishId = (await second.json()).data.id;
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await bp.page.evaluate(() => (document.dir = "rtl"));

    await stories(bp).nth(0).focus();
    await bp.page.keyboard.press("Alt+ArrowLeft");

    await expect
      .poll(async () => {
        const res = await registeredPage.page.request.get(`/api/storyboards/${id}`);
        const board = (await res.json()).data;
        const column = board.goals[0].columns.find((c: { id: string }) => c.id === finishId);
        return column.stories.map((s: { id: string }) => s.id);
      })
      .toEqual(storyIds);
  });
});
