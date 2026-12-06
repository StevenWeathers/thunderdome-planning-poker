import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";

// a storyboard of one goal and column with the given stories, and the given releases, set up through the API
async function seedStoryboard(
  user: { createStoryboard: (data: object) => Promise<{ id: string }>; page: any },
  name: string,
  stories: string[],
  releases: string[],
) {
  const { id } = await user.createStoryboard({ storyboardName: name });
  const post = async (path: string, data: object) => {
    const res = await user.page.request.post(path, { data });
    expect(res.ok()).toBeTruthy();
    return (await res.json()).data;
  };

  const goal = await post(`/api/storyboards/${id}/goals`, { name: "Sign up" });
  const column = await post(`/api/storyboards/${id}/columns`, { goalId: goal.id, name: "Start" });
  const storyIds: string[] = [];
  for (const storyName of stories) {
    const story = await post(`/api/storyboards/${id}/stories`, {
      goalId: goal.id,
      columnId: column.id,
    });
    const named = await user.page.request.put(`/api/storyboards/${id}/stories/${story.id}/name`, {
      data: { name: storyName },
    });
    expect(named.ok()).toBeTruthy();
    storyIds.push(story.id);
  }
  const releaseIds: string[] = [];
  for (const releaseName of releases) {
    const release = await post(`/api/storyboards/${id}/releases`, { name: releaseName });
    releaseIds.push(release.id);
  }

  return { id, storyIds, releaseIds };
}

test.describe("Storyboard releases", { tag: ["@storyboard"] }, () => {
  test("a story is dragged between releases and back to unscheduled", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e release drag", ["Draggable"], ["MVP"]);
    const bp = new StoryboardPage(registeredPage.page);
    // tall enough to have every lane in view, as a drag can not scroll to its target
    await bp.page.setViewportSize({ width: 1280, height: 1800 });
    await bp.goto(id);
    await bp.page.getByTestId("view-releases").click();

    const mvp = bp.page.getByRole("region", { name: "MVP" });
    const unscheduled = bp.page.getByRole("region", { name: "Unscheduled" });
    await expect(unscheduled.getByTestId("column-story")).toHaveCount(1);
    await expect(mvp.getByTestId("column-story")).toHaveCount(0);

    const drag = async (from: typeof mvp, to: typeof mvp) => {
      const card = from.getByTestId("column-story").first();
      const target = to.getByTestId("release-lane-dropzone");
      const cardBox = (await card.boundingBox())!;
      const targetBox = (await target.boundingBox())!;
      await bp.page.mouse.move(cardBox.x + cardBox.width / 2, cardBox.y + cardBox.height / 2);
      await bp.page.mouse.down();
      await bp.page.mouse.move(cardBox.x + cardBox.width / 2 + 10, cardBox.y + 10, { steps: 5 });
      // the library follows the pointer on a timer, so give it time to pick the card up and to reach the lane
      await bp.page.waitForTimeout(150);
      await bp.page.mouse.move(
        targetBox.x + targetBox.width / 2,
        targetBox.y + targetBox.height / 2,
        {
          steps: 20,
        },
      );
      await bp.page.waitForTimeout(250);
      await bp.page.mouse.up();
    };

    await drag(unscheduled, mvp);
    await expect(mvp.getByTestId("story-name")).toHaveText("Draggable");
    await expect(unscheduled.getByTestId("column-story")).toHaveCount(0);
    await expect(mvp.getByTestId("rollup-open").first()).toHaveText("1 open");

    // scheduled for everyone, not just where it was dropped
    await bp.page.reload();
    await bp.page.getByTestId("view-releases").click();
    await expect(bp.page.getByRole("region", { name: "MVP" }).getByTestId("story-name")).toHaveText(
      "Draggable",
    );

    await drag(
      bp.page.getByRole("region", { name: "MVP" }),
      bp.page.getByRole("region", { name: "Unscheduled" }),
    );
    await expect(
      bp.page.getByRole("region", { name: "Unscheduled" }).getByTestId("story-name"),
    ).toHaveText("Draggable");
    await expect(
      bp.page.getByRole("region", { name: "MVP" }).getByTestId("column-story"),
    ).toHaveCount(0);
  });

  test("a story is scheduled from its form without dragging", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e release form", ["Keyboard"], ["MVP"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await bp.page.getByTestId("column-story").first().click();
    await bp.page.getByLabel("Release").selectOption({ label: "MVP" });
    await bp.page.keyboard.press("Escape");

    await bp.page.getByTestId("view-releases").click();
    await expect(bp.page.getByRole("region", { name: "MVP" }).getByText("Keyboard")).toBeVisible();
  });

  test("deleting a release returns its stories to unscheduled", async ({ registeredPage }) => {
    const { id, storyIds, releaseIds } = await seedStoryboard(
      registeredPage,
      "e2e release delete",
      ["Scheduled", "Waiting"],
      ["MVP", "Later"],
    );
    const assigned = await registeredPage.page.request.put(
      `/api/storyboards/${id}/stories/${storyIds[0]}/release`,
      { data: { releaseId: releaseIds[0] } },
    );
    expect(assigned.ok()).toBeTruthy();

    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await bp.page.getByTestId("view-releases").click();
    await expect(bp.page.getByRole("region", { name: "MVP" }).getByText("Scheduled")).toBeVisible();
    await expect(
      bp.page.getByRole("region", { name: "Unscheduled" }).getByTestId("column-story"),
    ).toHaveCount(1);

    await bp.page.getByTestId("storyboard-settings").click();
    await bp.page.getByTestId("releases-manage").click();
    await bp.page.getByTestId("release-delete").first().click();
    await bp.page.getByTestId("confirm-confirm").click();
    await expect(bp.page.getByTestId("release-item")).toHaveCount(1);
    await bp.page.keyboard.press("Escape");

    await expect(bp.page.getByRole("region", { name: "MVP" })).toHaveCount(0);
    await expect(bp.page.getByRole("region", { name: "Later" })).toHaveCount(1);
    const unscheduled = bp.page.getByRole("region", { name: "Unscheduled" });
    await expect(unscheduled.getByText("Scheduled", { exact: true })).toBeVisible();
    await expect(unscheduled.getByTestId("column-story")).toHaveCount(2);
  });

  test("releases are added and renamed from the settings", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e release manage", ["Story"], []);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);
    await bp.page.getByTestId("view-releases").click();
    await expect(bp.page.getByTestId("release-lanes-empty")).toBeVisible();

    await bp.page.getByTestId("release-add-empty").click();
    await bp.page.getByLabel("Name").fill("Launch");
    await bp.page.getByLabel("Target date").fill("2027-06-30");
    await bp.page.getByTestId("release-save").click();
    await expect(bp.page.getByTestId("release-item-name")).toHaveText(["Launch"]);

    await bp.page.getByTestId("release-edit").click();
    await bp.page.getByLabel("Name").fill("Launch day");
    await bp.page.getByTestId("release-save").click();
    await expect(bp.page.getByTestId("release-item-name")).toHaveText(["Launch day"]);
    await bp.page.keyboard.press("Escape");

    await expect(bp.page.getByRole("region", { name: "Launch day" })).toBeVisible();
    await expect(bp.page.getByTestId("release-lanes-empty")).toHaveCount(0);
  });
});

