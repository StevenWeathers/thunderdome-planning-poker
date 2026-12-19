import { expect, test } from "@fixtures/test-setup";

test.describe("Disabled members", { tag: ["@api", "@team", "@organization", "@project"] }, () => {
  test("lose what is below the level they are disabled at until enabled again", async ({
    registeredApiUser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const userId = registeredApiUser.user.id;
    // an owner of its own, as tests count what the shared users belong to
    const owner = await seeder.createUser(
      "Disable Owner",
      `disable-owner-${Date.now()}@example.com`,
    );

    const org = await seeder.createOrganization(`Disable Org ${Date.now()}`, owner.id);
    const dept = await seeder.createDepartment(`Disable Dept ${Date.now()}`, org.id);
    const team = await seeder.createOrgTeam("Disable Team", null, dept.id);
    await seeder.addUserToOrg(userId, org.id);
    await seeder.addUserToDept(userId, dept.id);
    await seeder.addUserToTeam(userId, team.id);

    const project = await seeder.createDepartmentProject("DIS", "Disable Project", dept.id);
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [project.id, userId],
    );

    const paths = {
      organization: `organizations/${org.id}`,
      department: `organizations/${org.id}/departments/${dept.id}`,
      team: `organizations/${org.id}/departments/${dept.id}/teams/${team.id}`,
      project: `projects/${project.id}`,
    };
    const open = async () => {
      const result: Record<string, boolean> = {};
      for (const [name, path] of Object.entries(paths)) {
        const response = await registeredApiUser.context.get(path);
        expect([200, 403], `${name} ${response.status()}`).toContain(response.status());
        result[name] = response.ok();
      }
      return result;
    };
    const setDisabled = (table: string, column: string, id: string, disabled: boolean) =>
      pool.query(
        `UPDATE thunderdome.${table} SET disabled_date = CASE WHEN $3 THEN NOW() END
          WHERE ${column} = $1 AND user_id = $2`,
        [id, userId, disabled],
      );
    const all = { organization: true, department: true, team: true, project: true };

    expect(await open()).toEqual(all);

    await setDisabled("team_user", "team_id", team.id, true);
    expect(await open()).toEqual({ ...all, team: false });

    await setDisabled("department_user", "department_id", dept.id, true);
    expect(await open()).toEqual({ ...all, department: false, team: false, project: false });

    await setDisabled("organization_user", "organization_id", org.id, true);
    expect(await open()).toEqual({
      organization: false,
      department: false,
      team: false,
      project: false,
    });

    // enabling the organization leaves the disables set lower down
    await setDisabled("organization_user", "organization_id", org.id, false);
    expect(await open()).toEqual({ ...all, department: false, team: false, project: false });

    await setDisabled("department_user", "department_id", dept.id, false);
    await setDisabled("team_user", "team_id", team.id, false);
    expect(await open()).toEqual(all);
  });
});
