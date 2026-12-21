import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

test.describe("Storyboard activities", { tag: ["@storyboard"] }, () => {
  test("an activity is added over columns, moved, renamed and removed for everyone", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id, goalId } = await seedStoryboard(registeredPage, "e2e activities", ["One"]);
    const added = await registeredPage.page.request.post(`/api/storyboards/${id}/columns`, {
      data: { goalId, name: "Finish" },
    });
    expect(added.ok()).toBeTruthy();

    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await expect(guest.page.getByTestId("column-name")).toHaveText(["Start", "Finish"]);

    const columnSettings = async (column: number) => {
      await facilitator.page.getByTestId("column-actions-menu").nth(column).click();
      await facilitator.page.getByTestId("edit-column-action").click();
    };
    const save = () => facilitator.page.getByRole("button", { name: "Save" }).click();

    // the second column starts an activity
    await columnSettings(1);
    await facilitator.page.getByTestId("column-activity").selectOption("new");
    await facilitator.page.getByLabel("Activity name").fill("Sign up");
    await save();
    await expect(guest.page.getByTestId("activity-name")).toHaveText("Sign up");

    // the first joins it, and they are under one heading
    await columnSettings(0);
    await facilitator.page.getByTestId("column-activity").selectOption({ label: "Sign up" });
    await save();
    await expect(guest.page.getByTestId("activity-heading")).toHaveCount(1);
    const headingWidth = async () =>
      (await guest.page.getByTestId("activity-heading").boundingBox())!.width;
    await expect.poll(headingWidth).toBeGreaterThan(300);

    await facilitator.page.getByTestId("activity-rename").click();
    await facilitator.page.getByLabel("Activity name").fill("Join");
    await save();
    await expect(guest.page.getByTestId("activity-name")).toHaveText("Join");

    // the export names the activity of the column
    const board = await (await registeredPage.page.request.get(`/api/storyboards/${id}`)).json();
    expect(board.data.goals[0].activities.map((a: { name: string }) => a.name)).toEqual(["Join"]);

    await facilitator.page.getByTestId("activity-remove").click();
    await expect(guest.page.getByTestId("activity-heading")).toHaveCount(0);
    await expect(guest.page.getByTestId("column-name")).toHaveCount(2);
  });

  test("moving an activity moves its columns", async ({ registeredPage }) => {
    const { id, goalId, columnId } = await seedStoryboard(registeredPage, "e2e activity move", []);
    const request = registeredPage.page.request;
    const added = await request.post(`/api/storyboards/${id}/columns`, {
      data: { goalId, name: "Alone" },
    });
    expect(added.ok()).toBeTruthy();
    const activity = await request.post(`/api/storyboards/${id}/activities`, {
      data: { name: "Join", columnIds: [columnId] },
    });
    expect(activity.ok()).toBeTruthy();

    const board = new StoryboardPage(registeredPage.page);
    await board.goto(id);
    await expect(board.page.getByTestId("column-name")).toHaveText(["Start", "Alone"]);

    await board.page.getByTestId("activity-move-later").click();

    await expect(board.page.getByTestId("column-name")).toHaveText(["Alone", "Start"]);
    await expect(board.page.getByTestId("activity-move-later")).toBeDisabled();
  });
});
