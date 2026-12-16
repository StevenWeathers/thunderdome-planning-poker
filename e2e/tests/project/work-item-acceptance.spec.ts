import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item acceptance criteria", { tag: ["@project"] }, () => {
  test("criteria are added, met, listed and filtered", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `a${uniqueSuffix()}`;
    const user = await seeder.createUser(`AC ${run}`, `acceptance-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Acceptance Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('ACC', $1, $2) RETURNING id`,
      [`Acceptance ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Needs tests", { type: "Story" });
    await items.create("No criteria", { type: "Story" });
    await items.openPage("Needs tests");

    const section = page.getByTestId("item-acceptance");
    const criteria = section.getByTestId("acceptance-criterion");
    const add = page.getByPlaceholder("Add an acceptance criterion");

    await add.fill("Sign in");
    await section.getByTestId("acceptance-steps-toggle").check();
    await section.getByTestId("acceptance-new-given").fill("a registered user");
    await section.getByTestId("acceptance-new-when").fill("they send the form");
    await section.getByTestId("acceptance-new-then").fill("they see their dashboard");
    await section.getByTestId("acceptance-add").click();
    await expect(criteria).toHaveCount(1);
    await expect(section.getByTestId("acceptance-steps")).toContainText("they see their dashboard");

    await add.fill("Sign out");
    await add.press("Enter");
    await expect(criteria).toHaveCount(2);
    await expect(section.getByTestId("acceptance-count")).toHaveText("0/2");

    await page.getByRole("checkbox", { name: "Mark Sign in as met" }).check();
    await expect(section.getByTestId("acceptance-count")).toHaveText("1/2");
    await expect(section.getByTestId("acceptance-met-by")).toContainText("Met by AC");

    // the state outlasts the page
    await page.reload();
    await expect(section.getByTestId("acceptance-count")).toHaveText("1/2");
    await expect(page.getByRole("checkbox", { name: "Mark Sign in as met" })).toBeChecked();

    // the list shows the progress, and can be narrowed to what isn't met
    await items.goto(rows[0].id);
    await expect(items.row("Needs tests").getByTestId("item-acceptance-progress")).toContainText(
      "1/2",
    );
    await page.goto(`/projects/${rows[0].id}/items?unmetAcceptance=true`);
    await expect(items.row("Needs tests")).toHaveCount(1);
    await expect(items.row("No criteria")).toHaveCount(0);

    // meeting the rest leaves nothing unmet
    await items.goto(rows[0].id);
    await items.openPage("Needs tests");
    await page.getByRole("checkbox", { name: "Mark Sign out as met" }).check();
    await expect(section.getByTestId("acceptance-count")).toHaveText("2/2");
    await page.goto(`/projects/${rows[0].id}/items?unmetAcceptance=true`);
    await expect(items.row("Needs tests")).toHaveCount(0);
  });

  test("a workflow holds an item back until every criterion is met", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `w${uniqueSuffix()}`;
    const user = await seeder.createUser(`WF ${run}`, `acceptance-wf-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Workflow Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WFA', $1, $2) RETURNING id`,
      [`Workflow ${run}`, team.id],
    );
    // every project of the team needs its stories' criteria met to be done
    await pool.query(
      `INSERT INTO thunderdome.item_workflow_requirement (team_id, type_id, status_id, field)
      SELECT $1, t.id, s.id, 'acceptanceCriteria'
      FROM thunderdome.item_type t, thunderdome.item_status s
      WHERE t.type_key = 'story' AND t.organization_id IS NULL AND t.team_id IS NULL AND t.project_id IS NULL
        AND s.status_key = 'done' AND s.organization_id IS NULL AND s.team_id IS NULL AND s.project_id IS NULL`,
      [team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Held back", { type: "Story", status: "In progress" });
    await items.openPage("Held back");

    await page.getByPlaceholder("Add an acceptance criterion").fill("Works");
    await page.getByPlaceholder("Add an acceptance criterion").press("Enter");
    await expect(page.getByTestId("acceptance-criterion")).toHaveCount(1);

    const status = page.getByTestId("item-status");
    await status.selectOption({ label: "Done" });
    await expect(page.getByText(/Meet all acceptance criteria/).first()).toBeVisible();
    await expect(status.locator("option:checked")).toHaveText("In progress");

    await page.getByRole("checkbox", { name: "Mark Works as met" }).check();
    await expect(page.getByTestId("acceptance-count")).toHaveText("1/1");
    await status.selectOption({ label: "Done" });
    await expect(status.locator("option:checked")).toHaveText("Done");
  });
});
