import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

// copies of a test can start in the same millisecond, so the time alone is not unique
const uniqueRun = (prefix: string) =>
  `${prefix}${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;

test.describe("Work item workflow rules", { tag: ["@project", "@workflow"] }, () => {
  test("a team sets which status can follow which, and what a status needs", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = uniqueRun("f");
    const admin = await seeder.createUser(`WF ${run}`, `workflow-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const team = await seeder.createUserTeam(`Flow Team ${run}`, admin.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FLOW', $1, $2) RETURNING id`,
      [`Flow ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Follow the rules", { type: "Story", status: "To do" });

    // without rules the item can go anywhere
    await items.gotoBoard(projectId);
    const status = page.getByRole("combobox", { name: "Status of FLOW-1" });
    await expect(status.getByRole("option", { name: "Done", exact: true })).toHaveCount(1);

    await page.goto(`/team/${team.id}/settings?settings=work-items`);
    const workflow = page.getByTestId("item-workflow");
    await expect(workflow).toContainText("No rules for this type");
    await workflow.getByTestId("workflow-edit").click();
    await workflow
      .getByRole("group", { name: "To do: Can move to" })
      .getByRole("checkbox", { name: "In progress", exact: true })
      .check();
    await workflow
      .getByRole("group", { name: "In progress: Needs before entering" })
      .getByRole("checkbox", { name: "Assignees" })
      .check();
    await workflow.getByTestId("workflow-save").click();

    // the rules are shown as a summary again once saved
    await expect(workflow.getByTestId("workflow-summary")).toContainText("In progress");
    await expect(workflow.getByTestId("workflow-summary")).toContainText("Needs Assignees");
    await expect(workflow.getByTestId("workflow-save")).toHaveCount(0);

    // the board only offers where the item can go
    await items.gotoBoard(projectId);
    await expect(status.getByRole("option", { name: "In progress", exact: true })).toHaveCount(1);
    await expect(status.getByRole("option", { name: "Done", exact: true })).toHaveCount(0);

    // and says what the move needs
    await status.selectOption({ label: "In progress" });
    await expect(page.getByText("Fill in Assignees before moving to this status.")).toBeVisible();
    await expect(items.cards("todo")).toHaveCount(1);
  });
});
