import { readFile } from "node:fs/promises";
import { expect, test } from "@fixtures/test-setup";
import { createBoard, SketchboardPage, teamMember } from "@fixtures/pages/sketchboard-page";

// a red square, 40 by 40
const png = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAACgAAAAoCAIAAAADnC86AAAAOklEQVR4nO3NQQ0AIBDAsAP/nuGNAvZoFSzZOjNnyNq7HQCjtQAWCwBjtQAWCwBjtQAWCwBjtQCyD7V+AU/bFZEbAAAAAElFTkSuQmCC",
  "base64",
);
const picture = { name: "square.png", mimeType: "image/png", buffer: png };

test.describe("Sketchboard components, pictures and files", { tag: ["@sketchboard"] }, () => {
  let board: SketchboardPage;
  let boards: { api: string; route: string };

  test.beforeEach(async ({ page, testDatabase }) => {
    boards = await teamMember(page, testDatabase);
    const id = await createBoard(page, boards.api);
    board = new SketchboardPage(page, `${boards.api}/${id}`);
    await board.goto(`${boards.route}/${id}`);
  });

  const download = async (format: string) => {
    await board.page.getByTestId("sketchboard-actions").click();
    await board.page.getByTestId("sketchboard-export").click();
    const waiting = board.page.waitForEvent("download");
    await board.choose("Export", format);
    const file = await waiting;

    return { name: file.suggestedFilename(), data: await readFile(await file.path()) };
  };

  test("places a component as a group", async () => {
    await board.button("Components").click();
    await board.button("Form").click();
    await board.click(340, 60);
    await expect.poll(async () => (await board.stored()).elements?.length ?? 0).toBeGreaterThan(5);
    const elements = (await board.stored()).elements;
    expect(new Set(elements.map((el) => el.group)).size).toBe(1);
  });

  test("uploads a picture and shows it", async ({ page }) => {
    await page.locator('input[type=file][accept^="image"]').setInputFiles(picture);
    await board.expectElements([{ type: "image", w: 40, h: 40 }]);
    const [{ image }] = (await board.stored()).elements;
    const served = await page.request.get(`${board.api}/images/${image}`);
    expect(served.headers()["content-type"]).toBe("image/png");
    expect(Buffer.from(await served.body())).toEqual(png);
  });

  test("exports pictures and files, and imports them onto this board and into a new one", async ({
    page,
  }) => {
    await board.draw("Rectangle", [340, 60], [440, 140]);
    await page.locator('input[type=file][accept^="image"]').setInputFiles(picture);
    await board.expectElements([{ type: "rect" }, { type: "image" }]);

    const image = await download("PNG");
    expect(image.name).toBe("Board.png");
    expect(image.data.subarray(1, 4).toString()).toBe("PNG");
    const svg = await download("SVG");
    expect(svg.name).toBe("Board.svg");
    expect(svg.data.toString()).toContain("data:image/png;base64,");
    const json = await download("JSON");
    const file = JSON.parse(json.data.toString());
    expect(file).toMatchObject({ schema: "thunderdome.sketchboard", version: 1, name: "Board" });
    expect(Object.keys(file.images)).toHaveLength(1);

    await page
      .locator('input[type=file][accept*="json"]')
      .setInputFiles({ name: "b.json", mimeType: "application/json", buffer: json.data });
    await expect.poll(async () => (await board.stored()).elements.length).toBe(4);

    await page.goto(boards.route);
    await page
      .locator('input[type=file][accept*="json"]')
      .setInputFiles({ name: "b.json", mimeType: "application/json", buffer: json.data });
    await expect(board.canvas).toBeVisible();
    await expect(page.locator("h1")).toContainText("Board");
    const listed = (await (await page.request.get(boards.api)).json()).data;
    expect(listed.map((b) => b.elementCount).sort()).toEqual([2, 4]);
  });
});
