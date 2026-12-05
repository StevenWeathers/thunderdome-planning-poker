import { expect, test, type TestDatabase } from "@fixtures/test-setup";
import type { Browser, Page } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { RegisterPage } from "@fixtures/pages/register-page";
import { ProfilePage } from "@fixtures/pages/profile-page";
import { totpCode } from "@fixtures/totp";

// users seeded by createUser have this password
const password = "kentRules!";

const signIn = async (page: Page, email: string, withPassword = password) => {
  const login = new LoginPage(page);
  await login.goto();
  await login.login(email, withPassword);
};

const expectSignedIn = async (page: Page) => {
  await expect(page.locator("h1")).toContainText("Welcome back");
};

/** signs in from a browser of its own, as from another device */
const signInElsewhere = async (browser: Browser, email: string, withPassword = password) => {
  const context = await browser.newContext();
  const page = await context.newPage();
  await signIn(page, email, withPassword);
  return { context, page };
};

const userExists = async (pool: TestDatabase["pool"], id: string) => {
  const { rows } = await pool.query("SELECT 1 FROM thunderdome.users WHERE id = $1", [id]);
  return rows.length > 0;
};

/** fills in the details a new user starts without, saves them, and checks they are shown and kept */
const updateDetails = async (page: Page) => {
  const company = "Test Update Company";
  const jobTitle = "Test Engineer";
  const profile = new ProfilePage(page);
  await profile.goto();
  await expect(page.getByTestId("profile-company")).toHaveText("Not set");
  await profile.edit();

  await expect(page.locator("[name=yourCompany]")).toHaveValue("");
  await page.locator("[name=yourCountry]").selectOption("US");
  await page.locator("[name=yourCompany]").fill(company);
  await page.locator("[name=yourJobTitle]").fill(jobTitle);
  await page.locator("[name=updateProfile] [type=submit]").click();

  // saving goes back to the details
  await expect(page.getByTestId("notification-msg")).toHaveText("Profile updated");
  await expect(page.locator("form[name=updateProfile]")).toHaveCount(0);
  await expect(page.getByTestId("profile-country")).toHaveAttribute("data-country", "US");
  await expect(page.getByTestId("profile-company")).toHaveText(company);
  await expect(page.getByTestId("profile-jobtitle")).toHaveText(jobTitle);

  // the change was saved, not only shown
  await page.reload();
  await expect(page.getByTestId("profile-company")).toHaveText(company);
  await expect(page.getByTestId("profile-jobtitle")).toHaveText(jobTitle);
};

/** deletes the signed in user's account from their profile, which signs them out */
const deleteAccount = async (page: Page) => {
  const profile = new ProfilePage(page);
  await profile.goto();
  await expect(page.getByTestId("usernav-name")).toBeVisible();

  await page.getByTestId("delete-account").click();
  await page.getByTestId("confirm-confirm").click();

  await expect(page).toHaveURL(/\/$/);
  await expect(page.getByTestId("usernav-name")).toHaveCount(0);
};

