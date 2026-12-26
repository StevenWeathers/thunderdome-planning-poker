import { expect, test } from "@fixtures/test-setup";
import { createBoard, SketchboardPage, teamMember } from "@fixtures/pages/sketchboard-page";

test.describe("Sketchboard history and versions", { tag: ["@sketchboard"] }, () => {
  test("goes back through history and published versions", async ({ page, testDatabase }) => {
    const boards = await teamMember(page, testDatabase);
    const api = `${boards.api}/${await createBoard(page, boards.api, "Changing")}`;
    const board = new SketchboardPage(page, api);
    const texts = async () => ((await board.stored()).elements ?? []).map((el) => el.text);
    const write = (text: string) =>
      page.request.patch(`${api}/elements`, {
        data: {
          upsert: [
            {
              id: "a",
              type: "text",
              x: 40,
              y: 40,
              w: 200,
              h: 24,
              angle: 0,
              z: 1,
              style: "clean",
              text,
            },
          ],
          remove: [],
        },
      });
    await write("first");
    await page.goto(`${boards.route}/${api.split("/").at(-1)}`);
    await expect(page.getByTestId("sketchboard-canvas")).toBeVisible();

    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-versions").click();
    await page.getByRole("textbox", { name: "Note (optional)" }).fill("The first");
    await page.getByTestId("sketchboard-publish").click();
    await expect(page.getByTestId("sketchboard-version")).toContainText("The first");
    await page.keyboard.press("Escape");

    await page.request.put(`${api}/background`, { data: { background: "blue" } });
    await page.request.patch(`${api}/elements`, { data: { upsert: [], remove: ["a"] } });
    await expect.poll(texts).toEqual([]);

    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-versions").click();
    await page.getByTestId("sketchboard-version-view").click();
    await expect(page.getByTestId("sketchboard-version-image")).toBeVisible();
    await page.getByTestId("sketchboard-version-restore").click();
    await expect.poll(texts).toEqual(["first"]);
    expect((await board.stored()).background ?? "").toBe("");

    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-history").click();
    const entries = page.getByTestId("sketchboard-history-entry");
    await expect(entries.first()).toContainText("Restored: 1 added");
    await expect(entries.last()).toContainText("Created");
    // the entry that removed the writing is the one after the newest
    await entries.nth(1).getByTestId("sketchboard-history-view").click();
    await expect(page.getByTestId("sketchboard-history-image")).toBeVisible();
    await entries.nth(1).getByTestId("sketchboard-history-restore").click();
    await expect.poll(texts).toEqual([]);
  });
});
