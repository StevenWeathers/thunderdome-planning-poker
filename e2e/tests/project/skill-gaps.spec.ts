import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project skill gaps", { tag: ["@project"] }, () => {
  test("a release and a sprint say what their unfinished work lacks", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `g${uniqueSuffix()}`;
    const member = await seeder.createUser(`GM ${run}`, `gaps-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Gaps Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Gaps Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const id = async (sql: string, values: unknown[]) =>
      (await pool.query(sql, values)).rows[0].id as string;
    const skill = await id(
      `INSERT INTO thunderdome.organization_skill (organization_id, name) VALUES ($1, 'Glassblowing') RETURNING id`,
      [org.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id, level)
      VALUES ($1, $2, $3, 3)`,
      [org.id, member.id, skill],
    );
    const project = await id(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('GAP', $1, $2) RETURNING id`,
      [`Gaps ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    // the API gives the project its work item types and numbers what it makes
    const api = async (path: string, data: object) => {
      const response = await page.request.post(`/api/projects/${project}${path}`, { data });
      expect(response.ok()).toBeTruthy();
      return (await response.json()).data;
    };
    const lookups = await (await page.request.get(`/api/projects/${project}/item-options`)).json();
    const release = await api("/releases", { name: "1.0" });
    const sprint = await api("/sprints", { name: "Sprint 1", teamId: team.id });
    await api("/items", {
      title: "Vase",
      typeId: lookups.data.types.find((t: { key: string }) => t.key === "task").id,
      skillIds: [skill],
      releaseId: release.id,
      sprintId: sprint.id,
    });

    for (const path of [`releases/${release.id}`, `sprints/${sprint.id}`]) {
      await page.goto(`/projects/${project}/${path}`);
      const gap = page.getByTestId("skill-gap");
      await expect(gap).toContainText("Glassblowing");
      await expect(gap).toContainText("One person has it");
      await expect(gap.getByRole("link", { name: /Vase/ })).toBeVisible();
    }
  });
});
