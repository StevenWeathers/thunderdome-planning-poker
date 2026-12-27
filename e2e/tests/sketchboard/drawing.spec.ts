import { expect, test } from "@fixtures/test-setup";
import { createBoard, SketchboardPage, teamMember } from "@fixtures/pages/sketchboard-page";

test.describe("Sketchboard drawing", { tag: ["@sketchboard"] }, () => {
  let board: SketchboardPage;

  test.beforeEach(async ({ page, testDatabase }) => {
    const { api, route } = await teamMember(page, testDatabase);
    const id = await createBoard(page, api);
    board = new SketchboardPage(page, `${api}/${id}`);
    await board.goto(`${route}/${id}`);
  });

  test("keeps shapes, lines, writing and pen strokes", async ({ page }) => {
    await board.draw("Rectangle", [320, 40], [440, 120]);
    await board.draw("Diamond", [480, 40], [580, 120]);
    await board.draw("Ellipse", [620, 40], [720, 120]);
    await board.draw("Line", [320, 160], [440, 200]);
    await board.draw("Frame", [620, 160], [760, 260]);
    await board.tool("Draw");
    await board.drag([320, 240], [380, 280], [440, 240]);
    await board.write("Text", [480, 180], "Hello");
    await board.write("Sticky note", [520, 320], "Remember");

    await board.expectElements([
      { type: "rect", w: 120, h: 80 },
      { type: "diamond" },
      { type: "ellipse" },
      { type: "line" },
      { type: "frame" },
      { type: "draw" },
      { type: "text", text: "Hello" },
      { type: "note", text: "Remember" },
    ]);

    await page.reload();
    await expect(board.canvas).toBeVisible();
    expect((await board.stored()).elements).toHaveLength(8);
  });

  test("attaches arrows to the shapes they join, and frees them when one is deleted", async ({
    page,
  }) => {
    await board.draw("Rectangle", [320, 40], [420, 120]);
    await board.draw("Rectangle", [620, 40], [720, 120]);
    await board.draw("Arrow", [370, 80], [670, 80]);
    await expect.poll(async () => (await board.stored()).elements.length).toBe(3);
    const [a, b, arrow] = (await board.stored()).elements;
    expect(arrow).toMatchObject({ from: a.id, to: b.id });

    await board.click(720, 60);
    await page.keyboard.press("Delete");
    await expect.poll(async () => (await board.stored()).elements.at(-1).to).toBeUndefined();
  });

  test("keeps an arrow's type, heads and the points it is dragged through", async ({ page }) => {
    await board.tool("Arrow");
    await board.choose("Arrow type", "Curved");
    await board.choose("Start arrowhead", "Circle");
    await board.choose("End arrowhead", "Triangle");
    await board.drag([320, 200], [720, 200]);
    await board.button("Edit arrow").click();
    await board.drag([520, 200], [520, 320]);

    const arrow = {
      type: "arrow",
      arrowType: "curved",
      startHead: "circle",
      endHead: "triangle",
      points: [expect.any(Number), expect.any(Number)],
    };
    await board.expectElements([arrow]);
    await page.reload();
    await expect(board.canvas).toBeVisible();
    expect((await board.stored()).elements).toMatchObject([arrow]);
  });

  test("undoes, redoes, duplicates and erases", async ({ page }) => {
    await board.draw("Rectangle", [320, 40], [420, 120]);
    await board.expectElements([{ type: "rect" }]);
    await board.button("Undo").click();
    await expect.poll(async () => (await board.stored()).elements?.length ?? 0).toBe(0);
    await board.button("Redo").click();
    await board.expectElements([{ type: "rect" }]);

    await board.click(320, 80);
    await page.keyboard.press("Control+d");
    await board.expectElements([{ type: "rect" }, { type: "rect" }]);

    await board.tool("Eraser");
    await board.drag([300, 20], [500, 160]);
    await expect.poll(async () => (await board.stored()).elements?.length ?? 0).toBe(0);
  });

  test("changes how a shape looks from the properties panel", async ({ page }) => {
    await board.draw("Rectangle", [340, 60], [480, 160]);
    await board.click(340, 100);

    await board.choose("Stroke color", "Red");
    await board.choose("Background color", "Blue");
    await board.choose("Stroke width", "Extra bold");
    await board.choose("Stroke style", "Dashed");
    await board.choose("Sloppiness", "Cartoon");
    await board.choose("Edges", "Rounded");
    await page.getByLabel("Opacity").fill("50");
    await board.button("Link").click();
    await page.getByRole("textbox", { name: "Link address" }).fill("example.com/spec");
    await page.getByRole("button", { name: "Save", exact: true }).click();

    await board.expectElements([
      {
        color: "red",
        fill: "blue",
        strokeWidth: 3,
        dash: "dashed",
        style: "cartoon",
        round: true,
        opacity: 50,
        link: "https://example.com/spec",
      },
    ]);
  });

  test("sets a sticky note's colors and writing", async () => {
    await board.write("Sticky note", [420, 120], "Note");
    await board.click(420, 120);

    await board.choose("Text color", "Red");
    await board.choose("Background color", "Green");
    await board.choose("Font family", "Monospace");
    await board.choose("Font size", "Large");
    await board.choose("Text align", "Align end");
    await board.choose("Vertical align", "Align bottom");

    await board.expectElements([
      { color: "red", fill: "green", font: "mono", fontSize: 22, align: "end", valign: "bottom" },
    ]);
  });

  test("layers, groups and locks", async ({ page }) => {
    await board.draw("Rectangle", [320, 40], [440, 140]);
    await board.draw("Ellipse", [400, 80], [520, 180]);
    await board.click(320, 60);
    await board.button("Bring to front").click();
    await board.expectElements([{ type: "ellipse" }, { type: "rect" }]);
    await board.button("Send to back").click();
    await board.expectElements([{ type: "rect" }, { type: "ellipse" }]);

    await page.keyboard.down("Shift");
    await board.click(520, 130);
    await page.keyboard.up("Shift");
    await board.button("Group").click();
    await expect
      .poll(async () => new Set((await board.stored()).elements.map((el) => el.group)).size)
      .toBe(1);

    await board.button("Lock").click();
    await board.expectElements([{ locked: true }, { locked: true }]);
    await page.keyboard.press("Delete");
    await board.button("Unlock").click();
    await board.expectElements([{ type: "rect" }, { type: "ellipse" }]);
  });

  test("selects with a lasso and fills with the bucket", async ({ page }) => {
    await board.draw("Rectangle", [340, 60], [440, 140]);
    await board.draw("Rectangle", [600, 60], [700, 140]);
    await board.tool("Bucket fill");
    await board.choose("Background color", "Green");
    await board.click(390, 100);
    await board.expectElements([{ fill: "green" }, { type: "rect" }]);

    await board.tool("Lasso");
    await board.drag([320, 40], [480, 40], [480, 180], [320, 180], [320, 60]);
    await page.keyboard.press("Delete");
    await expect
      .poll(async () => (await board.stored()).elements.map((el) => el.x))
      .toHaveLength(1);
  });

  test("colors the canvas, takes over the window and exports", async ({ page }) => {
    await board.button("Canvas background").click();
    await board.button("Blue").click();
    await expect.poll(async () => (await board.stored()).background).toBe("blue");
    await board.button("Canvas background").click();

    const before = (await board.canvas.boundingBox())!;
    await board.button("Full screen").click();
    await expect
      .poll(async () => (await board.canvas.boundingBox())!.width)
      .toBeGreaterThan(before.width);
    await board.canvas.press("Escape");
    await expect(board.button("Full screen")).toBeVisible();

    await board.draw("Rectangle", [340, 60], [440, 140]);
    const download = page.waitForEvent("download");
    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-export").click();
    await board.choose("Export", "JSON");
    expect((await download).suggestedFilename()).toBe("Board.json");
  });
});
