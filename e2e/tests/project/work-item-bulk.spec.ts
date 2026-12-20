import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

// copies of a test can start in the same millisecond, so the time alone is not unique
const uniqueRun = (prefix: string) => `${prefix}${uniqueSuffix()}`;

test.describe("Project work item bulk changes", { tag: ["@project"] }, () => {
  test("a team changes and archives several items, and sees them on the overview", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = uniqueRun("b");
    const admin = await seeder.createUser(`BU ${run}`, `work-bulk-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const team = await seeder.createUserTeam(`Bulk Team ${run}`, admin.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BULK', $1, $2) RETURNING id`,
      [`Bulk ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Search");
    await items.create("Filters");

    await page.getByRole("checkbox", { name: "Select all on this page" }).check();
    await page.getByTestId("bulk-edit").click();
    await items.dialog.getByLabel("Status", { exact: true }).selectOption({ label: "Done" });
    await items.dialog.getByLabel("Assignees").selectOption({ label: admin.name });
    await items.dialog.getByLabel("Add labels").fill("shipped");
    await items.dialog.getByLabel("Add labels").press("Enter");
    await items.dialog.getByTestId("bulk-apply").click();
    await items.dialog.waitFor({ state: "detached" });
    await expect(items.row("Search")).toContainText("Done");
    await expect(items.row("Filters").getByTestId("item-label")).toHaveText("shipped");

    await page.goto(`/projects/${projectId}`);
    await expect(page.getByTestId("overview-work")).toContainText("2 of 2 done");
    await expect(page.getByTestId("overview-recent").getByTestId("item-row")).toHaveCount(2);
    // finished work is no longer open
    await expect(page.getByTestId("overview-mine")).toContainText(
      "Nothing open is assigned to you.",
    );
    await page.getByTestId("project-retros-all").click();
    await expect(page).toHaveURL(`/projects/${projectId}/retros`);
    await expect(page.getByRole("heading", { level: 1, name: "Retrospectives" })).toBeVisible();

    await items.goto(projectId);
    await page.getByRole("checkbox", { name: "Select BULK-1" }).check();
    await page.getByTestId("bulk-archive").click();
    await page.getByTestId("confirm-confirm").click();
    await expect(items.rows).toHaveCount(1);
  });
});
