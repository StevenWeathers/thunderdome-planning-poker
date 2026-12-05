import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProfilePage } from "@fixtures/pages/profile-page";

test.describe("Passkeys", { tag: ["@user", "@passkey"] }, () => {
  // Removing a passkey ends the user's other sessions, so this uses a user of its own rather than the shared
  // registered user whose sessions the other tests are signed in with.
  test("a user adds a passkey, logs in with it, and removes it", async ({ page, testDatabase }) => {
    const email = testDatabase.seeder.generateEmail("passkeyuser");
    const user = await testDatabase.seeder.createUser(
      "E2E Passkey User",
      email,
      "REGISTERED",
      true,
    );

    try {
      // stands in for the device's authenticator, which a headless browser doesn't have
      const cdp = await page.context().newCDPSession(page);
      await cdp.send("WebAuthn.enable");
      await cdp.send("WebAuthn.addVirtualAuthenticator", {
        options: {
          protocol: "ctap2",
          transport: "internal",
          hasResidentKey: true,
          hasUserVerification: true,
          isUserVerified: true,
          automaticPresenceSimulation: true,
        },
      });

      const loginPage = new LoginPage(page);
      await loginPage.goto();
      await loginPage.login(user.email, "kentRules!");
      await expect(page.locator("h1")).toContainText("Welcome back");

      const profilePage = new ProfilePage(page);
      await profilePage.goto("security");
      const passkeys = page.getByTestId("passkeys");
      // the form is behind a button, in a dialog
      await passkeys.getByRole("button", { name: "Add a passkey" }).click();
      const addDialog = page.getByRole("dialog");
      await addDialog.getByLabel("Passkey name").fill("E2E virtual key");
      // a session alone is not enough, the password is asked for again
      await addDialog.getByLabel("Your password").fill("not-the-password");
      await addDialog.getByRole("button", { name: "Add a passkey" }).click();
      await expect(
        page
          .getByTestId("notification-msg")
          .filter({ hasText: "password or authenticator code is incorrect" }),
      ).toBeVisible();
      await addDialog.getByLabel("Your password").fill("kentRules!");
      await addDialog.getByRole("button", { name: "Add a passkey" }).click();
      await expect(
        page.getByTestId("notification-msg").filter({ hasText: "Passkey added" }),
      ).toBeVisible();
      await expect(
        passkeys.getByTestId("passkey").filter({ hasText: "E2E virtual key" }),
      ).toBeVisible();

      // forgetting the session leaves the passkey as the only way in
      await page.context().clearCookies();
      await page.evaluate(() => localStorage.clear());
      await loginPage.goto();
      await page.getByTestId("use-passkey").click();
      await expect(page.locator("h1")).toContainText("Welcome back");

      await profilePage.goto("security");
      await expect(
        passkeys.getByTestId("passkey").filter({ hasText: "E2E virtual key" }),
      ).toContainText("Last used");
      await passkeys.getByRole("button", { name: "Remove E2E virtual key" }).click();
      await page.getByRole("button", { name: "Remove", exact: true }).click();
      await expect(
        page.getByTestId("notification-msg").filter({ hasText: "Passkey removed" }),
      ).toBeVisible();
      // removing a passkey must not save the profile
      await expect(
        page.getByTestId("notification-msg").filter({ hasText: "Profile updated" }),
      ).toHaveCount(0);
      await expect(passkeys.getByTestId("passkey")).toHaveCount(0);
    } finally {
      await testDatabase.seeder.deleteUserByEmail(user.email);
    }
  });
});
