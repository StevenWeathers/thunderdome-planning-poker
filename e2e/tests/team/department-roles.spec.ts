import { expect, test } from "@fixtures/user-sessions";

test.describe("Department roles", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("adds a department role and merges it into the organization", async ({
      registeredPage,
    }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E DEPARTMENT ROLES ORGANIZATION");
      const api = `/api/organizations/${org.id}`;
      const created = await page.request.post(`${api}/departments`, {
        data: { name: "Engineering" },
      });
      const department = (await created.json()).data.id;

      await page.goto(`/organization/${org.id}/department/${department}`);
      await page.getByTestId("department-nav-item").filter({ hasText: "Roles" }).click();
      await page.getByTestId("org-role-add").click();
      await page.locator("#orgRoleName").fill("Chapter Lead");
      await page.getByTestId("org-role-save").click();
      await expect(
        page.getByTestId("org-role-name").filter({ hasText: "Chapter Lead" }),
      ).toBeVisible();

      await page.goto(`/organization/${org.id}/roles`);
      await page.getByTestId("org-role-add").click();
      await page.locator("#orgRoleName").fill("Chapter Lead");
      await page.getByTestId("org-role-save").click();
      await page.getByTestId("org-role-merge").click();
      await expect
        .poll(async () => {
          const roles = (await (await page.request.get(`${api}/roles`)).json()).data;
          return roles
            .filter((r: { name: string }) => r.name === "Chapter Lead")
            .map((r: any) => r.departmentId);
        })
        .toEqual([""]);
    });
  });
});
