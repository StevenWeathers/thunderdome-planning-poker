import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectPage } from "@fixtures/pages/project-page";
import { uniqueSuffix } from "@fixtures/random";

const password = "kentRules!";

test.describe("Shape Up projects", { tag: ["@project"] }, () => {
  test("a new project can start as Shape Up", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `s${uniqueSuffix()}`;
    const member = await seeder.createUser(`SU ${run}`, `shape-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const team = await seeder.createUserTeam(`Shape Team ${run}`, member.id);

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/team/${team.id}/projects`);
    const projects = new ProjectPage(page);
    await projects.createButton.click();
    await projects.keyField.fill("SU");
    await projects.nameField.fill(`Shaped ${run}`);
    await page.getByRole("radio", { name: "Shape Up" }).check();
    for (const feature of [
      "Run sprints as cycles",
      "Pitches and betting",
      "Hill charts",
      "Cooldown",
    ]) {
      await expect(page.getByRole("checkbox", { name: feature })).toBeChecked();
    }
    await expect(page.getByRole("checkbox", { name: "Roadmaps" })).not.toBeChecked();
    const created = page.waitForResponse(
      (response) => response.request().method() === "POST" && response.url().endsWith("/projects"),
    );
    await projects.submitProjectButton.click();
    const projectId = (await (await created).json()).data.id;

    await page.goto(`/projects/${projectId}/pitches`);
    await expect(page.getByRole("link", { name: "Pitches", exact: true })).toBeVisible();
    const { rows } = await pool.query(
      "SELECT feature FROM thunderdome.project_disabled_feature WHERE project_id = $1",
      [projectId],
    );
    expect(rows).toEqual([{ feature: "roadmaps" }]);
  });
});