// These change the user's own account, so each test seeds a user of its own rather than sharing a signed in one.
test.describe("Profile account settings", { tag: ["@user"] }, () => {
  let person: { id: string; name: string; email: string };

  test.beforeEach(async ({ page, testDatabase }) => {
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    person = await testDatabase.seeder.createUser(
      `Profile ${run}`,
      testDatabase.seeder.generateEmail(`profile${run}`),
      "REGISTERED",
      true,
    );
    await signIn(page, person.email);
    await expectSignedIn(page);
  });

  test.afterEach(async ({ testDatabase }) => {
    await testDatabase.seeder.deleteUserByEmail(person.email);
  });

  test("a changed name and theme show across the app and are kept", async ({ page }) => {
    const newName = `${person.name} Renamed`;
    const profile = new ProfilePage(page);
    await profile.goto();
    await expect(profile.page.getByTestId("profile-name")).toHaveText(person.name);

    await profile.edit();
    await page.locator("[name=yourName]").fill(newName);
    await page.locator("[name=theme]").selectOption("dark");
    await page.locator("[name=updateProfile] [type=submit]").click();

    await expect(page.locator("form[name=updateProfile]")).toHaveCount(0);
    await expect(page.getByTestId("profile-name")).toHaveText(newName);
    await expect(page.getByTestId("profile-theme")).toHaveText("Dark");
    await expect(page.getByTestId("usernav-name")).toHaveText(newName);
    await expect(page.locator("html")).toHaveClass(/\bdark\b/);

    await page.reload();
    await expect(page.getByTestId("profile-name")).toHaveText(newName);
    await expect(page.getByTestId("profile-theme")).toHaveText("Dark");
  });

  test("the password is changed from the security tab", async ({ page, browser }) => {
    const newPassword = "Thor0dinson!New";
    const profile = new ProfilePage(page);
    await profile.goto("security");

    await page.getByTestId("toggle-updatepassword").click();
    const form = page.locator("form[name=updatePassword]");

    // the current password is asked for, and a wrong one changes nothing
    await form.locator("#currentPassword").fill("not-the-password");
    await form.locator("#yourPassword1").fill(newPassword);
    await form.locator("#yourPassword2").fill(newPassword);
    await form.getByRole("button", { name: "Update", exact: true }).click();
    await expect(
      page
        .getByTestId("notification-msg")
        .filter({ hasText: "Your current password is incorrect." }),
    ).toBeVisible();
    await expect(form).toBeVisible();

    await form.locator("#currentPassword").fill(password);
    await form.locator("#yourPassword1").fill(newPassword);
    await form.locator("#yourPassword2").fill(newPassword);
    await form.getByRole("button", { name: "Update", exact: true }).click();
    await expect(
      page.getByTestId("notification-msg").filter({ hasText: "Password updated." }),
    ).toBeVisible();
    await expect(form).toHaveCount(0);
    await expect(page.getByTestId("toggle-updatepassword")).toBeVisible();

    const elsewhere = await signInElsewhere(browser, person.email, newPassword);
    try {
      await expectSignedIn(elsewhere.page);
    } finally {
      await elsewhere.context.close();
    }
  });

  test("2FA is turned on, asked for at login, and turned off", async ({ page, browser }) => {
    const profile = new ProfilePage(page);
    await profile.goto("security");
    await expect(page.getByTestId("mfa-status")).toHaveText("Off");

    await page.getByTestId("mfa-setup").click();
    const setup = page.getByRole("dialog");
    const secretText = await setup.getByText(/Secret Key: /).textContent();
    const secret = (secretText ?? "").replace(/.*Secret Key:\s*/, "").trim();
    expect(secret).not.toBe("");

    await setup.getByLabel("Your password").fill(password);
    await setup.getByLabel("Authenticator Token").fill(totpCode(secret));
    await setup.getByRole("button", { name: "Confirm Token" }).click();

    await expect(
      page.getByTestId("notification-msg").filter({ hasText: "successfully enabled 2FA/MFA" }),
    ).toBeVisible();
    await expect(setup).toHaveCount(0);
    await expect(page.getByTestId("mfa-status")).toHaveText("On");
    await expect(page.getByTestId("mfa-remove")).toBeVisible();

    await page.reload();
    await expect(page.getByTestId("mfa-status")).toHaveText("On");

    // signing in now asks for a code as well as the password
    const elsewhere = await signInElsewhere(browser, person.email);
    try {
      const mfa = elsewhere.page.locator("form[name=authMfa]");
      await expect(mfa).toBeVisible();
      await mfa.getByLabel("Authenticator Token").fill(totpCode(secret));
      await mfa.getByRole("button", { name: "Login", exact: true }).click();
      await expectSignedIn(elsewhere.page);
    } finally {
      await elsewhere.context.close();
    }

    await page.getByTestId("mfa-remove").click();
    const remove = page.getByRole("dialog");
    await remove.getByLabel("Your password").fill(password);
    await remove.getByLabel("Authenticator Token").fill(totpCode(secret));
    await remove.getByRole("button", { name: "Remove", exact: true }).click();

    await expect(
      page.getByTestId("notification-msg").filter({ hasText: "2FA/MFA successfully removed" }),
    ).toBeVisible();
    await expect(page.getByTestId("mfa-status")).toHaveText("Off");
    await expect(page.getByTestId("mfa-setup")).toBeVisible();
  });

  test("Registered User can update profile", async ({ page }) => {
    await updateDetails(page);
  });

  test("Verified User can create no more than 5 API keys (default for config)", async ({
    page,
  }) => {
    for (let i = 1; i <= 5; i++) {
      const created = await page.request.post(`/api/users/${person.id}/apikeys`, {
        data: { name: `Max API Key Test ${i}` },
      });
      expect(created.ok()).toBeTruthy();
    }

    const profile = new ProfilePage(page);
    await profile.goto("connections");
    await expect(page.getByTestId("apikey")).toHaveCount(5);

    await page.getByTestId("apikey-create").click();
    await page.locator("[name=keyName]").fill("Max API Key Test 6");
    await page.locator("[name=createApiKey] [type=submit]").click();

    await expect(page.getByTestId("notification-msg")).toHaveText(
      "You have the max number of API keys allowed.",
    );
    await expect(page.locator('[id="apiKey"]')).toHaveCount(0);
    await expect(page.getByTestId("apikey-close")).toHaveCount(0);
    await expect(page.getByTestId("apikey")).toHaveCount(5);
  });

  test("Registered user can delete account", async ({ page, testDatabase }) => {
    await deleteAccount(page);
    expect(await userExists(testDatabase.pool, person.id)).toBe(false);
  });
});

test.describe("Guest profile", { tag: ["@user", "@guest"] }, () => {
  let guestId: string;

  test.beforeEach(async ({ page }) => {
    const name = `Guest ${Date.now().toString(36)}${Math.floor(Math.random() * 1000)}`;
    const register = new RegisterPage(page);
    await register.goto();
    await register.createGuestUser(name);
    await expect(page.locator("h1")).toHaveText(`Welcome back, ${name}`);
    guestId = (await (await page.request.get("/api/auth/user")).json()).data.id;
  });

  test.afterEach(async ({ testDatabase }) => {
    // a guest has no email to find them by
    await testDatabase.pool.query("DELETE FROM thunderdome.users WHERE id = $1", [guestId]);
  });

  test("Guest User can update profile", async ({ page }) => {
    await updateDetails(page);
  });

  test("Guest User can delete account", async ({ page, testDatabase }) => {
    await deleteAccount(page);
    expect(await userExists(testDatabase.pool, guestId)).toBe(false);
  });
});
