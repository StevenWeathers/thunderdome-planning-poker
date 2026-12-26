import { expect, test } from "@fixtures/test-setup";
import {
  createBoard,
  SketchboardPage,
  teammate,
  teamMember,
} from "@fixtures/pages/sketchboard-page";

test.describe("Sketchboard collaboration", { tag: ["@sketchboard"] }, () => {
  test("shows each what the other does, and holds what one is changing", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { api, route, team } = await teamMember(page, testDatabase);
    const id = await createBoard(page, api);
    const other = await teammate(browser, testDatabase, team.id);
    const ann = new SketchboardPage(page, `${api}/${id}`);
    const bob = new SketchboardPage(other.page, `${api}/${id}`);
    await ann.goto(`${route}/${id}`);
    await bob.goto(`${route}/${id}`);
    await expect(page.getByRole("button", { name: other.user.name })).toBeVisible();

    await ann.draw("Rectangle", [340, 60], [440, 140]);
    await ann.expectElements([{ x: expect.any(Number), type: "rect" }]);
    const [made] = (await ann.stored()).elements;

    // Ann takes hold of it and keeps hold, so Bob can't move it
    const grip = await ann.at(340, 100);
    await page.mouse.move(grip.x, grip.y);
    await page.mouse.down();
    await page.mouse.move(grip.x, grip.y + 80, { steps: 5 });
    await other.page.waitForTimeout(1000);
    await bob.drag([340, 180], [640, 180]);
    await page.mouse.up();
    await expect.poll(async () => (await ann.stored()).elements[0].y).toBeGreaterThan(made.y + 50);
    expect((await ann.stored()).elements[0].x).toBeCloseTo(made.x, 0);

    // once let go of, Bob can
    await other.page.waitForTimeout(1000);
    await bob.drag([340, 180], [640, 180]);
    await expect.poll(async () => (await bob.stored()).elements[0].x).toBeGreaterThan(made.x + 250);

    await ann.button("Canvas background").click();
    await ann.choose("Canvas background", "Yellow");
    await expect
      .poll(() =>
        bob.canvas.evaluate((canvas) => getComputedStyle(canvas.parentElement!).backgroundColor),
      )
      .toBe("rgb(253, 248, 220)");
    await other.page.context().close();
  });

  test("shows a laser trail to others and saves nothing of it", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { api, route, team } = await teamMember(page, testDatabase);
    const id = await createBoard(page, api);
    const other = await teammate(browser, testDatabase, team.id);
    const ann = new SketchboardPage(page, `${api}/${id}`);
    const bob = new SketchboardPage(other.page, `${api}/${id}`);
    await ann.goto(`${route}/${id}`);
    await bob.goto(`${route}/${id}`);
    await expect(page.getByRole("button", { name: other.user.name })).toBeVisible();
    const painted = () =>
      other.page
        .locator("canvas[aria-hidden=true]")
        .last()
        .evaluate((canvas: HTMLCanvasElement) =>
          canvas
            .getContext("2d")!
            .getImageData(0, 0, canvas.width, canvas.height)
            .data.some((value, i) => i % 4 === 3 && value > 0),
        );

    await ann.tool("Laser pointer");
    await ann.drag([340, 100], [640, 200]);
    await expect.poll(painted).toBe(true);
    await expect.poll(painted).toBe(false);
    expect((await ann.stored()).elements ?? []).toHaveLength(0);
    await other.page.context().close();
  });

  test("tells those on a board that it was deleted", async ({ page, browser, testDatabase }) => {
    const { api, route, team } = await teamMember(page, testDatabase);
    const id = await createBoard(page, api);
    const other = await teammate(browser, testDatabase, team.id);
    const bob = new SketchboardPage(other.page, `${api}/${id}`);
    await bob.goto(`${route}/${id}`);
    await other.page.waitForTimeout(500);

    await page.request.delete(`${api}/${id}`);
    await expect(other.page.getByRole("alert")).toContainText("Sketchboard deleted.");
    await other.page.context().close();
  });
});
