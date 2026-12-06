import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

const stories = (page: StoryboardPage["page"]) => page.getByTestId("column-story");
const names = (page: StoryboardPage["page"]) => page.getByTestId("story-name");

test.describe("Storyboard navigation", { tag: ["@storyboard"] }, () => {
  test("filters keep to the URL and apply again on reload", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e filters", [
      { name: "Red one", color: "red" },
      { name: "Blue one", color: "blue" },
      { name: "Finished", status: "done" },
    ]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await expect(stories(bp.page)).toHaveCount(3);

    await bp.page.getByTestId("filters-toggle").click();
    await bp.page.getByTestId("filter-color").and(bp.page.locator('[data-color="red"]')).click();
    await expect(stories(bp.page)).toHaveCount(1);
    await expect(names(bp.page)).toHaveText(["Red one"]);
    await expect(bp.page).toHaveURL(/color=red/);

    await bp.page.reload();
    await expect(names(bp.page)).toHaveText(["Red one"]);
    await expect(bp.page.getByTestId("filters-count")).toHaveText("1");

    await bp.page.getByTestId("filters-clear").click();
    await expect(stories(bp.page)).toHaveCount(3);
    await expect(bp.page).not.toHaveURL(/color=/);
  });

  test("closed stories are hidden with the toggle or the h key", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e hide closed", [
      "Open one",
      { name: "Closed one", status: "done" },
    ]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await expect(stories(bp.page)).toHaveCount(2);

    await bp.page.getByTestId("hide-closed").click();
    await expect(names(bp.page)).toHaveText(["Open one"]);

    await bp.page.keyboard.press("h");
    await expect(stories(bp.page)).toHaveCount(2);
  });

  test("search highlights the matches and jumps between them", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e search", [
      "Reset password",
      "Update profile",
      "Password rules",
    ]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await expect(stories(bp.page)).toHaveCount(3);

    await bp.page.keyboard.press("f");
    await expect(bp.page.getByTestId("story-search")).toBeFocused();
    await bp.page.keyboard.type("password");

    await expect(bp.page.getByTestId("search-count")).toHaveText("2 stories");
    await expect(bp.page.locator('[data-testid="column-story"][data-hit="true"]')).toHaveCount(2);
    await expect(bp.page.locator("mark")).toHaveCount(2);
    await expect(bp.page).toHaveURL(/q=password/);

    await bp.page.keyboard.press("Enter");
    await expect(bp.page.getByTestId("search-count")).toHaveText("1 of 2");
    await expect(bp.page.locator('[data-activehit="true"]')).toContainText("Reset password");
    await bp.page.getByTestId("search-next").click();
    await expect(bp.page.getByTestId("search-count")).toHaveText("2 of 2");
    await expect(bp.page.locator('[data-activehit="true"]')).toContainText("Password rules");
  });

  test("collapsed goals and columns stay collapsed on reload", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e collapse", ["One", "Two"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await bp.page.getByTestId("column-collapse").click();
    await expect(stories(bp.page)).toHaveCount(0);
    await bp.page.reload();
    await expect(bp.page.getByTestId("column-expand")).toBeVisible();
    await expect(stories(bp.page)).toHaveCount(0);

    await bp.page.getByTestId("column-expand").click();
    await expect(stories(bp.page)).toHaveCount(2);

    await bp.page.getByTestId("goal-expand").click();
    await expect(stories(bp.page)).toHaveCount(0);
    await bp.page.reload();
    await expect(stories(bp.page)).toHaveCount(0);
    await bp.page.getByTestId("goal-expand").click();
    await expect(stories(bp.page)).toHaveCount(2);
  });

  test("selected stories are changed together", async ({ registeredPage }) => {
    const { id, storyIds } = await seedStoryboard(
      registeredPage,
      "e2e bulk",
      ["A", "B", "C"],
      ["MVP"],
    );
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await expect(stories(bp.page)).toHaveCount(3);

    await bp.page.keyboard.press("s");
    await expect(bp.page.getByTestId("bulk-bar")).toBeVisible();
    await stories(bp.page).nth(0).click();
    await stories(bp.page).nth(1).click();
    await expect(bp.page.getByTestId("bulk-count")).toHaveText("2 selected");

    await bp.page.getByTestId("bulk-color").selectOption("red");
    await expect(bp.page.locator('[data-testid="column-story"].story-red')).toHaveCount(2);

    await bp.page.getByTestId("bulk-close").click();
    await expect(bp.page.locator('[data-testid="story-name"].line-through')).toHaveCount(2);

    await bp.page.getByTestId("bulk-release").selectOption({ label: "MVP" });
    await bp.page.getByTestId("bulk-done").click();
    await expect(bp.page.getByTestId("bulk-bar")).toHaveCount(0);

    // changed for everyone, and the story left out is untouched
    const res = await registeredPage.page.request.get(`/api/storyboards/${id}`);
    expect(res.ok()).toBeTruthy();
    const goals = (await res.json()).data.goals;
    const all = goals.flatMap((goal: any) => goal.columns.flatMap((column: any) => column.stories));
    const byId = Object.fromEntries(all.map((story: any) => [story.id, story]));
    expect(byId[storyIds[0]]).toMatchObject({ color: "red", status: "done" });
    expect(byId[storyIds[1]]).toMatchObject({ color: "red", status: "done" });
    expect(byId[storyIds[2]].status).toBe("todo");
    expect(byId[storyIds[2]].release_id).toBeFalsy();
    expect(byId[storyIds[0]].release_id).toBeTruthy();
  });

  test("selected stories are deleted after confirmation", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e bulk delete", ["Keep", "Drop"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await bp.page.getByTestId("select-toggle").click();
    await stories(bp.page).nth(1).click();
    await bp.page.getByTestId("bulk-delete").click();
    await bp.page.getByTestId("confirm-confirm").click();

    await expect(names(bp.page)).toHaveText(["Keep"]);
  });

  test("a story is moved with the keyboard instead of dragging", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e keyboard move", [
      "First",
      "Second",
      "Third",
    ]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await stories(bp.page).nth(0).focus();
    await bp.page.keyboard.press("Alt+ArrowDown");
    await expect(names(bp.page)).toHaveText(["Second", "First", "Third"]);
    // the focus stays with the story that moved
    await expect(stories(bp.page).nth(1)).toBeFocused();

    await bp.page.keyboard.press("Alt+ArrowUp");
    await expect(names(bp.page)).toHaveText(["First", "Second", "Third"]);

    await bp.page.reload();
    await expect(names(bp.page)).toHaveText(["First", "Second", "Third"]);
  });

  test("a story is moved to another goal and column from the dialog", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e move dialog", ["Mover", "Stayer"]);
    const post = (path: string, data: object) => registeredPage.page.request.post(path, { data });
    const goal = (await (await post(`/api/storyboards/${id}/goals`, { name: "Checkout" })).json())
      .data;
    await post(`/api/storyboards/${id}/columns`, { goalId: goal.id, name: "Pay" });
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await stories(bp.page).filter({ hasText: "Mover" }).focus();
    await bp.page.keyboard.press("m");
    await bp.page.getByTestId("move-goal").selectOption({ label: "Checkout" });
    await bp.page.getByTestId("move-story-submit").click();

    const checkout = bp.page.getByTestId("storyboard-goal").filter({ hasText: "Checkout" });
    await expect(checkout.getByTestId("story-name")).toHaveText(["Mover"]);
    await expect(stories(bp.page).filter({ hasText: "Mover" })).toBeFocused();
    const first = bp.page.getByTestId("storyboard-goal").filter({ hasText: "Sign up" });
    await expect(first.getByTestId("story-name")).toHaveText(["Stayer"]);
  });

  test("the shortcuts are listed, and n adds a story to the column of the focused one", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e shortcuts", ["Existing"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await expect(stories(bp.page)).toHaveCount(1);

    await bp.page.keyboard.press("k");
    await expect(bp.page.getByRole("dialog", { name: "Keyboard shortcuts" })).toBeVisible();
    await bp.page.keyboard.press("Escape");
    await expect(bp.page.getByRole("dialog")).toHaveCount(0);

    await stories(bp.page).first().focus();
    await bp.page.keyboard.press("n");
    await expect(stories(bp.page)).toHaveCount(2);
  });

  test("zoom and compact cards are remembered", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e view", ["Card"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    const height = async () => (await names(bp.page).first().boundingBox())!.height;
    const full = await height();

    await bp.page.getByTestId("compact-toggle").click();
    await expect.poll(height).toBeLessThan(full);
    await bp.page.reload();
    await expect.poll(height).toBeLessThan(full);
    await expect(bp.page.getByTestId("compact-toggle")).toHaveAttribute("aria-pressed", "true");
  });
});

test.describe("Storyboard filters and releases", { tag: ["@storyboard"] }, () => {
  test("the release filter carries over to the release lanes", async ({ registeredPage }) => {
    const { id, storyIds, releaseIds } = await seedStoryboard(
      registeredPage,
      "e2e release filter",
      ["Soon", "Later"],
      ["MVP"],
    );
    const assigned = await registeredPage.page.request.put(
      `/api/storyboards/${id}/stories/${storyIds[0]}/release`,
      {
        data: { releaseId: releaseIds[0] },
      },
    );
    expect(assigned.ok()).toBeTruthy();
    const bp = new StoryboardPage(registeredPage.page);

    await bp.page.goto(`/storyboard/${id}?release=unscheduled`);
    await expect(names(bp.page)).toHaveText(["Later"]);
    await bp.page.getByTestId("view-releases").click();
    await expect(
      bp.page.getByRole("region", { name: "MVP" }).getByTestId("column-story"),
    ).toHaveCount(0);
    await expect(
      bp.page.getByRole("region", { name: "Unscheduled" }).getByTestId("column-story"),
    ).toHaveCount(1);
  });
});
