import crypto from "crypto";
import { Page } from "@playwright/test";
import { expect, test } from "@fixtures/user-sessions";
import { LoginPage } from "@fixtures/pages/login-page";
import { setupDB } from "@fixtures/db/setup";
import { ThunderdomeSeeder } from "@fixtures/db/seeder";

// organization SSO needs the server's own config.aes_hashkey, and is off on a server using the default one
async function orgSSOEnabled(page: Page) {
  await page.goto("/login");
  return page.evaluate(() => !!(window as any).appConfig?.OrgSSOEnabled);
}

test.describe("Organization SSO", { tag: "@organization" }, () => {
  test("an admin sets it up from the organization settings", async ({ registeredPage }) => {
    test.skip(
      !(await orgSSOEnabled(registeredPage.page)),
      "organization SSO is off on this server",
    );
    const org = await registeredPage.createOrg("E2E SSO ORGANIZATION");

    await registeredPage.page.goto(`/organization/${org.id}/settings`);

    const settings = registeredPage.page.getByTestId("org-sso-settings");
    await expect(settings).toBeVisible();
    await expect(settings.getByTestId("org-sso-redirect")).toHaveValue(
      new RegExp(`/oauth/org/${org.id}/callback$`),
    );

    // the server only calls identity providers over HTTPS
    await settings.getByTestId("org-sso-issuer").fill("http://idp.example.com");
    await settings.getByTestId("org-sso-client-id").fill("client");
    await settings.getByTestId("org-sso-client-secret").fill("secret");
    await settings.getByTestId("org-sso-save").click();
    await expect(
      registeredPage.page.getByText("The issuer URL must be an HTTPS identity provider", {
        exact: false,
      }),
    ).toBeVisible();
    await expect(settings.getByTestId("org-sso-test")).toHaveCount(0);
  });

  test(
    "only the organization's admins reach its SSO settings",
    { tag: "@api" },
    async ({ registeredPage, verifiedPage }) => {
      test.skip(
        !(await orgSSOEnabled(registeredPage.page)),
        "organization SSO is off on this server",
      );
      const org = await registeredPage.createOrg("E2E SSO PRIVATE ORGANIZATION");

      const own = await registeredPage.page.request.get(`/api/organizations/${org.id}/sso`);
      expect(own.status()).toBe(200);
      expect((await own.json()).data.config).toBeNull();

      const other = await verifiedPage.page.request.get(`/api/organizations/${org.id}/sso`);
      expect(other.status()).toBe(403);
    },
  );

  test.describe("when an organization requires it", () => {
    const pool = setupDB();
    const seeder = new ThunderdomeSeeder(pool);
    const domain = `sso-${crypto.randomBytes(4).toString("hex")}.e2e.test`;
    const email = `member@${domain}`;
    const linkedEmail = `linked@${domain}`;
    let orgId = "";

    test.beforeAll(async () => {
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.organization (name) VALUES ('E2E SSO REQUIRED') RETURNING id`,
      );
      orgId = rows[0].id;
      // an issuer nothing answers at, so signing in at it fails the way an outage would
      await pool.query(
        `INSERT INTO thunderdome.org_sso_config (organization_id, issuer_url, client_id, client_secret, secret_version,
            version, tested_version, tested_date, enabled, enforced)
          VALUES ($1, 'https://idp.e2e.invalid', 'client', 'unused', 1, 1, 1, NOW(), true, true)`,
        [orgId],
      );
      await pool.query(
        `INSERT INTO thunderdome.org_sso_domain (organization_id, domain, verification_token, verified_date)
          VALUES ($1, $2, 'token', NOW())`,
        [orgId, domain],
      );
      await seeder.createUser("E2E SSO Member", email, "REGISTERED", true);
      const { rows: linked } = await pool.query(
        `INSERT INTO thunderdome.users (name, email, type, verified) VALUES ('E2E SSO Linked', $1, 'REGISTERED', true)
          RETURNING id`,
        [linkedEmail],
      );
      await pool.query(
        `INSERT INTO thunderdome.auth_credential (user_id, email, password, verified)
          SELECT $1, $2, password, true FROM thunderdome.auth_credential WHERE email = $3`,
        [linked[0].id, linkedEmail, email],
      );
      await pool.query(
        `INSERT INTO thunderdome.auth_identity (user_id, provider, sub, email, verified, issuer)
          VALUES ($1, 'org:' || $2, 'linked-sub', $3, true, 'https://idp.e2e.invalid')`,
        [linked[0].id, orgId, linkedEmail],
      );
    });

    test.afterAll(async () => {
      await seeder.deleteUserByEmail(email);
      await seeder.deleteUserByEmail(linkedEmail);
      await pool.query(`DELETE FROM thunderdome.organization WHERE id = $1`, [orgId]);
      await pool.end();
    });

    test(
      "offers an unlinked member linking instead of a session",
      { tag: "@unauthenticated" },
      async ({ page }) => {
        test.skip(!(await orgSSOEnabled(page)), "organization SSO is off on this server");
        const loginPage = new LoginPage(page);
        await loginPage.goto();

        await loginPage.login(email, "kentRules!");

        await expect(page.getByTestId("org-sso-link-pass")).toBeVisible();
        await expect(page).toHaveURL(/\/login/);
        const cookies = await page.context().cookies();
        expect(cookies.find((c) => c.name === "thunderdome_sso_link_pass")?.httpOnly).toBe(true);

        await page.getByTestId("org-sso-link-pass-start").click();

        // the identity provider can't be reached, so linking can't start, and the pass is spent
        await expect(page.getByText("SSO sign in failed", { exact: false })).toBeVisible();
        const again = await page.request.post("/api/auth/sso/link-pass/start");
        expect(again.status()).toBe(400);
      },
    );

    test(
      "routes a linked member's password sign in to the SSO",
      { tag: "@unauthenticated" },
      async ({ page }) => {
        test.skip(!(await orgSSOEnabled(page)), "organization SSO is off on this server");
        const loginPage = new LoginPage(page);
        await loginPage.goto();

        await loginPage.login(linkedEmail, "kentRules!");

        await expect(page.getByTestId("org-sso-required")).toBeVisible();
        await expect(page.getByTestId("org-sso-email")).toHaveValue(linkedEmail);
        await expect(page).toHaveURL(/\/login/);

        await page.getByTestId("org-sso-continue").click();

        // the identity provider can't be reached, which comes back to the login page as a failed sign in
        await expect(page).toHaveURL(/\/login\?ssoError=failed/);
        await expect(page.getByTestId("org-sso-outcome")).toContainText("SSO sign in failed");
      },
    );

    test("discovers the SSO an email signs in with", { tag: "@api" }, async ({ page }) => {
      test.skip(!(await orgSSOEnabled(page)), "organization SSO is off on this server");

      const routed = await page.request.post("/api/auth/sso/discover", { data: { email } });
      expect(routed.ok()).toBeTruthy();
      expect((await routed.json()).data).toEqual({
        sso: true,
        required: true,
        loginUrl: `/oauth/org/${orgId}/login`,
      });

      const other = await page.request.post("/api/auth/sso/discover", {
        data: { email: "someone@elsewhere.e2e.test" },
      });
      expect((await other.json()).data.sso).toBe(false);
    });
  });
});
