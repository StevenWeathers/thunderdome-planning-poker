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

  test("only read boards of their team that have no join code", async ({
    registeredApiUser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const userId = registeredApiUser.user.id;
    const owner = await seeder.createUser("Board Owner", `board-owner-${Date.now()}@example.com`);
    const team = await seeder.createOrgTeam(`Board Team ${Date.now()}`);
    await seeder.addUserToTeam(userId, team.id);
    await seeder.addUserToTeam(owner.id, team.id);

    const createRetro = async (joinCode: string) => {
      const response = await registeredApiUser.context.post(
        `teams/${team.id}/users/${userId}/retros`,
        {
          data: { retroName: "board", joinCode, brainstormVisibility: "visible", maxVotes: 3 },
        },
      );
      expect(response.ok()).toBeTruthy();
      return (await response.json()).data.id as string;
    };
    const open = await createRetro("");
    const coded = await createRetro("secret");
    const status = async () => ({
      open: (await registeredApiUser.context.get(`retros/${open}`)).status(),
      coded: (await registeredApiUser.context.get(`retros/${coded}`)).status(),
    });
    const listed = async () => {
      const response = await registeredApiUser.context.get(`users/${userId}/retros`);
      return (await response.json()).data.map((retro: { id: string }) => retro.id);
    };

    expect(await status()).toEqual({ open: 200, coded: 200 });
    expect(await listed()).toEqual(expect.arrayContaining([open, coded]));

    await pool.query(
      "UPDATE thunderdome.team_user SET disabled_date = NOW() WHERE team_id = $1 AND user_id = $2",
      [team.id, userId],
    );
    expect(await status()).toEqual({ open: 200, coded: 403 });
    expect(await listed()).not.toContain(open);
    expect(await listed()).not.toContain(coded);

    // nor can they change the one they can read
    const response = await registeredApiUser.context.delete(`retros/${open}`);
    expect(response.ok()).toBeFalsy();
  });

  test("are disabled and enabled by an admin, and not invited meanwhile", async ({
    registeredApiUser,
    testDatabase,
  }) => {
    const { seeder } = testDatabase;
    const adminId = registeredApiUser.user.id;
    const email = `disable-target-${Date.now()}@example.com`;
    const member = await seeder.createUser("Disable Target", email);
    const team = await seeder.createOrgTeam(`Disable Api Team ${Date.now()}`);
    await seeder.addUserToTeam(adminId, team.id, "ADMIN");
    await seeder.addUserToTeam(member.id, team.id);
    const path = `teams/${team.id}/users`;
    const context = registeredApiUser.context;

    const self = await context.put(`${path}/${adminId}/disabled`);
    expect((await self.json()).error).toBe("MEMBER_DISABLE_SELF");

    expect((await context.put(`${path}/${member.id}/disabled`)).status()).toBe(200);
    const invite = await context.post(`teams/${team.id}/invites`, {
      data: { email, role: "MEMBER" },
    });
    expect(invite.status()).toBe(409);
    expect((await invite.json()).error).toBe("MEMBER_DISABLED");

    expect((await context.delete(`${path}/${member.id}/disabled`)).status()).toBe(200);
  });
});