test.describe("Storyboard releases API", { tag: ["@storyboard", "@api"] }, () => {
  test("rejects a release that is not valid and one that does not exist", async ({
    registeredPage,
  }) => {
    const { id, storyIds, releaseIds } = await seedStoryboard(
      registeredPage,
      "e2e release api",
      ["Story"],
      ["MVP"],
    );
    const request = registeredPage.page.request;

    const noName = await request.post(`/api/storyboards/${id}/releases`, { data: { name: "" } });
    expect(noName.status()).toBe(400);
    const badDate = await request.post(`/api/storyboards/${id}/releases`, {
      data: { name: "Soon", targetDate: "next week" },
    });
    expect(badDate.status()).toBe(400);

    const unknown = "00000000-0000-4000-8000-000000000000";
    const revised = await request.put(`/api/storyboards/${id}/releases/${unknown}`, {
      data: { name: "Ghost" },
    });
    expect(revised.status()).toBe(404);
    const deleted = await request.delete(`/api/storyboards/${id}/releases/${unknown}`);
    expect(deleted.status()).toBe(404);
    const scheduled = await request.put(`/api/storyboards/${id}/stories/${storyIds[0]}/release`, {
      data: { releaseId: unknown },
    });
    expect(scheduled.status()).toBe(404);

    const ok = await request.put(`/api/storyboards/${id}/releases/${releaseIds[0]}`, {
      data: { name: "MVP", description: "First", targetDate: "2027-03-01" },
    });
    expect(ok.ok()).toBeTruthy();
  });

  test("a release of another storyboard can not be used", async ({ registeredPage }) => {
    const mine = await seedStoryboard(registeredPage, "e2e release mine", ["Story"], []);
    const other = await seedStoryboard(registeredPage, "e2e release other", [], ["Theirs"]);

    const res = await registeredPage.page.request.put(
      `/api/storyboards/${mine.id}/stories/${mine.storyIds[0]}/release`,
      { data: { releaseId: other.releaseIds[0] } },
    );

    expect(res.status()).toBe(404);
  });
});
