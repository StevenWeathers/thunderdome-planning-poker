import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project cooldown", { tag: ["@project"] }, () => {
  test("leaves a gap after a sprint and suggests the next start after it", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${uniqueSuffix()}`;
    const member = await seeder.createUser(`CD ${run}`, `cooldown-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const team = await seeder.createUserTeam(`Cooldown Team ${run}`, member.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CDN', $1, $2) RETURNING id`,
      [`Cooldown ${run}`, team.id],
    );
    const projectId = rows[0].id;
    // a project made in the app has cooldown turned off until an admin turns it on
    await seeder.turnOffOptInFeatures(projectId);
    // one sprint that has run, ending far enough ahead for its cooldown to be in the future. It ran when it was
    // planned to, as a burndown from today to then has so many days that drawing it stalls the page
    const sprint = await pool.query(
      `INSERT INTO thunderdome.project_sprint (project_id, name, start_date, end_date, started_at, completed_at)
       VALUES ($1, 'First', '2099-03-02', '2099-03-13', '2099-03-02', '2099-03-13') RETURNING id`,
      [projectId],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'Second')`,
      [projectId],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/projects/${projectId}/settings`);
    await page.locator("#settings-feature-cooldown").check();
    await page.getByTestId("project-features-save").click();
    await page.getByTestId("cooldown-settings").getByLabel("Cooldown length in weeks").fill("1");
    await page.getByTestId("cooldown-settings-save").click();
    await expect(page.getByText("Cooldown length saved.")).toBeVisible();

    await page.goto(`/projects/${projectId}/sprints/${sprint.rows[0].id}`);
    await expect(page.getByTestId("sprint-cooldown")).toContainText("Cooldown:");

    await page.goto(`/projects/${projectId}/timeline`);
    await expect(page.getByTestId("timeline-sprints-chart")).toContainText("Cooldown after First");

    await page.goto(`/projects/${projectId}/backlog`);
    // planning a sprint suggests it too
    await page.getByTestId("sprint-create").click();
    await expect(page.getByRole("dialog").getByLabel("Start date")).toHaveValue("2099-03-21");
    await page.keyboard.press("Escape");

    await page.getByTestId("sprint-start").click();
    await expect(page.getByRole("dialog").getByLabel("Start date")).toHaveValue("2099-03-21");
  });
});
