import { expect, test } from "@fixtures/user-sessions";
import { ProfilePage } from "@fixtures/pages/profile-page";
import { uniqueSuffix } from "@fixtures/random";

// a name no earlier run used, so leftovers from a failed run are never mistaken for this one
const uniqueName = (name: string) => `${name} ${uniqueSuffix()}`;

test.describe("User Profile page", { tag: ["@user"] }, () => {
  test("Unauthenticated user redirects to login", { tag: "@unauthenticated" }, async ({ page }) => {
    const profilePage = new ProfilePage(page);
    await profilePage.goto();

    const loginForm = profilePage.page.locator('form[name="login"]');
    await expect(loginForm).toBeVisible();
  });

  test("Guest user successfully loads", { tag: "@guest" }, async ({ guestPage }) => {
    const profilePage = new ProfilePage(guestPage.page);
    await profilePage.goto();

    await expect(profilePage.page.locator("h1")).toHaveText("Your Profile");
    // the details are shown without a form until the user chooses to edit them
    await expect(profilePage.page.getByTestId("profile-name")).toHaveText(guestPage.user.name);
    await expect(profilePage.page.getByTestId("profile-email")).toHaveText("Not set");
    await expect(profilePage.page.locator("form[name=updateProfile]")).toHaveCount(0);

    await expect(profilePage.page.locator('[data-testid="user-verified"]')).not.toBeVisible();
    await expect(profilePage.page.locator('[data-testid="request-verify"]')).not.toBeVisible();

    // a guest has no password or authenticator to manage
    await expect(profilePage.tab("connections")).toBeVisible();
    await expect(profilePage.tab("security")).toHaveCount(0);

    await profilePage.edit();
    await expect(profilePage.page.locator("[name=yourName]")).toHaveValue(guestPage.user.name);
    await expect(profilePage.page.locator("[name=yourEmail]")).toHaveValue("");
  });

  test("Guest user cannot create API keys", { tag: "@guest" }, async ({ guestPage }) => {
    const profilePage = new ProfilePage(guestPage.page);
    await profilePage.goto("connections");

    await expect(profilePage.page.locator("h2").filter({ hasText: "API Keys" })).toBeVisible();
    await profilePage.page.locator('[data-testid="apikey-create"]').click();
    await profilePage.page.locator("[name=keyName]").fill("Create API Key Test");
    await profilePage.page.locator("[name=createApiKey] [type=submit]").click();

    await expect(profilePage.page.locator('[data-testid="notification-msg"]')).toContainText(
      "Only verified registered users can create API keys.",
    );
    await expect(profilePage.page.locator("[name=keyName]")).toBeVisible();
  });

  test("Registered user successfully loads", { tag: "@registered" }, async ({ registeredPage }) => {
    const profilePage = new ProfilePage(registeredPage.page);
    await profilePage.goto();

    await expect(profilePage.page.locator("h1")).toHaveText("Your Profile");
    await expect(profilePage.page.getByTestId("profile-name")).toHaveText(registeredPage.user.name);
    await expect(profilePage.page.getByTestId("profile-email")).toHaveText(
      registeredPage.user.email,
    );

    await expect(profilePage.page.locator('[data-testid="user-verified"]')).not.toBeVisible();
    await expect(profilePage.page.getByTestId("user-unverified")).toBeVisible();
    await expect(profilePage.page.locator('[data-testid="request-verify"]')).toBeVisible();

    // changing the password is on the security tab, which the address remembers
    await expect(profilePage.page.locator('[data-testid="toggle-updatepassword"]')).toHaveCount(0);
    await profilePage.tab("security").click();
    await expect(profilePage.page).toHaveURL(/\/profile\?tab=security$/);
    await expect(profilePage.page.locator('[data-testid="toggle-updatepassword"]')).toBeVisible();
    await expect(profilePage.page.getByTestId("mfa-setup")).toBeVisible();

    await profilePage.page.reload();
    await expect(profilePage.tab("security")).toHaveAttribute("aria-selected", "true");
    await expect(profilePage.page.locator('[data-testid="toggle-updatepassword"]')).toBeVisible();
  });

  test(
    "Registered non verified user cannot create API keys",
    { tag: "@registered" },
    async ({ registeredPage }) => {
      const profilePage = new ProfilePage(registeredPage.page);
      await profilePage.goto("connections");

      await expect(profilePage.page.locator("h2").filter({ hasText: "API Keys" })).toBeVisible();
      await profilePage.page.locator('[data-testid="apikey-create"]').click();
      await profilePage.page.locator("[name=keyName]").fill("Create API Key Test");
      await profilePage.page.locator("[name=createApiKey] [type=submit]").click();

      await expect(profilePage.page.locator('[data-testid="notification-msg"]')).toContainText(
        "Only verified registered users can create API keys.",
      );
      await expect(profilePage.page.locator("[name=keyName]")).toBeVisible();
    },
  );

  test(
    "Verified user should have verified status next to email field label",
    { tag: ["@registered", "@verified"] },
    async ({ verifiedPage }) => {
      const profilePage = new ProfilePage(verifiedPage.page);
      await profilePage.goto();

      await expect(profilePage.page.getByTestId("profile-email")).toHaveText(
        verifiedPage.user.email,
      );

      await expect(profilePage.page.locator('[data-testid="user-verified"]')).toBeVisible();
      await expect(profilePage.page.locator('[data-testid="request-verify"]')).not.toBeVisible();
    },
  );

  test(
    "Cancelling an edit leaves the profile as it was",
    { tag: "@guest" },
    async ({ guestPage }) => {
      const profilePage = new ProfilePage(guestPage.page);
      await profilePage.goto();

      const company = profilePage.page.getByTestId("profile-company");
      await expect(company).toBeVisible();
      const before = await company.textContent();

      await profilePage.edit();
      await profilePage.page.locator("[name=yourCompany]").fill("Not Saved Company");
      await profilePage.page.getByTestId("profile-edit-cancel").click();

      await expect(profilePage.page.locator("form[name=updateProfile]")).toHaveCount(0);
      await expect(company).toHaveText(before ?? "");
    },
  );

  test(
    "Change email is only offered while editing the profile",
    { tag: "@registered" },
    async ({ registeredPage }) => {
      const profilePage = new ProfilePage(registeredPage.page);
      await profilePage.goto();

      await expect(profilePage.details).toBeVisible();
      // verifying changes nothing, so it stays on hand
      await expect(profilePage.page.getByTestId("request-verify")).toBeVisible();
      await expect(profilePage.page.getByTestId("request-email-change")).toHaveCount(0);

      await profilePage.edit();
      await expect(profilePage.page.getByTestId("request-email-change")).toBeVisible();
    },
  );

  test(
    "A tab opens from the address, and an unknown one shows the profile",
    { tag: "@registered" },
    async ({ registeredPage }) => {
      const profilePage = new ProfilePage(registeredPage.page);

      await profilePage.goto("connections");
      await expect(profilePage.tab("connections")).toHaveAttribute("aria-selected", "true");
      await expect(profilePage.page.getByTestId("apikey-create")).toBeVisible();
      await expect(
        profilePage.page.getByRole("heading", { name: "Connections", exact: true }),
      ).toBeVisible();
      await expect(profilePage.details).toHaveCount(0);

      await profilePage.page.goto("/profile?tab=nonsense");
      await expect(profilePage.tab("profile")).toHaveAttribute("aria-selected", "true");
      await expect(profilePage.details).toBeVisible();
    },
  );

  test(
    "A guest asking for the security tab is shown the profile",
    { tag: "@guest" },
    async ({ guestPage }) => {
      const profilePage = new ProfilePage(guestPage.page);
      await profilePage.goto("security");

      await expect(profilePage.details).toBeVisible();
      await expect(profilePage.tab("profile")).toHaveAttribute("aria-selected", "true");
      await expect(profilePage.tab("security")).toHaveCount(0);
      await expect(profilePage.page.getByTestId("toggle-updatepassword")).toHaveCount(0);
    },
  );

  test(
    "Tabs can be chosen with the keyboard",
    { tag: "@registered" },
    async ({ registeredPage }) => {
      const profilePage = new ProfilePage(registeredPage.page);
      await profilePage.goto();
      await expect(profilePage.details).toBeVisible();

      const tabs = profilePage.page.getByRole("tab");
      await profilePage.tab("profile").focus();

      await profilePage.page.keyboard.press("ArrowRight");
      await expect(tabs.nth(1)).toHaveAttribute("aria-selected", "true");
      await expect(tabs.nth(1)).toBeFocused();

      await profilePage.page.keyboard.press("End");
      await expect(profilePage.tab("security")).toHaveAttribute("aria-selected", "true");
      await expect(profilePage.tab("security")).toBeFocused();
      await expect(profilePage.page).toHaveURL(/\/profile\?tab=security$/);

      await profilePage.page.keyboard.press("Home");
      await expect(profilePage.tab("profile")).toHaveAttribute("aria-selected", "true");
      await expect(profilePage.page).toHaveURL(/\/profile$/);
      await expect(profilePage.details).toBeVisible();
    },
  );

  test(
    "Notification choices are on their own tab, with the email ones when emails are on",
    { tag: "@registered" },
    async ({ registeredPage }) => {
      const profilePage = new ProfilePage(registeredPage.page);
      await profilePage.goto();
      await expect(profilePage.details).toBeVisible();

      // the email choices follow config.item_email_notifications and, for team digests, smtp.enabled
      const emailsOn = await profilePage.page.evaluate(
        () =>
          (window as any).appConfig?.ItemEmailNotifications === true ||
          (window as any).appConfig?.TeamDigests === true,
      );
      const emailChoices = profilePage.page.getByTestId("item-email-preferences");
      await expect(emailChoices).toHaveCount(0);

      await profilePage.tab("notifications").click();
      await expect(profilePage.page).toHaveURL(/\/profile\?tab=notifications$/);
      // check-in reminders show in the app too, so their choice is there without email
      await expect(profilePage.page.getByTestId("checkin-reminder-preference")).toBeVisible();
      await expect(emailChoices).toHaveCount(emailsOn ? 1 : 0);
    },
  );

  // API key tests share the verified user, who may hold only a few keys, so each uses a name of its own and removes
  // the keys it made
  test(
    "Verified user should display existing API keys",
    { tag: ["@registered", "@verified"] },
    async ({ verifiedPage }) => {
      const apiKeyName = uniqueName("Display API Keys Test");
      const profilePage = new ProfilePage(verifiedPage.page);
      const apk = await verifiedPage.createApikey(apiKeyName);

      try {
        await profilePage.goto("connections");

        await expect(profilePage.page.locator("h2").filter({ hasText: "API Keys" })).toBeVisible();

        await expect(
          profilePage.page.locator(`[data-apikeyid="${apk.id}"] [data-testid="apikey-name"]`),
        ).toHaveText(apk.name);
        await expect(
          profilePage.page.locator(`[data-apikeyid="${apk.id}"] [data-testid="apikey-prefix"]`),
        ).toHaveText(apk.prefix);
        await expect(
          profilePage.page.locator(`[data-apikeyid="${apk.id}"] [data-testid="apikey-active"]`),
        ).toHaveAttribute("data-active", "true");
      } finally {
        await verifiedPage.deleteApikeysNamed(apiKeyName);
      }
    },
  );

  test(
    "Verified user can create API keys",
    { tag: ["@registered", "@verified"] },
    async ({ verifiedPage }) => {
      const apiKeyName = uniqueName("Create API Key Test");
      const profilePage = new ProfilePage(verifiedPage.page);

      try {
        await profilePage.goto("connections");

        await expect(profilePage.page.locator("h2").filter({ hasText: "API Keys" })).toBeVisible();
        await profilePage.page.locator('[data-testid="apikey-create"]').click();
        await profilePage.page.locator("[name=keyName]").fill(apiKeyName);
        await profilePage.page.locator("[name=createApiKey] [type=submit]").click();

        await expect(profilePage.page.locator('[id="apiKey"]')).toBeVisible();
        await profilePage.page.locator('[data-testid="apikey-close"]').click();

        await expect(
          profilePage.page.getByTestId("apikey-name").filter({ hasText: apiKeyName }),
        ).toBeVisible();
      } finally {
        await verifiedPage.deleteApikeysNamed(apiKeyName);
      }
    },
  );

  test(
    "Verified User can toggle api key active status",
    { tag: ["@registered", "@verified"] },
    async ({ verifiedPage }) => {
      const apiKeyName = uniqueName("Toggle API Key Active Test");
      const profilePage = new ProfilePage(verifiedPage.page);
      const apk = await verifiedPage.createApikey(apiKeyName);

      try {
        await profilePage.goto("connections");

        await expect(profilePage.page.locator("h2").filter({ hasText: "API Keys" })).toBeVisible();

        await expect(
          profilePage.page.locator(`[data-apikeyid="${apk.id}"] [data-testid="apikey-active"]`),
        ).toHaveAttribute("data-active", "true");

        await profilePage.page
          .locator(`[data-apikeyid="${apk.id}"] [data-testid="apikey-activetoggle"]`)
          .click();

        await expect(
          profilePage.page.locator(`[data-apikeyid="${apk.id}"] [data-testid="apikey-active"]`),
        ).toHaveAttribute("data-active", "false");
      } finally {
        await verifiedPage.deleteApikeysNamed(apiKeyName);
      }
    },
  );

  test(
    "Verified User can delete api key",
    { tag: ["@registered", "@verified"] },
    async ({ verifiedPage }) => {
      const apiKeyName = uniqueName("Delete API Key Test");
      const profilePage = new ProfilePage(verifiedPage.page);
      const apk = await verifiedPage.createApikey(apiKeyName);

      try {
        await profilePage.goto("connections");

        await expect(profilePage.page.locator("h2").filter({ hasText: "API Keys" })).toBeVisible();

        await expect(
          profilePage.page.locator(`[data-apikeyid="${apk.id}"] [data-testid="apikey-name"]`),
        ).toHaveText(apiKeyName);

        await profilePage.page
          .locator(`[data-apikeyid="${apk.id}"] [data-testid="apikey-delete"]`)
          .click();

        await expect(profilePage.page.locator(`[data-apikeyid="${apk.id}"]`)).toHaveCount(0);
      } finally {
        // only needed when the test fails before deleting it
        await verifiedPage.deleteApikeysNamed(apiKeyName);
      }
    },
  );

  test(
    "delete account confirmation cancel does not delete account",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const profilePage = new ProfilePage(registeredPage.page);
      await profilePage.goto();

      await expect(profilePage.page.locator("h1")).toHaveText("Your Profile");

      await profilePage.page.locator("button", { hasText: "Delete Account" }).click();
      await profilePage.page.locator("data-testid=confirm-cancel").click();

      await expect(profilePage.page.locator("h1")).toHaveText("Your Profile");
      await expect(profilePage.page.locator("data-testid=usernav-name")).toHaveText(
        registeredPage.user.name,
      );
    },
  );
});
