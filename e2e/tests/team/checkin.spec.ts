import { expect, test } from "@fixtures/user-sessions";
import { TeamCheckinPage } from "@fixtures/pages/checkin-page";

test.describe("Team Checkin page", { tag: "@checkin" }, () => {
  test.describe("Unauthenticated user", { tag: "@unauthenticated" }, () => {
    test("redirects to login", async ({ page }) => {
      const teamPage = new TeamCheckinPage(page);
      await teamPage.goto("bbaf82ef-a2d3-4e9a-b824-5e56a03ac3aa");

      const loginForm = teamPage.page.locator('form[name="login"]');
      await expect(loginForm).toBeVisible();
    });
  });

  test.describe("Registered user", { tag: "@registered" }, () => {
    const sharedTestTeamName = "E2E SHARED TEST TEAM";
    let sharedTeam = { id: "" };
    test.beforeAll(async ({ registeredPage }) => {
      sharedTeam = await registeredPage.createTeam(sharedTestTeamName);
    });

    test("loads team checkin page", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);

      await teamPage.goto(sharedTeam.id);
      await expect(teamPage.page.locator("a", { hasText: sharedTestTeamName })).toBeVisible();
      await expect(teamPage.page.locator("h1")).toHaveText("Check In");
    });

    test("loads organization team checkin page", async ({ registeredPage }) => {
      const testTeamName = "E2E TEST TEAM";
      const testOrgName = "E2E TEST ORGANIZATION";
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const org = await registeredPage.createOrg(testOrgName);
      const team = await registeredPage.createOrgTeam(org.id, testTeamName);

      await teamPage.gotoOrg(org.id, team.id);
      await expect(teamPage.page.locator("a", { hasText: testOrgName })).toBeVisible();
      await expect(
        teamPage.page.locator(`a[href="/organization/${org.id}/team/${team.id}"]`),
      ).toBeVisible();
      await expect(teamPage.page.locator("h1")).toHaveText("Check In");
    });

    test("loads department team checkin page", async ({ registeredPage }) => {
      const testTeamName = "E2E TEST TEAM";
      const testDepartmentName = "E2E TEST DEPARTMENT";
      const testOrgName = "E2E TEST ORGANIZATION";
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const org = await registeredPage.createOrg(testOrgName);
      const dept = await registeredPage.createOrgDepartment(org.id, testDepartmentName);
      const team = await registeredPage.createDepartmentTeam(org.id, dept.id, testTeamName);

      await teamPage.gotoOrgDept(org.id, dept.id, team.id);
      await expect(teamPage.page.locator("a", { hasText: testOrgName })).toBeVisible();
      await expect(teamPage.page.locator("a", { hasText: testDepartmentName })).toBeVisible();
      await expect(
        teamPage.page.locator(
          `a[href="/organization/${org.id}/department/${dept.id}/team/${team.id}"]`,
        ),
      ).toBeVisible();
      await expect(teamPage.page.locator("h1")).toHaveText("Check In");
    });

    test("parks a topic, and resolves it into the history", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E PARKING LOT TEAM");
      const parkingLot = teamPage.page.locator('[data-testid="parking-lot"]');

      await teamPage.goto(team.id);
      await expect(parkingLot).toBeVisible();
      await expect(teamPage.page.locator('[data-testid="parking-lot-empty"]')).toBeVisible();

      // park it
      await teamPage.page.locator('[data-testid="parking-lot-new-title"]').fill("Flaky deploys");
      await teamPage.page.locator("#parking-lot-new-severity").selectOption("high");
      await teamPage.page.locator('[data-testid="parking-lot-add"]').click();

      const item = teamPage.page.locator('[data-testid="parking-lot-item"]');
      await expect(item).toHaveCount(1);
      await expect(teamPage.page.locator('[data-testid="parking-lot-item-title"]')).toHaveText(
        "Flaky deploys",
      );
      await expect(teamPage.page.locator('[data-testid="parking-lot-severity-badge"]')).toHaveText(
        "High",
      );
      await expect(teamPage.page.locator('[data-testid="parking-lot-count"]')).toHaveText("1 open");

      // it stays across a reload
      await teamPage.page.reload();
      await expect(item).toHaveCount(1);

      // resolve it
      await teamPage.page.locator('[data-testid="parking-lot-resolve"]').click();
      await teamPage.page
        .locator('[data-testid="parking-lot-resolution"]')
        .fill("Pinned the runner");
      await teamPage.page.locator('[data-testid="parking-lot-close-confirm"]').click();
      await expect(item).toHaveCount(0);
      await expect(teamPage.page.locator('[data-testid="parking-lot-count"]')).toHaveText("0 open");

      // and finds it in the history
      await teamPage.page.locator('[data-testid="parking-lot-history-toggle"]').click();
      const history = teamPage.page.locator('[data-testid="parking-lot-history-item"]');
      await expect(history).toHaveCount(1);
      await expect(history).toContainText("Flaky deploys");
      await expect(history).toContainText("Pinned the runner");
    });

    test("can checkin once today", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);

      await teamPage.goto(sharedTeam.id);

      await expect(teamPage.page.locator("h1")).toHaveText("Check In");

      // check in
      await teamPage.page.locator('[data-testid="check-in"]').click();
      await teamPage.page.locator("#yesterday >> p").fill("Yesterday I fixed bugs");
      await teamPage.page.locator("#today >> p").fill("Today I will write e2e tests");
      await teamPage.page.locator("data-testid=save").click();

      await expect(teamPage.page.locator('[data-testid="check-in"]')).toBeDisabled();
      await expect(teamPage.page.locator('[data-testid="checkin"]')).toBeVisible();
      await expect(teamPage.page.locator('[data-testid="checkin-yesterday"]')).toHaveText(
        "Yesterday I fixed bugs",
      );
      await expect(teamPage.page.locator('[data-testid="checkin-today"]')).toHaveText(
        "Today I will write e2e tests",
      );
      await expect(teamPage.page.locator('[data-testid="checkin-blockers"]')).not.toBeVisible();
      await expect(teamPage.page.locator('[data-testid="checkin-discuss"]')).not.toBeVisible();

      // edit checkin - @TODO separate this into its own test
      await teamPage.page.locator('[data-testid="checkin-actions-menu"]').click();
      await teamPage.page.locator('[data-testid="checkin-edit"]').click();
      await teamPage.page.locator("#blockers >> p").fill("Blocked by procrastination");
      await teamPage.page.locator("#discuss >> p").fill("Whats next?");
      await teamPage.page.locator("data-testid=save").click();

      await expect(teamPage.page.locator('[data-testid="checkin-blockers"]')).toHaveText(
        "Blocked by procrastination",
      );
      await expect(teamPage.page.locator('[data-testid="checkin-discuss"]')).toHaveText(
        "Whats next?",
      );

      // delete checkin - @TODO separate this into its own test
      await teamPage.page.locator('[data-testid="checkin-actions-menu"]').click();
      await teamPage.page.locator('[data-testid="checkin-delete"]').click();
      await expect(teamPage.page.locator('[data-testid="check-in"]')).not.toBeDisabled();
      await expect(teamPage.page.locator('[data-testid="checkin"]')).not.toBeVisible();
    });
  });
});
