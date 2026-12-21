import crypto from "crypto";
import { Page } from "@playwright/test";
import { expect, test } from "@fixtures/user-sessions";
import { setupDB } from "@fixtures/db/setup";

// SCIM is there where organization SSO is, which a server using the default config.aes_hashkey isn't
async function orgSSOEnabled(page: Page) {
  await page.goto("/login");
  return page.evaluate(() => !!(window as any).appConfig?.OrgSSOEnabled);
}

test.describe("SCIM provisioning", { tag: "@organization" }, () => {
  const pool = setupDB();
  const domain = `scim-${crypto.randomBytes(4).toString("hex")}.e2e.test`;
  const email = `new.hire@${domain}`;
  let orgId = "";

  test.afterAll(async () => {
    await pool.query(`DELETE FROM thunderdome.users WHERE email = $1`, [email]);
    await pool.query(`DELETE FROM thunderdome.organization WHERE id = $1`, [orgId]);
    await pool.end();
  });

  test("previews what the identity provider sends before applying it", async ({
    registeredPage,
    request,
  }) => {
    test.skip(
      !(await orgSSOEnabled(registeredPage.page)),
      "organization SSO is off on this server",
    );
    const { page } = registeredPage;
    const org = await registeredPage.createOrg("E2E SCIM ORGANIZATION");
    orgId = org.id;
    await pool.query(
      `INSERT INTO thunderdome.org_sso_config (organization_id, issuer_url, client_id, client_secret, secret_version,
          version, tested_version, tested_date, enabled)
        VALUES ($1, 'https://idp.e2e.invalid', 'client', 'unused', 1, 1, 1, NOW(), true)`,
      [orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.org_sso_domain (organization_id, domain, verification_token, verified_date)
        VALUES ($1, $2, 'token', NOW())`,
      [orgId, domain],
    );

    await page.goto(`/organization/${orgId}/settings`);
    const settings = page.getByTestId("org-scim-settings");
    await settings.getByTestId("org-scim-token-create").click();
    const token = await settings.getByTestId("org-scim-token").inputValue();
    expect(token).toMatch(/^tdscim_/);

    // the identity provider has no session, only the token
    const headers = { Authorization: `Bearer ${token}` };
    const created = await request.post("/api/scim/v2/Users", {
      headers,
      data: {
        schemas: ["urn:ietf:params:scim:schemas:core:2.0:User"],
        userName: email,
        externalId: "new-hire",
        name: { givenName: "New", familyName: "Hire" },
        emails: [{ value: email, primary: true }],
        active: true,
      },
    });
    expect(created.status()).toBe(201);
    const refused = await request.get("/api/scim/v2/Users", {
      headers: { Authorization: "Bearer tdscim_wrong" },
    });
    expect(refused.status()).toBe(401);

    await settings.getByTestId("org-scim-preview").click();
    await expect(settings.getByTestId("org-scim-actions")).toContainText(email);
    const members = () =>
      pool.query(
        `SELECT 1 FROM thunderdome.organization_user ou JOIN thunderdome.users u ON u.id = ou.user_id
          WHERE ou.organization_id = $1 AND u.email = $2`,
        [orgId, email],
      );
    expect((await members()).rowCount).toBe(0);

    await settings.getByTestId("org-scim-apply").click();
    await expect(settings.getByTestId("org-scim-log")).toContainText(email);
    expect((await members()).rowCount).toBe(1);
  });
});
