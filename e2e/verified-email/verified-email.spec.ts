import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { RegisterPage } from "@fixtures/pages/register-page";
import { setupDB } from "@fixtures/db/setup";
import { ThunderdomeSeeder } from "@fixtures/db/seeder";
import { uniqueSuffix } from "@fixtures/random";

// the password every seeded user has
const password = "kentRules!";

const pool = setupDB();
const seeder = new ThunderdomeSeeder(pool);
const created: string[] = [];

test.afterAll(async () => {
  for (const email of created) {
    await pool.query("DELETE FROM thunderdome.users WHERE email = $1", [email]);
  }
  await pool.end();
});

/** A password account that signed up after the setting was turned on, with its email not verified */
async function newUnverifiedUser(label: string) {
  const name = `E2EVerify ${label} ${uniqueSuffix()}`;
  const email = seeder.generateEmail(name);
  const user = await seeder.createUser(name, email, "REGISTERED", false);
  created.push(email);
  return user;
}

/** An account whose credentials came before the setting was turned on, which keeps signing in */
async function grandfatheredUser(label: string) {
  const user = await newUnverifiedUser(label);
  await pool.query(
    `UPDATE thunderdome.auth_credential SET created_date = NOW() - INTERVAL '30 days' WHERE user_id = $1`,
    [user.id],
  );
  return user;
}

async function verifyIdFor(userId: string): Promise<string> {
  const { rows } = await pool.query(
    "SELECT verify_id FROM thunderdome.user_verify WHERE user_id = $1 ORDER BY created_date DESC LIMIT 1",
    [userId],
  );
  return rows[0]?.verify_id;
}

async function isVerified(userId: string): Promise<boolean> {
  const { rows } = await pool.query("SELECT verified FROM thunderdome.users WHERE id = $1", [
    userId,
  ]);
  return rows[0].verified;
}

const signIn = (request: APIRequestContext, email: string, pass = password) =>
  request.post("/api/auth", { data: { email, password: pass } });

