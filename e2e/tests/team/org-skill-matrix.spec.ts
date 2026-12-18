import { expect, test } from "@fixtures/user-sessions";

test.describe("Skills matrix", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("shows who has a skill and exports it", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E MATRIX ORGANIZATION");
      const added = await page.request.post(
        `/api/organizations/${org.id}/users/${registeredPage.user.id}/profile/skills`,
        { data: { name: "Glassblowing", learning: false, level: "expert", mentor: true } },
      );
      expect(added.ok()).toBeTruthy();

      await page.goto(`/organization/${org.id}/directory`);
      await page.getByRole("button", { name: "Skills matrix" }).click();
      await expect(page.getByTestId("skill-matrix-skill")).toContainText("Glassblowing");
      await expect(page.getByTestId("skill-matrix-skill")).toContainText("Only one person");
      await expect(page.getByTestId("skill-matrix-person")).toContainText("Expert");

      const download = page.waitForEvent("download");
      await page.getByTestId("skill-matrix-export").click();
      const stream = await (await download).createReadStream();
      let csv = "";
      for await (const chunk of stream) csv += chunk;
      expect(csv).toContain("Glassblowing");
      expect(csv).toContain("expert (mentor)");
    });
  });
});
