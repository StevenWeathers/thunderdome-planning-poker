import { expect, test } from "@fixtures/user-sessions";

test.describe("Hidden features", { tag: ["@team", "@scope-features"] }, () => {
  test(
    "a team admin hides a feature from the navigation and the page and shows it again",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E HIDE FEATURE TEAM");
      const directoryLink = page.locator('[data-testid="team-nav-item"]', { hasText: "Directory" });

      await page.goto(`/team/${team.id}/settings`);
      await expect(directoryLink).toBeVisible();

      await page.getByTestId("scope-feature-directory").uncheck();
      await page.getByTestId("scope-features-save").click();
      await expect(directoryLink).toHaveCount(0);

      // not reachable from the app by its address either
      await page.goto(`/team/${team.id}/directory`);
      await expect(page.getByTestId("feature-hidden")).toBeVisible();
      await expect(directoryLink).toHaveCount(0);

      await page.goto(`/team/${team.id}/settings`);
      await page.getByTestId("scope-feature-directory").check();
      await page.getByTestId("scope-features-save").click();
      await expect(directoryLink).toBeVisible();

      await page.goto(`/team/${team.id}/directory`);
      await expect(page.getByTestId("feature-hidden")).toHaveCount(0);
    },
  );

  test(
    "a team can not show what its organization hides",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E HIDE FEATURE ORG");
      const team = await registeredPage.createOrgTeam(org.id, "E2E HIDE FEATURE ORG TEAM");

      await page.goto(`/organization/${org.id}/settings`);
      await page.getByTestId("scope-feature-directory").uncheck();
      await page.getByTestId("scope-features-save").click();
      await expect(
        page.locator('[data-testid="organization-nav-item"]', {
          hasText: "Directory",
        }),
      ).toHaveCount(0);

      await page.goto(`/organization/${org.id}/team/${team.id}/settings`);
      await expect(page.getByTestId("scope-feature-directory")).toBeDisabled();
      await expect(page.getByTestId("scope-feature-directory")).not.toBeChecked();
      await expect(
        page.locator('[data-testid="team-nav-item"]', { hasText: "Directory" }),
      ).toHaveCount(0);
    },
  );

  test(
    "the API lists and sets the hidden features, and keeps the data's endpoints working",
    { tag: ["@registered", "@api"] },
    async ({ registeredPage }) => {
      const request = registeredPage.page.request;
      const team = await registeredPage.createTeam("E2E HIDE FEATURE API TEAM");

      const initial = await request.get(`/api/teams/${team.id}/features`);
      expect(initial.status()).toBe(200);
      expect((await initial.json()).data).toEqual({ hidden: [], inherited: [] });

      const saved = await request.put(`/api/teams/${team.id}/features`, {
        data: { hidden: ["wiki", "retro"] },
      });
      expect(saved.status()).toBe(200);
      expect((await saved.json()).data.hidden).toEqual(["retro", "wiki"]);

      // hiding is presentation only, the API doesn't refuse the feature
      const retros = await request.get(`/api/teams/${team.id}/retros?limit=10&offset=0`);
      expect(retros.status()).toBe(200);

      const invalid = await request.put(`/api/teams/${team.id}/features`, {
        data: { hidden: ["nonsense"] },
      });
      expect(invalid.status()).toBe(400);
    },
  );
});
