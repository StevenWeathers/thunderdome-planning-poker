import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization profile skills", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("adds skills to a profile, is found by them and hides them", async ({
      registeredPage,
    }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E MEMBER SKILL ORGANIZATION");
      const profile = `/organization/${org.id}/people/${registeredPage.user.id}`;

      await page.goto(profile);
      await page.locator("#member-skill-name").fill("Zymurgy");
      await page.locator("#member-skill-level").selectOption("advanced");
      await page.getByTestId("member-skill-save").click();
      await expect(page.getByTestId("member-skills-have")).toContainText("Zymurgy");

      await page.locator("#member-skill-name").fill("Cooperage");
      await page.locator("#member-skill-type").selectOption("learn");
      await page.getByTestId("member-skill-save").click();
      await expect(page.getByTestId("member-skills-learn")).toContainText("Cooperage");

      // only what is held can be searched for
      await page.goto(`/organization/${org.id}/directory`);
      await expect(page.getByTestId("directory-person-skill")).toHaveText("Zymurgy");

      await page.goto(profile);
      await page.getByRole("checkbox", { name: "Show my skills" }).click();
      await expect(page.getByRole("checkbox", { name: "Show my skills" })).not.toBeChecked();
      await page.goto(`/organization/${org.id}/directory`);
      await expect(page.getByTestId("directory-card")).toBeVisible();
      await expect(page.getByTestId("directory-person-skill")).toHaveCount(0);
    });
  });
});
