import { expect, test } from "@fixtures/user-sessions";
import { OneOnOnesPage } from "@fixtures/pages/one-on-ones-page";
import { setupDB } from "@fixtures/db/setup";

test.describe("1:1s", { tag: ["@organization", "@registered"] }, () => {
  test("a lead and a report hold a 1:1 that nobody else can read", async ({
    registeredPage: lead,
    verifiedPage: report,
    adminPage: other,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E 1:1 ORG ${Date.now()}`],
    );
    for (const person of [lead, report, other]) {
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

    const mine = new OneOnOnesPage(lead.page);
    await mine.goto();
    await mine.start(orgId, report.user.id);
    await expect(mine.meeting).toBeVisible();
    const url = lead.page.url();
    await mine.addTopic("Career plans");
    await expect(mine.meeting).toContainText("Career plans");
    await mine.addAction("Book a course");
    await expect(mine.meeting).toContainText("Book a course");
    await mine.saveNote("Only the lead reads this");

    await report.page.goto(url);
    const theirs = new OneOnOnesPage(report.page);
    await expect(theirs.meeting).toContainText("Career plans");
    await expect(theirs.meeting.getByLabel("My private note")).toHaveValue("");

    // the meeting is held, and the unfinished action comes to the next
    await report.page.getByTestId("one-on-one-close").click();
    await expect(report.page.getByTestId("one-on-one-past")).toHaveCount(1);
    await expect(theirs.meeting).toContainText("Book a course");
    await expect(theirs.meeting).not.toContainText("Career plans");

    await other.page.goto(url);
    await expect(other.page.getByText("1:1 not found")).toBeVisible();
  });
});
