import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization people export", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("downloads the people of the organization as a zip", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E PEOPLE EXPORT ORG");

      await page.goto(`/organization/${org.id}`);
      const download = page.waitForEvent("download");
      await page.getByRole("button", { name: "Export people" }).click();

      const file = await download;
      expect(file.suggestedFilename()).toBe("organization-people.zip");
      const response = await page.request.get(`/api/organizations/${org.id}/people/export`);
      expect(response.headers()["content-type"]).toBe("application/zip");
      // the names of the files in a zip aren't compressed
      expect((await response.body()).toString("latin1")).toContain("members.csv");
    });
  });
});
