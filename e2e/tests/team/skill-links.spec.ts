import { expect, test } from "@fixtures/user-sessions";
import { CompetenciesPage } from "@fixtures/pages/competencies-page";
import { GrowthPage } from "@fixtures/pages/growth-page";
import { setupDB } from "@fixtures/db/setup";

test.describe("Skill links", { tag: ["@organization", "@registered"] }, () => {
  test("a competency lists a skill and a growth plan shows who mentors it", async ({
    registeredPage: admin,
    verifiedPage: mentor,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E SKILL LINK ORG ${Date.now()}`],
    );
    for (const [person, role] of [
      [admin, "ADMIN"],
      [mentor, "MEMBER"],
    ] as const) {
      await pool.query(
        `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
        [orgId, person.user.id, role],
      );
    }
    const skillId = await insert(
      `INSERT INTO thunderdome.organization_skill (organization_id, name) VALUES ($1, 'Glassblowing') RETURNING id`,
      [orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id, level, mentor)
      VALUES ($1, $2, $3, 4, TRUE)`,
      [orgId, mentor.user.id, skillId],
    );
    await pool.end();

    const library = new CompetenciesPage(admin.page);
    await library.goto(orgId);
    await admin.page.getByTestId("competency-add").click();
    await admin.page.getByLabel("Name", { exact: true }).fill("Craft");
    await admin.page.getByLabel("Level 1", { exact: true }).fill("With help");
    await admin.page.getByLabel("Level 2", { exact: true }).fill("Alone");
    await admin.page.getByRole("combobox", { name: "Add a skill" }).selectOption(skillId);
    await admin.page.getByLabel("Expected level of Glassblowing").selectOption("advanced");
    await admin.page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(admin.page.getByTestId("competency-skills")).toContainText(
      "Glassblowing · Advanced",
    );

    const plan = new GrowthPage(admin.page);
    await plan.goto(orgId);
    await admin.page.getByLabel("Skill", { exact: true }).selectOption(skillId);
    await plan.addAction("Learn to blow glass");
    const pointing = admin.page.getByTestId("growth-action-skill");
    await expect(pointing).toContainText("Offering to mentor:");
    await expect(pointing.getByRole("link", { name: mentor.user.name })).toBeVisible();
  });
});
