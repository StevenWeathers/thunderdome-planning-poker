import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project cycles", { tag: ["@project"] }, () => {
  test("runs sprints as cycles once turned on", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const member = await seeder.createUser(`CY ${run}`, `cycle-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Cycle Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Cycle Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CYC', $1, $2) RETURNING id`,
      [`Cycle ${run}`, team.id],
    );
    const projectId = rows[0].id;
    // a project made in the app has cycles turned off until an admin turns them on
    await seeder.turnOffOptInFeatures(projectId);

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/projects/${projectId}/backlog`);
    await expect(page.getByTestId("sprint-create")).toContainText("Create sprint");

    await page.goto(`/projects/${projectId}/settings`);
    await page.locator("#settings-feature-cycles").check();
    await page.getByTestId("project-features-save").click();
    await expect(page.getByTestId("cycle-settings")).toBeVisible();
    await page.getByTestId("cycle-settings").getByLabel("Cycle length in weeks").fill("4");
    await page.getByTestId("cycle-settings-save").click();
    await expect(page.getByText("Cycle length saved.")).toBeVisible();

    await page.goto(`/projects/${projectId}/backlog`);
    await expect(page.getByTestId("sprint-create")).toContainText("Create cycle");
    await page.getByTestId("sprint-create").click();
    await expect(page.getByRole("dialog").getByLabel("Name")).toHaveValue("Cycle 1");
    await page.getByTestId("sprint-save").click();
    await page.getByTestId("sprint-start").click();
    const dialog = page.getByRole("dialog");
    const start = await dialog.getByLabel("Start date").inputValue();
    const end = await dialog.getByLabel("End date").inputValue();
    expect((Date.parse(end) - Date.parse(start)) / 86400000).toBe(28);
  });
});
