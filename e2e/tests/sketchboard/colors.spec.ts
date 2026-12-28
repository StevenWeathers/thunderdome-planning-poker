import { expect, test } from "@fixtures/test-setup";
import { createBoard, SketchboardPage, teamMember } from "@fixtures/pages/sketchboard-page";

test.describe("Custom colors", { tag: ["@sketchboard"] }, () => {
  test("are given to a sketchboard's shapes and kept", async ({ page, testDatabase }) => {
    const { api, route } = await teamMember(page, testDatabase);
    const id = await createBoard(page, api);
    const board = new SketchboardPage(page, `${api}/${id}`);
    await board.goto(`${route}/${id}`);

    await board.draw("Rectangle", [350, 150], [500, 250]);
    const fill = page.getByRole("textbox", {
      name: "Background color: Hex color",
    });
    await fill.fill("336699");
    await fill.press("Enter");

    await board.expectElements([{ type: "rect", fill: "#336699" }]);
    await board.goto(`${route}/${id}`);
    await board.tool("Rectangle");
    // the color already on the board is offered for the next shape
    await board.choose("Stroke color", "Stroke color: #336699");
    await board.drag([350, 300], [500, 400]);
    await board.expectElements([{ fill: "#336699" }, { color: "#336699" }]);
  });

  test("are given to a diagram's shapes and kept", async ({ page, testDatabase }) => {
    const { team } = await teamMember(page, testDatabase);
    const diagrams = `/api/teams/${team.id}/diagrams`;
    const node = {
      id: "a",
      type: "rectangle",
      x: 0,
      y: 0,
      w: 160,
      h: 80,
      text: "Gateway",
      color: "default",
    };
    const made = await page.request.post(diagrams, {
      data: { name: "Brand", data: { nodes: [node], edges: [] } },
    });
    const id = (await made.json()).data.id;
    await page.goto(`/team/${team.id}/diagrams/${id}`);

    const shape = page.getByTestId("diagram-surface").locator("text", { hasText: "Gateway" });
    await shape.click();
    for (const [name, color] of [
      ["Color", "#000080"],
      ["Border color", "#ff0000"],
    ]) {
      const hex = page.getByRole("textbox", {
        name: `${name}: Hex color`,
        exact: true,
      });
      await hex.fill(color);
      await hex.press("Enter");
    }

    // words on a dark fill are white
    await expect(shape).toHaveAttribute("fill", "#ffffff");
    await expect
      .poll(async () => {
        const res = await page.request.get(`${diagrams}/${id}`);
        return (await res.json()).data.data.nodes[0];
      })
      .toMatchObject({ color: "#000080", strokeColor: "#ff0000" });
  });
});
