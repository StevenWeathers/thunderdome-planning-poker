import { expect, test } from "@fixtures/user-sessions";

test.describe("Certifications and training", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("records a certification, verifies it and finds its holder", async ({
      registeredPage,
    }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E CERTIFICATIONS ORGANIZATION");

      await page.goto(`/organization/${org.id}/skills`);
      await page.getByTestId("credential-known-add").click();
      await page.locator("#credential-known-name").fill("Glass Safety");
      await page.locator("#credential-known-issuer").fill("Guild");
      await page.getByTestId("credential-known-save").click();
      await expect(page.getByTestId("credential-known")).toContainText("Glass Safety");

      await page.goto(`/organization/${org.id}/people/${registeredPage.user.id}`);
      await page.getByTestId("credential-add").click();
      await page.locator("#credential-name").fill("glass safety");
      await page.locator("#credential-earned").fill("2025-01-15");
      await page.getByTestId("credential-save").click();
      const record = page.getByTestId("member-credential");
      await expect(record).toContainText("Glass Safety");
      await expect(record).toContainText("Guild");

      await record.getByRole("button", { name: "Verify: Glass Safety" }).click();
      await expect(record).toContainText("Verified");

      await page.goto(`/organization/${org.id}/directory`);
      await page.getByTestId("directory-certification-filter").selectOption("Glass Safety");
      await expect(page.getByTestId("directory-card")).toHaveCount(1);
    });

    test("imports records, lists those expiring and exports them", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E EXPIRY ORGANIZATION");
      const soon = new Date(Date.now() + 30 * 86_400_000).toISOString().slice(0, 10);

      await page.goto(`/organization/${org.id}/skills`);
      await page.getByTestId("credential-transfer-import").click();
      await page.getByLabel("CSV file").setInputFiles({
        name: "records.csv",
        mimeType: "text/csv",
        buffer: Buffer.from(
          `Email,Certification,Expires\n${registeredPage.user.email},Forklift,${soon}\n`,
        ),
      });
      await expect(page.getByTestId("profile-import-summary")).toContainText("To add: 1.");
      await page.getByTestId("profile-import-save").click();
      await expect(page.getByTestId("credential-expiring")).toContainText("Forklift");

      const download = page.waitForEvent("download");
      await page.getByRole("link", { name: "Export CSV: Certification records" }).click();
      const stream = await (await download).createReadStream();
      let csv = "";
      for await (const chunk of stream) csv += chunk;
      expect(csv).toContain("Forklift");
    });
  });
});
