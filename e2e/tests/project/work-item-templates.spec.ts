import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project item templates", { tag: ["@project"] }, () => {
  test("a template starts a new work item, and adds its sub-items", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${uniqueSuffix()}`;
    const user = await seeder.createUser(`IT ${run}`, `itemtemplate-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Template Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TPL', $1, $2) RETURNING id`,
      [`Templates ${run}`, team.id],
    );
    const projectId: string = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/projects/${projectId}/settings?settings=work-items`);
    await page.getByTestId("item-template-add").click();
    await page.getByTestId("template-name").fill("Release checklist");
    await page.getByTestId("template-type").selectOption({ label: "Epic" });
    await page.getByTestId("template-prefix").fill("Release: ");
    await page.getByTestId("template-sub-items").fill("Write notes\nTag the build");
    await page.getByTestId("template-save").click();
    await expect(page.getByTestId("item-template-name")).toHaveText("Release checklist");

    // the template is kept
    await page.reload();
    await expect(page.getByTestId("item-template-name")).toHaveText("Release checklist");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.createButton.click();
    await items.dialog.getByTestId("item-template").selectOption({ label: "Release checklist" });
    await expect(items.dialog.getByTestId("item-template-sub-items")).toContainText("2");
    await expect(items.dialog.getByLabel("Title")).toHaveValue("Release: ");
    await items.dialog.getByLabel("Title").fill("Release: 2.0");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });

    await expect(items.row("Release: 2.0")).toBeVisible();
    await expect(items.row("Write notes")).toBeVisible();
    await expect(items.row("Tag the build")).toBeVisible();
  });
});
