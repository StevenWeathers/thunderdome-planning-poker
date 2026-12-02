import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item clone", { tag: ["@project"] }, () => {
  test("an item is cloned and the clone opens", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const user = await seeder.createUser(`CL ${run}`, `clone-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Clone Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CLN', $1, $2) RETURNING id`,
      [`Clone ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Original item");
    await items.openPage("Original item");
    await expect(page.getByText("CLN-1").first()).toBeVisible();

    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-clone").click();

    // the clone is the item shown, with its own key and a title that says what it is
    await expect(page.getByText("Clone of Original item").first()).toBeVisible();
    await expect(page.getByText("CLN-2").first()).toBeVisible();

    await items.goto(rows[0].id);
    await expect(page.getByRole("link", { name: /^CLN-1\s+Original item$/ })).toBeVisible();
    await expect(page.getByText("Clone of Original item")).toBeVisible();
  });
});
