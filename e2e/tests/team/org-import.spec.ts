import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization reporting import", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("previews a file with errors, imports roles and exports them", async ({
      registeredPage,
    }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E IMPORT ORGANIZATION");
      const email = registeredPage.user.email;
      const file = (rows: string) => ({
        name: "lines.csv",
        mimeType: "text/csv",
        buffer: Buffer.from(`Email,Roles\n${rows}\n`),
      });

      await page.goto(`/organization/${org.id}/reporting`);
      await page.getByRole("button", { name: "Import CSV" }).click();
      const dialog = page.getByTestId("org-reporting-import");
      await dialog.getByLabel("CSV file").setInputFiles(file("nobody@example.com,CTO"));
      await expect(page.getByTestId("org-import-error")).toContainText("Not a member");
      await expect(page.getByTestId("org-reporting-import-save")).toBeDisabled();

      await dialog.getByLabel("CSV file").setInputFiles(file(`${email},CTO`));
      await page.getByTestId("org-reporting-import-save").click();
      await expect(dialog).toBeHidden();

      const exported = await page.request.get(
        `/api/organizations/${org.id}/reporting-links/export`,
      );
      expect(await exported.text()).toContain("CTO");
    });
  });
});
