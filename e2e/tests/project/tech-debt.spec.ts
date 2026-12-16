import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project tech debt", { tag: ["@project"] }, () => {
  test("work is flagged and rated, filtered, and counted in the report", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${uniqueSuffix()}`;
    const user = await seeder.createUser(`TD ${run}`, `techdebt-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Debt Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TDB', $1, $2) RETURNING id`,
      [`Debt ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Replace the parser", { type: "Story" });
    await items.create("Plain feature", { type: "Story" });

    // flagged and rated from the item
    await items.openPage("Replace the parser");
    const debt = page.getByTestId("item-tech-debt");
    await expect(page.getByTestId("item-debtImpact")).toHaveCount(0);
    await debt.getByRole("checkbox", { name: "This is tech debt" }).check();
    // saves go one after the other, so the last answer means all of them are kept
    const saved = page.waitForResponse(
      (response) =>
        response.request().method() === "PATCH" &&
        (response.request().postData() ?? "").includes("debtEffort") &&
        response.ok(),
    );
    await page.getByTestId("item-debtImpact").selectOption("high");
    await page.getByTestId("item-debtEffort").selectOption("medium");
    await saved;

    // the flag and ratings outlast the page, and the history says what changed
    await page.reload();
    await expect(debt.getByRole("checkbox", { name: "This is tech debt" })).toBeChecked();
    await expect(page.getByTestId("item-debtImpact")).toHaveValue("high");
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("item-history")).toContainText("Tech debt");

    // the list shows it, and can be narrowed to it
    await items.goto(projectId);
    await expect(items.row("Replace the parser").getByTestId("item-tech-debt-badge")).toBeVisible();
    await expect(items.row("Plain feature").getByTestId("item-tech-debt-badge")).toHaveCount(0);
    await page.goto(`/projects/${projectId}/items?techDebt=true`);
    await expect(items.row("Replace the parser")).toHaveCount(1);
    await expect(items.row("Plain feature")).toHaveCount(0);

    // the report counts the open debt, and how old it is
    await page.goto(`/projects/${projectId}/reports`);
    const report = page.getByTestId("report-tech-debt");
    await expect(report.getByTestId("tech-debt-backlog")).toContainText("50%");
    await expect(report.getByTestId("tech-debt-backlog")).toContainText("1 of 2");
    await expect(report.getByTestId("tech-debt-open")).toContainText("Replace the parser");
    await expect(report.getByTestId("tech-debt-open")).toContainText("High");
  });

  test("items are flagged together", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `b${uniqueSuffix()}`;
    const user = await seeder.createUser(`TB ${run}`, `techdebt-bulk-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Bulk Debt Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TDK', $1, $2) RETURNING id`,
      [`Bulk Debt ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("First cleanup", { type: "Story" });
    await items.create("Second cleanup", { type: "Story" });

    await page.getByRole("checkbox", { name: /^Select TDK-1$/ }).check();
    await page.getByRole("checkbox", { name: /^Select TDK-2$/ }).check();
    await page.getByTestId("bulk-edit").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Tech debt", { exact: true }).selectOption("yes");
    await page.getByTestId("bulk-apply").click();

    await expect(items.row("First cleanup").getByTestId("item-tech-debt-badge")).toBeVisible();
    await expect(items.row("Second cleanup").getByTestId("item-tech-debt-badge")).toBeVisible();
  });
});