test.describe("Email verification required", () => {
  test("is on for this instance", async ({ request }) => {
    // fails here, with a clear name, when the server was started without the setting
    const user = await newUnverifiedUser("Probe");
    expect((await signIn(request, user.email)).status()).toBe(403);
  });

  test.describe("Sign in", () => {
    test("is refused for a new account that has not verified, and says why", async ({
      page,
      request,
    }) => {
      const user = await newUnverifiedUser("Refused");

      const refused = await signIn(request, user.email);
      expect(refused.status()).toBe(403);
      expect((await refused.json()).error).toBe("EMAIL_NOT_VERIFIED");

      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);

      await expect(page.getByTestId("email-not-verified")).toBeVisible();
      await expect(page.getByTestId("verify-resend-email")).toHaveValue(user.email);
      await expect(page).toHaveURL(/\/login/);
      expect((await page.request.get("/api/auth/user")).status()).toBe(401);
    });

    test("is still refused for the wrong password without saying the email is unverified", async ({
      request,
    }) => {
      const user = await newUnverifiedUser("WrongPass");

      const res = await signIn(request, user.email, "not the password");

      expect(res.status()).toBe(401);
      expect(JSON.stringify(await res.json())).not.toContain("EMAIL_NOT_VERIFIED");
    });

    test("works once the email is verified with the link", async ({ page, request }) => {
      const user = await newUnverifiedUser("LinkFlow");
      expect((await signIn(request, user.email)).status()).toBe(403);

      // the email can't be read here, so the link's id is stored as sending it would. Asking for emails is limited
      // for each address, and these tests share one.
      const { rows } = await pool.query(
        "INSERT INTO thunderdome.user_verify (user_id) VALUES ($1) RETURNING verify_id",
        [user.id],
      );
      const verifyId = rows[0].verify_id;

      await page.goto(`/verify-account/${verifyId}`);
      await expect(page.getByRole("alert")).toContainText("Account Verified");
      await expect(page.getByTestId("verified-login-link")).toBeVisible();
      expect(await isVerified(user.id)).toBe(true);

      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);
      await expect(page.locator("h1")).toContainText(`Welcome back, ${user.name}`);
      await expect(page.getByTestId("unverified-email-banner")).toHaveCount(0);
    });

    test("is allowed for a verified account without a banner", async ({ page }) => {
      const name = `E2EVerify Verified ${uniqueSuffix()}`;
      const email = seeder.generateEmail(name);
      await seeder.createUser(name, email, "REGISTERED", true);
      created.push(email);

      const login = new LoginPage(page);
      await login.goto();
      await login.login(email, password);

      await expect(page.locator("h1")).toContainText(`Welcome back, ${name}`);
      await expect(page.getByTestId("unverified-email-banner")).toHaveCount(0);
    });
  });

  test.describe("Existing accounts", () => {
    test("can still sign in and are asked to verify with a banner", async ({ page }) => {
      const user = await grandfatheredUser("Grandfathered");

      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);

      await expect(page.locator("h1")).toContainText(`Welcome back, ${user.name}`);
      await expect(page.getByTestId("unverified-email-banner")).toBeVisible();
    });

    test("the banner is on the dashboard and not on other pages", async ({ page }) => {
      const user = await grandfatheredUser("DashboardOnly");
      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);

      await expect(page.locator("h1")).toContainText(`Welcome back, ${user.name}`);
      await expect(page.getByTestId("unverified-email-banner")).toBeVisible();

      await page.goto("/profile");
      await expect(page.locator("h1").first()).toBeVisible();
      await expect(page.getByTestId("unverified-email-banner")).toHaveCount(0);
    });

    test("the banner asks for a new email, and goes away once they verify", async ({
      page,
      request,
    }) => {
      const user = await grandfatheredUser("Banner");
      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);
      await expect(page.getByTestId("unverified-email-banner")).toBeVisible();

      await page.getByTestId("unverified-email-resend").click();
      await expect.poll(() => verifyIdFor(user.id)).toBeTruthy();

      const verifyId = await verifyIdFor(user.id);
      const verify = await page.request.patch("/api/auth/verify", { data: { verifyId } });
      expect(verify.ok()).toBe(true);

      await page.reload();
      await expect(page.locator("h1")).toContainText(`Welcome back, ${user.name}`);
      await expect(page.getByTestId("unverified-email-banner")).toHaveCount(0);
    });
  });

  test.describe("Registration", () => {
    test("asks them to check their email and does not sign them in", async ({ page, request }) => {
      const suffix = uniqueSuffix();
      const name = `E2EVerify Register ${suffix}`;
      const email = `e2everify.register.${suffix}@thunderometest.com`;
      created.push(email);

      await page.goto("/register");
      await new RegisterPage(page).createRegisteredUser(
        name,
        email,
        "testreguserpassword",
        "testreguserpassword",
      );

      await expect(page.getByTestId("verify-email-sent")).toContainText(email);
      expect((await page.request.get("/api/auth/user")).status()).toBe(401);
      expect((await signIn(request, email, "testreguserpassword")).status()).toBe(403);

      const { rows } = await pool.query(
        "SELECT id, verified FROM thunderdome.users WHERE email = $1",
        [email],
      );
      expect(rows).toHaveLength(1);
      expect(rows[0].verified).toBe(false);
      await expect.poll(() => verifyIdFor(rows[0].id)).toBeTruthy();

      const verify = await request.patch("/api/auth/verify", {
        data: { verifyId: await verifyIdFor(rows[0].id) },
      });
      expect(verify.ok()).toBe(true);
      expect((await signIn(request, email, "testreguserpassword")).status()).toBe(200);
    });

    test("ends a guest session when the guest registers", async ({ page }) => {
      const suffix = uniqueSuffix();
      const email = `e2everify.guest.${suffix}@thunderometest.com`;
      created.push(email);
      const register = new RegisterPage(page);

      await page.goto("/register");
      await register.createGuestUser(`E2EVerify Guest ${suffix}`);
      await expect(page.locator("h1")).toContainText("Welcome back");
      expect((await page.request.get("/api/auth/user")).ok()).toBe(true);

      await register.goto();
      await register.createRegisteredUserFromGuest(
        email,
        "testreguserpassword",
        "testreguserpassword",
      );

      await expect(page.getByTestId("verify-email-sent")).toBeVisible();
      // the guest's session would otherwise be a way around verifying
      expect((await page.request.get("/api/auth/user")).status()).toBe(401);
    });
  });

  test.describe("Sending the email again", () => {
    test("answers the same for an account and one that does not exist", async ({ request }) => {
      const user = await newUnverifiedUser("Resend");

      const known = await request.post("/api/auth/verify/resend", { data: { email: user.email } });
      const unknown = await request.post("/api/auth/verify/resend", {
        data: { email: `nobody.${uniqueSuffix()}@thunderometest.com` },
      });

      expect(known.status()).toBe(200);
      expect(unknown.status()).toBe(known.status());
      expect(await unknown.text()).toBe(await known.text());
    });

    test("is limited to one email for an account every few minutes", async ({ request }) => {
      const user = await newUnverifiedUser("Throttle");

      for (let i = 0; i < 2; i++) {
        expect(
          (await request.post("/api/auth/verify/resend", { data: { email: user.email } })).status(),
        ).toBe(200);
      }

      await expect
        .poll(async () => {
          const { rows } = await pool.query(
            "SELECT COUNT(*)::int AS n FROM thunderdome.user_verify WHERE user_id = $1",
            [user.id],
          );
          return rows[0].n;
        })
        .toBe(1);
    });

    test("can be asked for from the sign in page", async ({ page }) => {
      const user = await newUnverifiedUser("Notice");
      const login = new LoginPage(page);
      await login.goto();
      await login.login(user.email, password);
      await expect(page.getByTestId("email-not-verified")).toBeVisible();

      await page.getByTestId("verify-resend").click();

      await expect.poll(() => verifyIdFor(user.id)).toBeTruthy();
    });

    test("does not email an account that is already verified", async ({ request }) => {
      const name = `E2EVerify Done ${uniqueSuffix()}`;
      const email = seeder.generateEmail(name);
      const user = await seeder.createUser(name, email, "REGISTERED", true);
      created.push(email);

      expect((await request.post("/api/auth/verify/resend", { data: { email } })).status()).toBe(
        200,
      );
      await new Promise((resolve) => setTimeout(resolve, 1000));

      expect(await verifyIdFor(user.id)).toBeUndefined();
    });
  });

  test.describe("Admin", () => {
    test("can mark an email as verified so the user can sign in", async ({ page, request }) => {
      const adminName = `E2EVerify Admin ${uniqueSuffix()}`;
      const adminEmail = seeder.generateEmail(adminName);
      await seeder.createUser(adminName, adminEmail, "ADMIN", true);
      created.push(adminEmail);
      const user = await newUnverifiedUser("AdminVerified");
      expect((await signIn(request, user.email)).status()).toBe(403);

      const login = new LoginPage(page);
      await login.goto();
      await login.login(adminEmail, password);
      await expect(page.locator("h1")).toContainText(`Welcome back, ${adminName}`);

      await page.goto(`/admin/users/${user.id}`);
      await page.getByTestId("admin-verify-email").click();
      await expect(page.getByTestId("admin-verify-email")).toHaveCount(0);

      expect(await isVerified(user.id)).toBe(true);
      expect((await signIn(request, user.email)).status()).toBe(200);
    });

    test("is refused for someone who is not an admin", async ({ page }) => {
      const memberName = `E2EVerify Member ${uniqueSuffix()}`;
      const memberEmail = seeder.generateEmail(memberName);
      await seeder.createUser(memberName, memberEmail, "REGISTERED", true);
      created.push(memberEmail);
      const target = await newUnverifiedUser("NotByMember");

      const login = new LoginPage(page);
      await login.goto();
      await login.login(memberEmail, password);
      await expect(page.locator("h1")).toContainText(`Welcome back, ${memberName}`);

      const res = await page.request.patch(`/api/admin/users/${target.id}/verify`);

      expect(res.status()).toBeGreaterThanOrEqual(401);
      expect(res.status()).toBeLessThan(500);
      expect(await isVerified(target.id)).toBe(false);
    });
  });
});
