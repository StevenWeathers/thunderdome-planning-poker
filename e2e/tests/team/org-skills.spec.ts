import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization skill catalog", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("builds a catalog, edits it and retires a skill", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E SKILL ORGANIZATION");

      await page.goto(`/organization/${org.id}/skills`);
      await expect(page.getByTestId("skill-none")).toBeVisible();

      await page.getByTestId("skill-add").click();
      await page.locator("#skill-name").fill("Zymurgy");
      await page.locator("#skill-category").fill("Brewing");
      await page.getByTestId("skill-save").click();
      await expect(page.getByTestId("skill-name")).toHaveText("Zymurgy");

      await page.getByTestId("skill-starter").click();
      await expect(page.getByTestId("skill-name").filter({ hasText: "Kubernetes" })).toBeVisible();

      await page.getByRole("button", { name: "Edit skill: Zymurgy" }).click();
      await page.locator("#skill-name").fill("Brewing science");
      await page.getByTestId("skill-save").click();

      await page.getByRole("button", { name: "Retire: Brewing science" }).click();
      await expect(page.getByRole("button", { name: "Restore: Brewing science" })).toBeVisible();
    });

    test(
      "is closed to people outside the organization",
      { tag: "@api" },
      async ({ registeredPage, verifiedPage }) => {
        const org = await registeredPage.createOrg("E2E CLOSED SKILL ORGANIZATION");
        const path = `/api/organizations/${org.id}/skills`;

        expect(
          (await registeredPage.page.request.post(path, { data: { name: "Go" } })).status(),
        ).toBe(200);
        expect((await verifiedPage.page.request.get(path)).status()).toBe(403);
        expect(
          (await verifiedPage.page.request.post(path, { data: { name: "Java" } })).status(),
        ).toBe(403);
      },
    );
  });
});
