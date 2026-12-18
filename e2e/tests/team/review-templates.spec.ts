import { expect, test } from "@fixtures/user-sessions";
import { ReviewTemplatesPage } from "@fixtures/pages/review-templates-page";
import { setupDB } from "@fixtures/db/setup";

test.describe("Review templates", { tag: ["@organization", "@registered"] }, () => {
  test("an organization's template is built, previewed, changed and seen by its department", async ({
    registeredPage,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E REVIEW ORG ${Date.now()}`],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [orgId, registeredPage.user.id],
    );
    const departmentId = await insert(
      `INSERT INTO thunderdome.organization_department (organization_id, name) VALUES ($1, 'Eng') RETURNING id`,
      [orgId],
    );
    await pool.end();

    const templates = new ReviewTemplatesPage(registeredPage.page);
    const orgPath = `/organization/${orgId}`;
    await templates.goto(orgPath);
    await templates.startFrom("soia");
    await templates.saveAs("Quarterly SOIA");
    await expect(templates.templates.filter({ hasText: "Quarterly SOIA" })).toContainText(
      "Questions: 4",
    );

    const saved = templates.templates.filter({ hasText: "Quarterly SOIA" });
    await saved.getByRole("button", { name: "Edit" }).click();
    await templates.builder.getByRole("button", { name: "Remove" }).last().click();
    await templates.saveAs("Quarterly SOI");
    await expect(templates.templates).toContainText(["Questions: 3"]);

    await templates.templates.getByRole("button", { name: "Preview" }).click();
    await expect(registeredPage.page.getByTestId("review-preview-question")).toHaveCount(3);
    await expect(registeredPage.page.getByRole("button", { name: "Checklist" })).toHaveCount(0);

    await templates.goto(`${orgPath}/department/${departmentId}`);
    const inherited = templates.templates.filter({ hasText: "Quarterly SOI" });
    await expect(inherited).toContainText("From Organization");
    await expect(inherited.getByRole("button", { name: "Edit" })).toHaveCount(0);
  });
});
