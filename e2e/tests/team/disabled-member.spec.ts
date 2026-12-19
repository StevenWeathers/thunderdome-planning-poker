import { mergeTests } from "@playwright/test";

import { expect, test as databaseTest } from "@fixtures/test-setup";
import { test as sessionTest } from "@fixtures/user-sessions";

const test = mergeTests(databaseTest, sessionTest);

test.describe("Disabled members", { tag: ["@organization", "@registered"] }, () => {
  test("are marked in member lists and as a lead", async ({ registeredPage, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const org = await registeredPage.createOrg(`Disabled Marks ${Date.now()}`);
    const lead = await seeder.createUser(
      "Disabled Lead",
      `disabled-lead-${Date.now()}@example.com`,
    );
    const report = await seeder.createUser(
      "Active Report",
      `active-report-${Date.now()}@example.com`,
    );
    await seeder.addUserToOrg(lead.id, org.id);
    await seeder.addUserToOrg(report.id, org.id);
    await pool.query(
      `WITH role AS (
        INSERT INTO thunderdome.organization_role (organization_id, name, kind)
        VALUES ($1, 'Line Manager', 'reporting') RETURNING id
      )
      INSERT INTO thunderdome.organization_reporting_link
        (organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
      SELECT $1, $2, $3, role.id, 'Line Manager', 'reporting', TRUE FROM role`,
      [org.id, report.id, lead.id],
    );
    await pool.query(
      "UPDATE thunderdome.organization_user SET disabled_date = NOW() WHERE organization_id = $1 AND user_id = $2",
      [org.id, lead.id],
    );

    const page = registeredPage.page;
    await page.goto(`/organization/${org.id}/users`);
    const row = page.getByRole("row").filter({ hasText: "Disabled Lead" });
    await expect(row.getByTestId("member-disabled")).toBeVisible();

    await page.goto(`/organization/${org.id}/reporting`);
    await expect(
      page.getByTestId("org-reporting-link").getByTestId("member-disabled"),
    ).toBeVisible();
  });
});

test.describe("Disabling members", { tag: ["@organization", "@registered"] }, () => {
  test("an admin disables a member and enables them again", async ({
    registeredPage,
    testDatabase,
  }) => {
    const { seeder } = testDatabase;
    const org = await registeredPage.createOrg(`Disable Members ${Date.now()}`);
    const member = await seeder.createUser("Away Member", `away-member-${Date.now()}@example.com`);
    await seeder.addUserToOrg(member.id, org.id);

    const page = registeredPage.page;
    await page.goto(`/organization/${org.id}/users`);
    const row = page.getByRole("row").filter({ hasText: "Away Member" });
    await row.getByRole("button", { name: "Disable: Away Member" }).click();
    await expect(page.getByText("Boards without a join code stay open")).toBeVisible();
    await page.getByTestId("confirm-confirm").click();
    await expect(row.getByTestId("member-disabled")).toBeVisible();

    await row.getByRole("button", { name: "Enable: Away Member" }).click();
    await expect(row.getByTestId("member-disabled")).toHaveCount(0);
  });
});
