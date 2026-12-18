import { expect, test } from "@fixtures/user-sessions";
import { GoalsPage } from "@fixtures/pages/goals-page";
import { setupDB } from "@fixtures/db/setup";

test.describe("Personal goals", { tag: ["@organization", "@registered"] }, () => {
  test("a person keeps a goal, which the person they report to sees", async ({
    registeredPage: report,
    verifiedPage: lead,
    adminPage: peer,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E GOAL ORG ${Date.now()}`],
    );
    for (const person of [report, lead, peer]) {
      await pool.query(
        `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
        [orgId, person.user.id],
      );
    }
    const roleId = await insert(
      `INSERT INTO thunderdome.organization_role (organization_id, name) VALUES ($1, 'Lead') RETURNING id`,
      [orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_reporting_link
        (organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
        VALUES ($1, $2, $3, $4, 'Lead', 'reporting', TRUE)`,
      [orgId, report.user.id, lead.user.id, roleId],
    );
    await pool.end();

    const title = `E2E speak at a conference ${orgId}`;
    const mine = new GoalsPage(report.page);
    await mine.goto();
    const organization = report.page.locator("#goalOrganization");
    if (await organization.isVisible()) await organization.selectOption(orgId);
    await mine.add(title);
    await mine.open(title);
    await mine.addKeyResult("Talks given", "4");
    await expect(mine.goals).toContainText("Talks given");
    await mine.checkIn("Talks given", "1", "First talk done");
    await expect(mine.goals).toContainText("First talk done");
    await expect(mine.goals.getByTestId("objective-progress").first()).toContainText("25%");

    await lead.page.goto(`/organization/${orgId}/people/${report.user.id}`);
    const seen = new GoalsPage(lead.page);
    await seen.open(title);
    await expect(seen.goals).toContainText("First talk done");
    await expect(lead.page.getByTestId("goal-check-in")).toHaveCount(0);

    await peer.page.goto(`/organization/${orgId}/people/${report.user.id}`);
    await expect(peer.page.getByTestId("member-profile")).toBeVisible();
    await expect(peer.page.getByTestId("personal-goals")).toHaveCount(0);
  });
});
