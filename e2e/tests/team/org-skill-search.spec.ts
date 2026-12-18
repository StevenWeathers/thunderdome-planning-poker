import { expect, test } from "@fixtures/user-sessions";

test.describe("Finding people by skill", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("filters the directory and opens a skill's page", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E SKILL SEARCH ORGANIZATION");

      await page.goto(`/organization/${org.id}/people/${registeredPage.user.id}`);
      await page.locator("#member-skill-name").fill("Glassblowing");
      await page.locator("#member-skill-level").selectOption("intermediate");
      await page.getByTestId("member-skill-save").click();
      await expect(page.getByTestId("member-skills-have")).toContainText("Glassblowing");

      await page.goto(`/organization/${org.id}/directory`);
      await expect(page.getByTestId("directory-card")).toHaveCount(1);
      await page.getByTestId("directory-level-filter").selectOption("expert");
      await expect(page.getByTestId("directory-empty")).toBeVisible();
      await page.getByTestId("directory-level-filter").selectOption("beginner");
      await expect(page.getByTestId("directory-card")).toHaveCount(1);
      await page.getByTestId("directory-mentor-filter").check();
      await expect(page.getByTestId("directory-empty")).toBeVisible();
      await page.getByTestId("directory-mentor-filter").uncheck();

      await page.getByTestId("directory-skill").filter({ hasText: "Glassblowing" }).click();
      await page.getByTestId("directory-skill-page").click();
      await expect(page.getByTestId("skill-title")).toHaveText("Glassblowing");
      await expect(page.getByTestId("skill-holders").getByTestId("skill-person")).toContainText(
        "Intermediate",
      );
      await expect(page.getByTestId("skill-learners")).toContainText("No one yet.");
    });
  });
});
