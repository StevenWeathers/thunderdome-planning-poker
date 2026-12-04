import { expect, test } from "@fixtures/user-sessions";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProfilePage } from "@fixtures/pages/profile-page";

test.describe("Passkeys", { tag: ["@user", "@registered"] }, () => {
  test("a registered user adds a passkey, logs in with it, and removes it", async ({
    registeredPage,
  }) => {
    const { page } = registeredPage;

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

    const profilePage = new ProfilePage(page);
    await profilePage.goto();
    const passkeys = page.getByTestId("passkeys");
    await passkeys.getByLabel("Passkey name").fill("E2E virtual key");
    // a session alone is not enough, the password is asked for again
    await passkeys.getByLabel("Your password").fill("not-the-password");
    await passkeys.getByRole("button", { name: "Add a passkey" }).click();
    await expect(
      page
        .getByTestId("notification-msg")
        .filter({ hasText: "password or authenticator code is incorrect" }),
    ).toBeVisible();
    await passkeys.getByLabel("Your password").fill("kentRules!");
    await passkeys.getByRole("button", { name: "Add a passkey" }).click();
    await expect(
      page.getByTestId("notification-msg").filter({ hasText: "Passkey added" }),
    ).toBeVisible();
    await expect(
      passkeys.getByTestId("passkey").filter({ hasText: "E2E virtual key" }),
    ).toBeVisible();

    // forgetting the session leaves the passkey as the only way in
    await page.context().clearCookies();
    await page.evaluate(() => localStorage.clear());
    const loginPage = new LoginPage(page);
    await loginPage.goto();
    await page.getByTestId("use-passkey").click();
    await expect(page.locator("h1")).toContainText("Welcome back");

    await profilePage.goto();
    await expect(
      passkeys.getByTestId("passkey").filter({ hasText: "E2E virtual key" }),
    ).toContainText("Last used");
    await passkeys.getByRole("button", { name: "Remove E2E virtual key" }).click();
    await page.getByRole("button", { name: "Remove", exact: true }).click();
    await expect(
      page.getByTestId("notification-msg").filter({ hasText: "Passkey removed" }),
    ).toBeVisible();
    // removing a passkey must not save the profile form it sits in
    await expect(
      page.getByTestId("notification-msg").filter({ hasText: "Profile updated" }),
    ).toHaveCount(0);
    await expect(passkeys.getByTestId("passkey")).toHaveCount(0);
  });
});
