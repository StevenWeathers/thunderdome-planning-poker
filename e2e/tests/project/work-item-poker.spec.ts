import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import type { Page } from "@playwright/test";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work items in Poker Planning", { tag: ["@project", "@poker"] }, () => {
  test("estimates chosen work items and imports more into the game", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `p${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const member = await seeder.createUser(`PM ${run}`, `poker-items-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Poker Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Poker Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('PKR', $1, $2) RETURNING id`,
      [`Poker ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    for (const title of ["Checkout", "Search", "Profile"]) {
      await items.create(title);
    }

    // a picture in the first item's description
    const image = await pool.query(
      `INSERT INTO thunderdome.project_image (project_id, content_type, size, data)
      VALUES ($1, 'image/png', 70, decode($2, 'base64')) RETURNING id`,
      [
        projectId,
        "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
      ],
    );
    const src = `/api/projects/${projectId}/images/${image.rows[0].id}`;
    await pool.query(
      "UPDATE thunderdome.project_item SET description = $2 WHERE project_id = $1 AND item_key = 'PKR-1'",
      [projectId, `<p>As drawn</p><img src="${src}" alt="Drawing">`],
    );
    await items.goto(projectId);

    await page.getByRole("checkbox", { name: "Select PKR-1" }).check();
    await page.getByRole("checkbox", { name: "Select PKR-2" }).check();
    await page.getByTestId("game-from-items").click();
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByLabel("Game Name")).toHaveValue(`Poker ${run}`);
    await dialog.getByRole("button", { name: "Create Game" }).click();

    await expect(page).toHaveURL(/\/game\//);
    const names = page.getByTestId("plan-name");
    await expect(names).toHaveText([/Checkout/, /Search/]);

    // each story links back to its work item
    const link = await page.locator("a[href*='/items/']").first().getAttribute("href");
    const itemPath = new RegExp(`/projects/${projectId}/items/[0-9a-f-]{36}$`).exec(
      link ?? "",
    )?.[0];
    expect(itemPath, `story link ${link}`).toBeTruthy();
    const gamePage = page.url();
    // the host in front is the server's configured domain, which needn't be where the tests reach it
    await page.goto(itemPath!);
    await expect(page.getByTestId("item-title")).toContainText("Checkout");
    await page.goto(gamePage);

    // those who can open the project see the picture, others in the game are told why they can't
    const drawing = (viewer: Page) =>
      viewer.getByRole("dialog").getByRole("img", { name: "Drawing" });
    const width = (viewer: Page) =>
      drawing(viewer).evaluate((img: HTMLImageElement) => (img.complete ? img.naturalWidth : 0));
    await page.getByTestId("plan-view").first().click();
    await expect.poll(() => width(page)).toBe(1);
    await page.keyboard.press("Escape");

    const outsider = await seeder.createUser(`PO ${run}`, `poker-out-${run}@thunderdome.dev`);
    const other = await browser.newContext({ locale: "en-US" });
    const otherPage = await other.newPage();
    const otherLogin = new LoginPage(otherPage);
    await otherLogin.goto();
    await otherLogin.login(outsider.email, password);
    await expect(otherPage.locator("h1")).toContainText("Welcome back");
    await otherPage.goto(gamePage);
    await otherPage.getByTestId("plan-view").first().click();
    await expect.poll(() => width(otherPage)).toBe(440);
    await other.close();

    // editing the story keeps the picture
    await page.getByTestId("plan-edit").first().click();
    const editor = page.getByRole("dialog");
    await editor.getByRole("button", { name: "+" }).first().click();
    await editor.locator("#storyDescription .ql-editor p").first().click();
    await page.keyboard.press("End");
    await page.keyboard.type(" by hand");
    await editor.getByTestId("plan-save").click();
    await expect
      .poll(async () => {
        const stories = await pool.query(
          `SELECT s.description FROM thunderdome.poker_story s
          JOIN thunderdome.poker_story_image i ON i.story_id = s.id WHERE i.image_id = $1`,
          [image.rows[0].id],
        );
        return stories.rows[0]?.description ?? "";
      })
      .toMatch(new RegExp(`by hand[\\s\\S]*src="${src}"`));

    // one more from within the game
    await page.getByRole("button", { name: "Import Stories" }).click();
    await page.getByTestId("import-from-work-items").click();
    const importer = page.getByRole("dialog");
    await importer.getByLabel("Project", { exact: true }).selectOption({ label: `Poker ${run}` });
    await importer.getByRole("checkbox", { name: /Profile/ }).check();
    await importer.getByTestId("import-work-items").click();
    await expect(names).toHaveText([/Checkout/, /Search/, /Profile/]);

    // the final points reach the work item
    await page.getByTestId("plan-activate").first().click();
    await page.locator('[data-testid="pointCard"][data-point="5"][data-locked="false"]').click();
    await page.locator('select[name="planPoints"]').selectOption("5");
    await page.getByTestId("voting-save").click();
    await expect(page.getByTestId("plans-pointed")).toContainText("(1)");

    await items.goto(projectId);
    await expect(items.row("Checkout")).toContainText("Story points: 5");
    await expect(items.row("Search")).not.toContainText("Story points");
    await items.open("Checkout");
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("history-change").first()).toContainText("Story points");

    // the backlog offers its items too, those without points chosen
    await page.goto(`/projects/${projectId}/backlog`);
    await page.getByTestId("backlog-game").click();
    await expect(dialog.getByTestId("item-picker").getByRole("checkbox")).toHaveCount(3);
    await expect(dialog.getByRole("checkbox", { name: /Checkout/ })).not.toBeChecked();
    await expect(dialog.getByRole("checkbox", { name: /Search/ })).toBeChecked();
  });
});
