import { expect, test } from "@fixtures/user-sessions";
import { CompetenciesPage } from "@fixtures/pages/competencies-page";
import { setupDB } from "@fixtures/db/setup";

test.describe("Competencies", { tag: ["@organization", "@registered"] }, () => {
  test("an admin says what a role expects and a member reads it", async ({
    registeredPage: admin,
    verifiedPage: member,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E COMPETENCY ORG ${Date.now()}`],
    );
    for (const [person, role] of [
      [admin, "ADMIN"],
      [member, "MEMBER"],
    ] as const) {
      await pool.query(
        `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
        [orgId, person.user.id, role],
      );
    }
    const roleId = await insert(
      `INSERT INTO thunderdome.organization_role (organization_id, name) VALUES ($1, 'Engineer') RETURNING id`,
      [orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id) VALUES ($1, $2, $3)`,
      [orgId, member.user.id, roleId],
    );
    await pool.end();

    const library = new CompetenciesPage(admin.page);
    await library.goto(orgId);
    await library.add("Delivery", ["Ships with help", "Ships alone"]);
    await library.chooseRole(roleId);
    await library.expectLevel("Delivery", 2);

    const theirs = new CompetenciesPage(member.page);
    await theirs.goto(orgId);
    await expect(member.page.getByTestId("role-expectation")).toContainText("Ships alone");
    await expect(member.page.getByTestId("competency-add")).toHaveCount(0);
  });
});
