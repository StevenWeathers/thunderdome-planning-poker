import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project roadmaps", { tag: ["@project"] }, () => {
  test("an organization plans a roadmap of its projects' releases", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RMA ${run}`, `roadmap-a-${run}@thunderdome.dev`);
    const member = await seeder.createUser(`RMM ${run}`, `roadmap-m-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await seeder.addUserToTeam(member.id, team.id);
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')
        ON CONFLICT DO NOTHING`,
      [org.id, member.id],
    );
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMP', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
        VALUES ($1, 'Launch', '2030-01-01', '2030-03-31')`,
      [projectId],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const roadmaps = `/organization/${org.id}/roadmaps`;
    await page.goto(roadmaps);
    await expect(page.getByTestId("roadmaps-none")).toBeVisible();
    await page.getByTestId("roadmap-create").click();
    await page.getByRole("dialog").getByLabel("Roadmap name").fill("2030 plan");
    await page.getByTestId("roadmap-save").click();
    await page.getByRole("link", { name: "2030 plan" }).click();
    await expect(page.getByTestId("roadmap-items-none")).toBeVisible();

    await page.getByTestId("roadmap-add-items").click();
    await page.getByRole("checkbox", { name: /Launch/ }).check();
    await page.getByTestId("roadmap-add-selected").click();
    await expect(page.getByTestId("roadmap-item")).toContainText("Launch");
    await expect(page.getByTestId("roadmap-timeline")).toBeVisible();

    // a member reads the roadmap but doesn't change it
    const otherContext = await browser.newContext();
    const other = await otherContext.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(member.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.goto(roadmaps);
    await expect(other.getByTestId("roadmap-create")).toHaveCount(0);
    await other.getByRole("link", { name: "2030 plan" }).click();
    await expect(other.getByTestId("roadmap-item")).toContainText("Launch");
    await expect(other.getByTestId("roadmap-add-items")).toHaveCount(0);
    await expect(other.getByTestId("roadmap-item-remove")).toHaveCount(0);
    await otherContext.close();

    // the admin takes it off again
    await page.getByRole("button", { name: "Remove Launch from the roadmap" }).click();
    await expect(page.getByTestId("roadmap-items-none")).toBeVisible();
  });

  test("a project and a team each have their own roadmaps", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RPA ${run}`, `roadmap-p-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMQ', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [projectId, admin.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, target_date) VALUES ($1, 'Beta', '2030-05-01')`,
      [projectId],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    // the project's roadmap holds its releases, and is in its navigation
    await page.goto(`/projects/${projectId}/roadmaps`);
    await page.getByTestId("roadmap-create").click();
    await page.getByRole("dialog").getByLabel("Roadmap name").fill("Project plan");
    await page.getByTestId("roadmap-save").click();
    await page.getByRole("link", { name: "Project plan" }).click();
    await page.getByTestId("roadmap-add-items").click();
    await page.getByRole("checkbox", { name: /Beta/ }).check();
    await page.getByTestId("roadmap-add-selected").click();
    await expect(page.getByTestId("roadmap-item")).toContainText("Beta");

    // the team's roadmap is separate, and can take the project's release as well
    await page.goto(`/organization/${org.id}/team/${team.id}/roadmaps`);
    await expect(page.getByRole("link", { name: "Project plan" })).toHaveCount(0);
    await page.getByTestId("roadmap-create").click();
    await page.getByRole("dialog").getByLabel("Roadmap name").fill("Team plan");
    await page.getByTestId("roadmap-save").click();
    await page.getByRole("link", { name: "Team plan" }).click();
    await page.getByTestId("roadmap-add-items").click();
    await expect(page.getByRole("checkbox", { name: /Beta/ })).toBeVisible();
  });
});
