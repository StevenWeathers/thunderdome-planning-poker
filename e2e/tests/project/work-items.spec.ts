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

test.describe("Project work items", { tag: ["@project"] }, () => {
  test("a team adds its own status and tracks work with it", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `w${Date.now().toString().slice(-6)}`;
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
    await page.goto(`/team/${team.id}`);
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

    await items.open("Accounts");
    await expect(items.itemTitle).toContainText("WORK-1");
    await expect(items.row("Sign in page")).toBeVisible();
    await items.open("Sign in page");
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
    const run = `i${Date.now().toString().slice(-6)}`;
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

    await items.open("With a screenshot");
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
});
