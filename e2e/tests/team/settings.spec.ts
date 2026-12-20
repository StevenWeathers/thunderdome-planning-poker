import { expect, test } from "@fixtures/user-sessions";

test.describe("Settings pages", { tag: ["@team", "@settings"] }, () => {
  test(
    "a team shows one group of settings at a time and keeps the choice in the address",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E SETTINGS TEAM");

      await page.goto(`/team/${team.id}`);
      await page.locator('[data-testid="team-nav-item"]', { hasText: "Settings" }).click();
      await expect(page).toHaveURL(`/team/${team.id}/settings`);
      await expect(page.locator("h1")).toContainText("E2E SETTINGS TEAM");

      await page.getByTestId("settings-group-work-items").click();
      await expect(page).toHaveURL(`/team/${team.id}/settings?settings=work-items`);
      await expect(page.getByTestId("item-settings")).toBeVisible();

      // a reload stays on the group
      await page.reload();
      await expect(page.getByTestId("item-settings")).toBeVisible();

      await page.getByTestId("settings-group-retro").click();
      await expect(page.getByTestId("item-settings")).toHaveCount(0);
    },
  );

  test(
    "a team admin renames the team from its settings",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E RENAME TEAM");

      await page.goto(`/team/${team.id}/settings`);
      await page.getByTestId("team-edit").click();
      const name = page.getByRole("dialog").getByRole("textbox");
      await name.fill("E2E RENAMED TEAM");
      await name.press("Enter");

      await expect(page.locator("h1")).toContainText("E2E RENAMED TEAM");
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
  );

  test(
    "a team admin deletes the team from its settings",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E DELETE TEAM");

      await page.goto(`/team/${team.id}/settings`);
      await page.getByTestId("team-delete").click();
      await page.getByTestId("confirm-confirm").click();

      await expect(page).toHaveURL(/\/teams$/);
      const gone = await page.request.get(`/api/teams/${team.id}`);
      expect(gone.ok()).toBe(false);
    },
  );

  test(
    "a team of an organization is not deleted from its settings",
    { tag: ["@registered", "@organization"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E SETTINGS TEAM ORG");
      const team = await registeredPage.createOrgTeam(org.id, "E2E ORG SETTINGS TEAM");

      await page.goto(`/organization/${org.id}/team/${team.id}/settings`);

      await expect(page.locator("h1")).toContainText("E2E ORG SETTINGS TEAM");
      await expect(page.getByTestId("team-edit")).toBeVisible();
      await expect(page.getByTestId("team-delete")).toHaveCount(0);
    },
  );

  test(
    "an organization admin renames and deletes the organization from its settings",
    { tag: ["@registered", "@organization"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E SETTINGS ORG");

      await page.goto(`/organization/${org.id}`);
      await page.locator('[data-testid="organization-nav-item"]', { hasText: "Settings" }).click();
      await expect(page).toHaveURL(`/organization/${org.id}/settings`);

      await page.getByTestId("organization-edit").click();
      const name = page.getByRole("dialog").getByRole("textbox");
      await name.fill("E2E RENAMED ORG");
      await name.press("Enter");
      await expect(page.locator("h1")).toContainText("E2E RENAMED ORG");

      await page.getByTestId("organization-delete").click();
      await page.getByTestId("confirm-confirm").click();
      await expect(page).toHaveURL(/\/teams$/);
    },
  );

  test(
    "a department admin renames and deletes the department from its settings",
    { tag: ["@registered", "@department"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E SETTINGS DEPT ORG");
      const dept = await registeredPage.createOrgDepartment(org.id, "E2E SETTINGS DEPT");

      await page.goto(`/organization/${org.id}/department/${dept.id}`);
      await page.getByTestId("department-nav-item").filter({ hasText: "Settings" }).click();
      await expect(page).toHaveURL(`/organization/${org.id}/department/${dept.id}/settings`);
      // a department only has settings for work items
      await expect(page.getByTestId("item-settings")).toBeVisible();

      await page.getByTestId("department-edit").click();
      const name = page.getByRole("dialog").getByRole("textbox");
      await name.fill("E2E RENAMED DEPT");
      await name.press("Enter");
      await expect(page.locator("h1")).toContainText("E2E RENAMED DEPT");

      await page.getByTestId("department-delete").click();
      await page.getByTestId("confirm-confirm").click();
      await expect(page).toHaveURL(`/organization/${org.id}/departments`);
    },
  );
});
