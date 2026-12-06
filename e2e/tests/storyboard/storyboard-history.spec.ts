import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

const stories = (bp: StoryboardPage) => bp.page.getByTestId("column-story");

const openHistory = async (bp: StoryboardPage, tab?: "activity" | "snapshots" | "archive") => {
  await bp.page.getByTestId("storyboard-settings").click();
  await bp.page.getByTestId("history-open").click();
  await expect(bp.page.getByTestId("history-modal")).toBeVisible();
  if (tab) await bp.page.getByTestId(`history-tab-${tab}`).click();
};

const closeHistory = async (bp: StoryboardPage) => {
  await bp.page.keyboard.press("Escape");
  await expect(bp.page.getByTestId("history-modal")).toHaveCount(0);
};

const archiveSelected = async (bp: StoryboardPage, index: number) => {
  await bp.page.getByTestId("select-toggle").click();
  await stories(bp).nth(index).click();
  await bp.page.getByTestId("bulk-archive").click();
};

test.describe("Storyboard history, snapshots and archive", { tag: ["@storyboard"] }, () => {
  test("an archived story leaves the board for everyone and is restored from the archive", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e archive", ["Keep", "Shelve"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await expect(stories(guest)).toHaveCount(2);

    await archiveSelected(facilitator, 1);

    await expect(stories(facilitator)).toHaveCount(1);
    await expect(stories(guest)).toHaveCount(1);

    // anyone on the board reads the archive and brings the story back
    await openHistory(guest, "archive");
    await expect(guest.page.getByTestId("archived-story")).toHaveText(/Shelve/);
    await guest.page.getByTestId("archive-restore").click();
    await expect(guest.page.getByTestId("archive-empty")).toBeVisible();
    await closeHistory(guest);

    await expect(stories(guest)).toHaveCount(2);
    await expect(stories(facilitator)).toHaveCount(2);
  });

  test("an archived story is deleted for good only from the archive", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e archive delete", ["Keep", "Drop"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await archiveSelected(bp, 1);
    await expect(stories(bp)).toHaveCount(1);

    await openHistory(bp, "archive");
    await bp.page.getByTestId("archive-delete").click();
    await bp.page.getByTestId("confirm-confirm").click();

    await expect(bp.page.getByTestId("archive-empty")).toBeVisible();
    const res = await registeredPage.page.request.get(`/api/storyboards/${id}/archive`);
    expect((await res.json()).data).toHaveLength(0);
  });

  test("the activity log tells everyone what was done, without what was written", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e activity", ["Plan"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await archiveSelected(facilitator, 0);
    await expect(stories(guest)).toHaveCount(0);

    await openHistory(guest, "activity");

    await expect(guest.page.getByTestId("history-event").first()).toContainText("archived Plan");
    const res = await verifiedPage.page.request.get(`/api/storyboards/${id}/history`);
    expect(res.ok()).toBeTruthy();
    const types = (await res.json()).data.map((event: { type: string }) => event.type);
    expect(types).toEqual(expect.arrayContaining(["add_goal", "add_story", "archive_stories"]));
  });

  test("archiving is taken back and done again from the toolbar and the keyboard", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e undo", ["Stay"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await expect(bp.page.getByTestId("undo")).toBeDisabled();

    await archiveSelected(bp, 0);
    await expect(stories(bp)).toHaveCount(0);
    await expect(bp.page.getByTestId("undo")).toBeEnabled();

    await bp.page.getByTestId("undo").click();
    await expect(stories(bp)).toHaveCount(1);
    await expect(bp.page.getByTestId("redo")).toBeEnabled();

    await bp.page.getByTestId("redo").click();
    await expect(stories(bp)).toHaveCount(0);

    await bp.page.keyboard.press("Control+z");
    await expect(stories(bp)).toHaveCount(1);
    await bp.page.keyboard.press("Control+Shift+z");
    await expect(stories(bp)).toHaveCount(0);
  });

  test("a facilitator puts the board back to a snapshot", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id, storyIds } = await seedStoryboard(registeredPage, "e2e snapshot", ["One", "Two"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);

    await openHistory(facilitator, "snapshots");
    await facilitator.page.getByTestId("snapshot-name").fill("Both stories");
    await facilitator.page.getByTestId("snapshot-save").click();
    await expect(facilitator.page.getByTestId("snapshot")).toHaveText(/Both stories/);
    await closeHistory(facilitator);

    // one story is deleted for good
    const deleted = await registeredPage.page.request.delete(
      `/api/storyboards/${id}/stories/${storyIds[1]}`,
    );
    expect(deleted.ok()).toBeTruthy();
    await expect(stories(guest)).toHaveCount(1);

    await openHistory(facilitator, "snapshots");
    await facilitator.page.getByTestId("snapshot-restore").click();
    await facilitator.page.getByTestId("confirm-confirm").click();
    await expect(facilitator.page.getByTestId("history-modal")).toHaveCount(0);

    await expect(stories(facilitator)).toHaveCount(2);
    await expect(stories(guest)).toHaveCount(2);
  });

  test("only a facilitator sees or uses snapshots", async ({ registeredPage, verifiedPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e snapshot access", ["One"]);
    const guest = new StoryboardPage(verifiedPage.page);
    await guest.goto(id);

    await openHistory(guest);
    await expect(guest.page.getByTestId("history-tab-snapshots")).toHaveCount(0);

    const list = await verifiedPage.page.request.get(`/api/storyboards/${id}/snapshots`);
    expect(list.status()).toBe(403);
    const created = await verifiedPage.page.request.post(`/api/storyboards/${id}/snapshots`, {
      data: { name: "Nope" },
    });
    expect(created.status()).toBe(403);
  });
});
