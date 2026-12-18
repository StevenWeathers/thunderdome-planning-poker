import { expect, test } from "@fixtures/user-sessions";
import { ReviewCyclesPage } from "@fixtures/pages/review-cycles-page";
import { setupDB } from "@fixtures/db/setup";

test.describe("Review cycles", { tag: ["@organization", "@registered"] }, () => {
  test("an organization runs a cycle along its reporting lines and its people see who can read it", async ({
    registeredPage,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E CYCLE ORG ${Date.now()}`],
    );
    const join = (userId: string, role: string) =>
      pool.query(
        `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
        [orgId, userId, role],
      );
    await join(registeredPage.user.id, "ADMIN");
    const reportId = await insert(
      `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`,
      ["E2E Cycle Report"],
    );
    await join(reportId, "MEMBER");
    const roleId = await insert(
      `INSERT INTO thunderdome.organization_role (organization_id, name, can_write_reviews)
        VALUES ($1, 'E2E Lead', TRUE) RETURNING id`,
      [orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_reporting_link
        (organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
        VALUES ($1, $2, $3, $4, 'E2E Lead', 'reporting', TRUE)`,
      [orgId, reportId, registeredPage.user.id, roleId],
    );
    await pool.end();

    const page = registeredPage.page;
    const cycles = new ReviewCyclesPage(page);
    await cycles.goto(`/organization/${orgId}`);
    await cycles.create("E2E Q1", "sbi", { Self: "2027-04-09", "Reporting line": "2027-04-16" });

    await expect(cycles.subjects).toHaveCount(2);
    await expect(cycles.subjects.filter({ hasText: "E2E Cycle Report" })).toContainText(
      `Reporting line: ${registeredPage.user.name}`,
    );

    await cycles.addHRReviewer("E2E Cycle Report");
    await expect(
      page.getByRole("button", { name: "Remove HR reviewer E2E Cycle Report" }),
    ).toBeVisible();

    await page.getByRole("button", { name: /^Remove Self review of E2E Cycle Report/ }).click();
    await expect(page.getByText("Self: E2E Cycle Report reviews E2E Cycle Report")).toBeVisible();

    await page.getByRole("button", { name: "Back to cycles" }).click();
    await expect(cycles.cycles.filter({ hasText: "E2E Q1" })).toContainText("Reviews: 2");

    await page.goto("/my-work");
    const mine = page.getByRole("region", { name: "My review cycles" });
    await expect(mine).toContainText("Reporting line: Due Apr 16, 2027");
    await expect(mine).toContainText("HR reviewers who can read what is written: E2E Cycle Report");
  });
});
