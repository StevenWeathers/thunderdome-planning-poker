import { expect, test } from "@fixtures/user-sessions";
import { GrowthPage } from "@fixtures/pages/growth-page";
import { setupDB } from "@fixtures/db/setup";

test.describe("Growth", { tag: ["@organization", "@registered"] }, () => {
  test("a lead rates a report and adds to their plan", async ({
    registeredPage: lead,
    verifiedPage: report,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E GROWTH ORG ${Date.now()}`],
    );
    for (const person of [lead, report]) {
      await pool.query(
        `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
        [orgId, person.user.id],
      );
    }
    const roleId = await insert(
      `INSERT INTO thunderdome.organization_role (organization_id, name, can_write_reviews) VALUES ($1, 'Lead', TRUE) RETURNING id`,
      [orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_reporting_link
        (organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
        VALUES ($1, $2, $3, $4, 'Lead', 'reporting', TRUE)`,
      [orgId, report.user.id, lead.user.id, roleId],
    );
    await pool.query(
      `INSERT INTO thunderdome.competency (organization_id, name, levels) VALUES ($1, 'Delivery', '["With help","Alone"]')`,
      [orgId],
    );
    await pool.end();

    const theirs = new GrowthPage(report.page);
    await theirs.goto(orgId);
    await theirs.rate("My rating: Delivery", 2);

    const mine = new GrowthPage(lead.page);
    await mine.goto(orgId);
    await mine.choosePerson(report.user.id);
    await mine.rate("Lead's rating: Delivery", 1);
    await mine.addAction("Lead a release");
    await expect(lead.page.getByTestId("growth-action")).toContainText("Lead a release");

    await theirs.goto(orgId);
    await expect(report.page.getByTestId("growth-action")).toContainText("Lead a release");
    await expect(report.page.getByTestId("growth-competency")).toContainText("Level 1");
  });
});
