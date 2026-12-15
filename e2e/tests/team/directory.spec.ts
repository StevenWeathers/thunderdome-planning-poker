import { expect, test } from "@fixtures/user-sessions";
import { ProfilePage } from "@fixtures/pages/profile-page";

test.describe("People directory", { tag: "@directory" }, () => {
  test.describe("Unauthenticated user", { tag: "@unauthenticated" }, () => {
    test("redirects to login", async ({ page }) => {
      await page.goto("/team/bbaf82ef-a2d3-4e9a-b824-5e56a03ac3aa/directory");

      await expect(page.locator('form[name="login"]')).toBeVisible();
    });
  });

  test.describe("Registered user", { tag: "@registered" }, () => {
    test("shares only what they choose and is found by skill", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E DIRECTORY TEAM");

      // fill in everything, but share only the skills
      await new ProfilePage(page).goto("directory");
      await page.getByTestId("directory-skill-input").fill("Zymurgy");
      await page.getByTestId("directory-skill-add").click();
      await page.locator("#directory-ask-me-about").fill("Secret brewing recipes");
      await page.getByText("Show my skills").click();
      const saved = page.waitForResponse(
        (res) => res.url().endsWith("/directory-profile") && res.request().method() === "PUT",
      );
      await page.getByTestId("directory-profile-save").click();
      expect((await saved).ok()).toBeTruthy();

      await page.goto(`/team/${team.id}/directory`);
      const card = page.getByTestId("directory-card").filter({ hasText: registeredPage.user.name });
      await expect(card).toBeVisible();
      await expect(card.getByTestId("directory-person-skill")).toHaveText("Zymurgy");
      await expect(card.getByTestId("directory-ask-me-about")).toHaveCount(0);

      // a hidden field can't be found, a shared one can
      await page.getByTestId("directory-search").fill("brewing");
      await expect(page.getByTestId("directory-empty")).toBeVisible();
      await page.getByTestId("directory-search").fill("zymurg");
      await expect(card).toBeVisible();

      await page.getByTestId("directory-search").fill("");
      await page.getByTestId("directory-skill").filter({ hasText: "Zymurgy" }).click();
      await expect(card).toBeVisible();
    });

    test("is open to members of an organization and its department only", async ({
      registeredPage,
      verifiedPage,
    }) => {
      const org = await registeredPage.createOrg("E2E DIRECTORY ORGANIZATION");
      const dept = await registeredPage.createOrgDepartment(org.id, "E2E DIRECTORY DEPARTMENT");
      await registeredPage.createDepartmentTeam(org.id, dept.id, "E2E DIRECTORY DEPT TEAM");

      for (const path of [
        `/api/organizations/${org.id}/directory`,
        `/api/organizations/${org.id}/departments/${dept.id}/directory`,
      ]) {
        const own = await registeredPage.page.request.get(path);
        expect(own.status()).toBe(200);
        const entries = (await own.json()).data;
        // the organization lists its creator, a new department has no members yet
        if (!path.includes("/departments/")) {
          expect(entries.map((e: { id: string }) => e.id)).toContain(registeredPage.user.id);
        }
        // the directory never carries an email address
        expect(JSON.stringify(entries)).not.toContain(registeredPage.user.email);

        const outsider = await verifiedPage.page.request.get(path);
        expect(outsider.status()).toBe(403);
      }

      await registeredPage.page.goto(`/organization/${org.id}/directory`);
      await expect(registeredPage.page.getByTestId("directory-card")).toContainText(
        registeredPage.user.name,
      );
    });

    test(
      "profile can't be read or changed by another user",
      { tag: "@api" },
      async ({ registeredPage, verifiedPage }) => {
        const path = `/api/users/${registeredPage.user.id}/directory-profile`;

        expect((await verifiedPage.page.request.get(path)).status()).toBe(403);
        expect(
          (await verifiedPage.page.request.put(path, { data: { showSkills: true } })).status(),
        ).toBe(403);
      },
    );

    test("rejects an invalid time zone", { tag: "@api" }, async ({ registeredPage }) => {
      const res = await registeredPage.page.request.put(
        `/api/users/${registeredPage.user.id}/directory-profile`,
        { data: { timezone: "Mars/Olympus" } },
      );

      expect(res.status()).toBe(400);
    });
  });
});
