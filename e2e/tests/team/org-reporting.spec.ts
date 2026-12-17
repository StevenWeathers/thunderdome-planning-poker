import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization reporting lines", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("sets a reporting line and switches the structure off", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E REPORTING ORGANIZATION");
      const api = `/api/organizations/${org.id}`;

      await page.goto(`/organization/${org.id}/reporting`);
      await expect(page.getByTestId("org-reporting-assign")).toBeDisabled();

      // the only member can't report to themselves
      const roles = (await (await page.request.get(`${api}/roles`)).json()).data;
      const me = (await (await page.request.get("/api/auth/user")).json()).data;
      await page.request.put(`${api}/users/${me.id}/roles`, { data: { roleIds: [roles[0].id] } });
      const self = await page.request.post(`${api}/reporting-links`, {
        data: { userIds: [me.id], leadId: me.id, roleId: roles[0].id },
      });
      expect(self.status()).toBe(400);

      await page.goto(`/organization/${org.id}/settings`);
      await page
        .getByTestId("org-structure-settings")
        .getByRole("checkbox", { name: "Use org roles and reporting lines" })
        .uncheck();
      await expect
        .poll(async () => (await page.request.get(`${api}/reporting-links`)).status())
        .toBe(403);
    });
  });
});
