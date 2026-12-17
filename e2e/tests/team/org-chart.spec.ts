import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization chart", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("shows someone without reporting lines and limits the chart", async ({
      registeredPage,
    }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E CHART ORGANIZATION");

      await page.goto(`/organization/${org.id}/directory`);
      await page.getByRole("button", { name: "Org Chart" }).click();
      await page.getByRole("button", { name: "Unassigned (1)" }).click();
      await expect(page.getByTestId("org-chart-person")).toHaveCount(1);
      await page.getByTestId("org-chart-show-me").click();

      await page.goto(`/organization/${org.id}/settings`);
      const settings = page.getByTestId("org-structure-settings");
      await settings
        .getByRole("checkbox", { name: "Only admins can see the whole org chart" })
        .check();
      await expect
        .poll(
          async () =>
            (await (await page.request.get(`/api/organizations/${org.id}/structure`)).json()).data,
        )
        .toEqual({ enabled: true, treeAdminsOnly: true });
    });
  });
});
