import { expect, test } from "@fixtures/test-setup";
import { createBoard, teamMember } from "@fixtures/pages/sketchboard-page";

const rect = {
  id: "a",
  type: "rect",
  x: 200,
  y: 200,
  w: 160,
  h: 90,
  angle: 0,
  z: 1,
  style: "clean",
  text: "Cart",
};

test.describe("Sketchboard connections", { tag: ["@sketchboard"] }, () => {
  test("links a shape to another board, which its ID still finds", async ({
    page,
    testDatabase,
  }) => {
    const boards = await teamMember(page, testDatabase);
    const other = await createBoard(page, boards.api, "Target board");
    const id = await createBoard(page, boards.api, "Source board");

    const found = await page.request.get(`${boards.api}/${id}/link-targets?kind=sketchboard`);
    expect((await found.json()).data).toEqual([
      { type: "sketchboard", id: other, label: "Target board", path: `/sketchboards/${other}` },
    ]);
    const saved = await page.request.patch(`${boards.api}/${id}/elements`, {
      data: {
        upsert: [{ ...rect, link: `/sketchboards/${other}`, linkLabel: "Target board" }],
        remove: [],
      },
    });
    expect(saved.ok()).toBeTruthy();
    const refused = await page.request.patch(`${boards.api}/${id}/elements`, {
      data: { upsert: [{ ...rect, id: "b", link: "/admin" }], remove: [] },
    });
    expect(refused.status()).toBe(400);

    await page.goto(`/sketchboards/${other}`);
    await expect(page).toHaveURL(new RegExp(`${boards.route}/${other}$`));
  });

  test("is shown to anyone with its public link", async ({ page, browser, testDatabase }) => {
    const boards = await teamMember(page, testDatabase);
    const id = await createBoard(page, boards.api, "Shown to all");
    await page.request.patch(`${boards.api}/${id}/elements`, {
      data: { upsert: [rect], remove: [] },
    });
    await page.goto(`${boards.route}/${id}`);
    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-versions").click();
    await page.getByTestId("sketchboard-publish").click();
    await expect(page.getByTestId("sketchboard-version")).toHaveCount(1);
    await page.reload();

    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-share").click();
    await page.getByTestId("sketchboard-share-create").click();
    const link = page.locator("#sketchShareUrl");
    await expect(link).toHaveValue(/\/shared\/sketchboards\/[\w-]{43}$/);
    const url = await link.inputValue();

    const context = await browser.newContext();
    const visitor = await context.newPage();
    await visitor.goto(url);
    await expect(visitor.getByRole("heading", { name: "Shown to all" })).toBeVisible();
    await expect(visitor.getByTestId("shared-sketchboard")).toBeVisible();

    await page.getByTestId("sketchboard-share-stop").click();
    await expect(link).toHaveCount(0);
    await visitor.reload();
    await expect(visitor.getByTestId("shared-sketchboard-missing")).toBeVisible();
    await context.close();
  });

  test("is embedded in a wiki page as a published version", async ({ page, testDatabase }) => {
    const boards = await teamMember(page, testDatabase);
    const id = await createBoard(page, boards.api, "Embedded");
    await page.request.patch(`${boards.api}/${id}/elements`, {
      data: { upsert: [rect], remove: [] },
    });
    const board = (await (await page.request.get(`${boards.api}/${id}`)).json()).data;
    const published = await page.request.post(`${boards.api}/${id}/versions`, {
      data: { note: "", revision: board.revision },
    });
    expect(published.ok()).toBeTruthy();

    const wiki = boards.api.replace(/sketchboards$/, "wiki");
    // none are offered, rather than an error, before the owner has a wiki
    const none = await page.request.get(`${wiki}/sketchboards`);
    expect((await none.json()).data).toEqual([]);
    const made = await page.request.post(`${wiki}/pages`, {
      data: { title: "Design", format: "markdown", markdown: `{{sketchboard:${id}:1}}` },
    });
    expect(made.ok()).toBeTruthy();
    const pageId = (await made.json()).data.id;
    const offered = await page.request.get(`${wiki}/sketchboards`);
    expect((await offered.json()).data).toEqual([
      expect.objectContaining({ id, name: "Embedded", version: 1 }),
    ]);

    await page.goto(`${boards.route.replace(/sketchboards$/, "wiki")}/${pageId}`);
    await expect(
      page.getByTestId("wiki-sketchboard-block").getByRole("img", { name: "Embedded" }),
    ).toBeVisible();
  });

  test("is attached to a work item of its project", async ({ page, testDatabase }) => {
    const boards = await teamMember(page, testDatabase);
    const project = await testDatabase.seeder.createProjectWithAssociations(
      "SKB",
      `Sketch project ${boards.run}`,
      { teamId: boards.team.id },
    );
    await testDatabase.seeder.pool.query(
      "INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN') ON CONFLICT DO NOTHING",
      [project.id, boards.user.id],
    );
    await createBoard(page, `/api/projects/${project.id}/sketchboards`, "Checkout sketch");
    const options = await page.request.get(`/api/projects/${project.id}/item-options`);
    const types = (await options.json()).data.types;
    const made = await page.request.post(`/api/projects/${project.id}/items`, {
      data: { title: "Checkout", typeId: types[0].id },
    });
    expect(made.ok()).toBeTruthy();
    const itemId = (await made.json()).data.id;

    await page.goto(`/projects/${project.id}/items/${itemId}`);
    await page.getByTestId("item-add-sketchboard").click();
    await page.getByTestId("item-sketchboard-choose").selectOption({ label: "Checkout sketch" });
    await expect(page.getByTestId("item-sketchboard")).toContainText("Checkout sketch");
    await page.getByRole("button", { name: "Detach Checkout sketch" }).click();
    await expect(page.getByTestId("item-sketchboard")).toHaveCount(0);
  });
});
