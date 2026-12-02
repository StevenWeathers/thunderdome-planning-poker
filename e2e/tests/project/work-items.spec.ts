import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";
// an 8 by 8 pixel PNG
const redSquare = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAEklEQVR4nGP4z8CAFWEXHbQSACj/P8Fu7N9hAAAAAElFTkSuQmCC",
  "base64",
);

// copies of a test can start in the same millisecond, so the time alone is not unique
const uniqueRun = (prefix: string) =>
  `${prefix}${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;

test.describe("Project work items", { tag: ["@project"] }, () => {
  test("a team adds its own status and tracks work with it", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = uniqueRun("w");
    const admin = await seeder.createUser(`WI ${run}`, `work-items-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const team = await seeder.createUserTeam(`Work Team ${run}`, admin.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WORK', $1, $2) RETURNING id`,
      [`Work ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await page.goto(`/team/${team.id}/settings?settings=work-items`);
    await items.createStatus("Ready to ship");
    await expect(items.settings.getByText("Ready to ship")).toBeVisible();

    await items.goto(projectId);
    await expect(page.getByText("No work items yet.")).toBeVisible();
    await items.create("Accounts", { type: "Epic" });
    await items.create("Sign in page", {
      status: "Ready to ship",
      parent: "WORK-1 Accounts",
      assignee: admin.name,
    });
    await expect(items.rows).toHaveCount(2);
    await expect(items.row("Sign in page")).toContainText("WORK-2");
    await expect(items.row("Sign in page")).toContainText("Ready to ship");

    await page.getByRole("combobox", { name: "All types" }).selectOption({ label: "Epic" });
    await expect(items.rows).toHaveCount(1);
    await page.getByTestId("item-filters-clear").click();
    await expect(items.rows).toHaveCount(2);

    await items.openPage("Accounts");
    await expect(items.itemTitle).toContainText("WORK-1");
    await expect(items.row("Sign in page")).toBeVisible();
    // from an item's page its links lead to pages
    await items.row("Sign in page").getByRole("link", { name: "Sign in page" }).click();
    await expect(items.itemTitle).toContainText("WORK-2");

    await items.delete();
    await expect(page).toHaveURL(`/projects/${projectId}/items`);
    await expect(items.rows).toHaveCount(1);
  });

  test("an image added to a description is shown only to those with access", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = uniqueRun("i");
    const member = await seeder.createUser(`IM ${run}`, `item-images-${run}@thunderdome.dev`);
    const outsider = await seeder.createUser(`IO ${run}`, `item-outsider-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [member.id, outsider.id],
    ]);
    const team = await seeder.createUserTeam(`Image Team ${run}`, member.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('IMG', $1, $2) RETURNING id`,
      [`Images ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.createButton.click();
    await items.dialog.getByLabel("Title").fill("With a screenshot");
    await items.dialog.getByRole("button", { name: "Insert image" }).click();
    await items.dialog.getByLabel("Image description").fill("A red square");
    // larger than the limit on other requests
    await items.dialog.getByLabel("Image file").setInputFiles({
      name: "square.png",
      mimeType: "image/png",
      buffer: Buffer.concat([redSquare, Buffer.alloc(200_000)]),
    });
    await expect(items.dialog.getByRole("img", { name: "A red square" })).toBeVisible();
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });

    await items.openPage("With a screenshot");
    const image = page.getByTestId("item-description").getByRole("img", { name: "A red square" });
    await expect(image).toBeVisible();
    await expect.poll(() => image.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBe(8);
    const address = await image.getAttribute("src");

    const context = await browser.newContext();
    const other = await context.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(outsider.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    expect((await other.request.get(address!)).status()).toBe(403);
    await context.close();
  });

  test("work moves across the board and keeps its place", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = uniqueRun("b");
    const member = await seeder.createUser(`BD ${run}`, `board-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const team = await seeder.createUserTeam(`Board Team ${run}`, member.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BRD', $1, $2) RETURNING id`,
      [`Board ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("First task");
    await items.create("Second task");

    await page
      .getByTestId("project-nav-item")
      .filter({ hasText: /^\s*Board\s*$/ })
      .click();
    await expect(items.cards("todo")).toHaveCount(2);

    await items.dragCard("Second task", items.column("in_progress").getByRole("list"));
    await expect(items.cards("in_progress")).toContainText(["Second task"]);
    await expect(page.getByRole("combobox", { name: "Status of BRD-2" })).toHaveValue(/.+/);

    // above the card already there
    await items.dragCard("First task", items.cards("in_progress").first());
    await expect(items.cards("in_progress")).toContainText(["First task", "Second task"]);
    await page.reload();
    await expect(items.cards("in_progress")).toContainText(["First task", "Second task"]);
    await expect(items.cards("todo")).toHaveCount(0);

    const status = page.getByRole("combobox", { name: "Status of BRD-1" });
    await status.selectOption({ label: "Done" });
    await expect(items.cards("done")).toContainText(["First task"]);
    await page.reload();
    await expect(items.cards("done")).toContainText(["First task"]);
    await expect(items.cards("in_progress")).toHaveCount(1);

    // a column's button starts the new item there
    await page.getByRole("button", { name: "Create work item in In progress" }).click();
    await items.dialog.getByLabel("Title").fill("Third task");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await expect(items.cards("in_progress")).toContainText(["Second task", "Third task"]);
  });
});
