import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization profiles", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("fills in a profile from the directory and hides part of it", async ({
      registeredPage,
    }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E PROFILE ORGANIZATION");

      await page.goto(`/organization/${org.id}/directory`);
      await expect(page.getByTestId("profile-prompt")).toBeVisible();
      await page.getByTestId("directory-name").getByRole("link").click();

      await page.getByTestId("member-profile-edit").click();
      await page.locator("#member-profile-bio").fill("Keeps the lights on");
      await page.locator("#member-profile-ask").fill("Zymurgy");
      await page.getByText("Show my bio").click();
      await page.getByTestId("member-profile-save").click();

      await expect(page.getByTestId("member-profile-bio")).toContainText("Keeps the lights on");
      await expect(page.getByTestId("member-profile-bio")).toContainText("Only you can see this");
      await expect(page.getByTestId("profile-prompt")).toHaveCount(0);

      await page.goto(`/organization/${org.id}/directory`);
      await expect(page.getByTestId("directory-ask-me-about")).toContainText("Zymurgy");

      // switched off, there is no page to link to
      await page.goto(`/organization/${org.id}/settings`);
      await page.getByTestId("org-profile-settings").getByLabel("Use profiles").click();
      await expect(page.getByTestId("profile-completion")).toHaveCount(0);
      await page.goto(`/organization/${org.id}/directory`);
      await expect(page.getByTestId("directory-card")).toBeVisible();
      await expect(page.getByTestId("directory-name").getByRole("link")).toHaveCount(0);
      await expect(page.getByTestId("directory-ask-me-about")).toHaveCount(0);
    });

    test(
      "is closed to people outside the organization",
      { tag: "@api" },
      async ({ registeredPage, verifiedPage }) => {
        const org = await registeredPage.createOrg("E2E CLOSED PROFILE ORGANIZATION");
        const path = `/api/organizations/${org.id}/users/${registeredPage.user.id}/profile`;

        expect((await registeredPage.page.request.get(path)).status()).toBe(200);
        expect((await verifiedPage.page.request.get(path)).status()).toBe(403);
        expect(
          (await verifiedPage.page.request.put(path, { data: { bio: "not mine" } })).status(),
        ).toBe(403);
      },
    );
  });
});
