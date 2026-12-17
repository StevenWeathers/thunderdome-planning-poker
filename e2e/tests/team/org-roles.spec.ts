import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization roles", { tag: "@organization" }, () => {
  test.describe("Unauthenticated user", { tag: "@unauthenticated" }, () => {
    test("redirects to login", async ({ page }) => {
      await page.goto("/organization/bbaf82ef-a2d3-4e9a-b824-5e56a03ac3aa/roles");

      await expect(page.locator('form[name="login"]')).toBeVisible();
    });
  });

  test.describe("Registered user", { tag: "@registered" }, () => {
    test("manages the roles of a new organization, which outsiders can't see", async ({
      registeredPage,
      verifiedPage,
    }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E ROLES ORGANIZATION");

      await page.goto(`/organization/${org.id}/roles`);
      const names = page.getByTestId("org-role-name");
      await expect(names.first()).toHaveText("CEO");
      await expect(names).toHaveCount(28);

      await page.getByTestId("org-role-add").click();
      await page.locator("#orgRoleName").fill("Release Captain");
      await page.getByTestId("org-role-save").click();
      await expect(names.last()).toHaveText("Release Captain");

      const row = page.getByRole("row").filter({ hasText: "Release Captain" });
      await row.getByRole("button", { name: "Move up: Release Captain" }).click();
      await expect(names.nth(27)).toHaveText("Release Captain");

      await page.goto(`/organization/${org.id}/users`);
      await page.getByTestId("org-roles-assign").click();
      await page.getByRole("checkbox", { name: "Release Captain" }).check();
      await page.getByTestId("org-member-roles-save").click();
      await expect(page.getByTestId("user-org-role")).toHaveText("Release Captain");

      await page.goto(`/organization/${org.id}/roles`);
      await expect(row.getByTestId("org-role-members")).toHaveText("1");
      await row.getByTestId("delete").click();
      await page.locator("#orgRoleReplacement").selectOption({ label: "Mentor" });
      await page.getByTestId("org-role-delete-confirm").click();
      await expect(names).toHaveCount(28);
      await expect(
        page.getByRole("row").filter({ hasText: "Mentor" }).getByTestId("org-role-members"),
      ).toHaveText("1");

      const outsider = await verifiedPage.page.request.get(`/api/organizations/${org.id}/roles`);
      expect(outsider.status()).toBe(403);
    });
  });
});
