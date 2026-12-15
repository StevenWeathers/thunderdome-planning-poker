import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Service catalog", { tag: ["@project"] }, () => {
  test("an organization catalogs its services, what they depend on and what they are linked to", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `s${uniqueSuffix()}`;
    const admin = await seeder.createUser(`SCA ${run}`, `catalog-a-${run}@thunderdome.dev`);
    const member = await seeder.createUser(`SCM ${run}`, `catalog-m-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Catalog Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Payments ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')
        ON CONFLICT DO NOTHING`,
      [org.id, member.id],
    );
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SVC', $1, $2) RETURNING id`,
      [`Storefront ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const services = `/organization/${org.id}/services`;
    await page.goto(services);
    await expect(page.getByTestId("services-none")).toBeVisible();

    // the ledger has no owner, billing is owned by the team and depends on it
    await page.getByTestId("service-create").click();
    await page.getByRole("dialog").getByLabel("Service name").fill(`Ledger ${run}`);
    await page.getByTestId("service-save").click();
    await expect(page.getByRole("link", { name: `Ledger ${run}` })).toBeVisible();

    await page.getByTestId("service-create").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Service name").fill(`Billing ${run}`);
    await dialog.getByLabel("Lifecycle").selectOption("production");
    await dialog.getByLabel("Tier").selectOption("1");
    await dialog.getByLabel("Owning team").selectOption({ label: `Payments ${run}` });
    await dialog.getByLabel("Labels").fill("Edge, payments");
    await page.getByTestId("service-link-add").click();
    await dialog.getByLabel("Link name").fill("Code");
    await dialog.getByLabel("Link address").fill("https://example.com/billing");
    await dialog.getByRole("checkbox", { name: `Ledger ${run}` }).check();
    await page.getByTestId("service-save").click();
    await expect(page.getByRole("link", { name: `Billing ${run}` })).toBeVisible();

    // the filters find the one, and the one without an owner
    await page.getByTestId("services-filter-lifecycle").selectOption("production");
    await expect(page.getByTestId("service-row")).toHaveCount(1);
    await page.getByTestId("services-filter-lifecycle").selectOption("");
    await page.getByTestId("services-filter-unowned").check();
    await expect(page.getByTestId("service-row")).toHaveCount(1);
    await expect(page.getByTestId("service-row")).toContainText(`Ledger ${run}`);
    await page.getByTestId("services-filter-unowned").uncheck();
    await expect(page.getByTestId("service-row")).toHaveCount(2);

    // billing shows its links, its dependency and the graph, and the project is linked to it
    await page.getByRole("link", { name: `Billing ${run}` }).click();
    await expect(page.getByTestId("service-lifecycle")).toHaveText("Production");
    await expect(page.getByTestId("service-links")).toContainText("Code");
    await expect(page.getByTestId("service-graph")).toBeVisible();
    await expect(page.getByTestId("service-depends-on")).toContainText(`Ledger ${run}`);
    await page.getByTestId("service-related-add-projects").click();
    await page
      .getByTestId("service-related-picker")
      .getByLabel("Search what to link")
      .fill(`Storefront ${run}`);
    await page
      .getByTestId("service-related-picker")
      .getByRole("button", { name: "Search" })
      .click();
    await page.getByTestId("service-related-candidate").click();
    await expect(page.getByTestId("service-related-projects")).toContainText(`Storefront ${run}`);

    // the project lists the service it works on
    await page.goto(`/projects/${projectId}/services`);
    await expect(page.getByTestId("project-service-row")).toContainText(`Billing ${run}`);

    // a member reads the catalog but doesn't change it
    const otherContext = await browser.newContext();
    const other = await otherContext.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(member.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.goto(services);
    await expect(other.getByTestId("service-row")).toHaveCount(2);
    await expect(other.getByTestId("service-create")).toHaveCount(0);
    await expect(other.getByTestId("service-delete")).toHaveCount(0);
    await other.getByRole("link", { name: `Billing ${run}` }).click();
    await expect(other.getByTestId("service-graph")).toBeVisible();
    await expect(other.getByTestId("service-edit")).toHaveCount(0);
    await expect(other.getByTestId("service-related-add-projects")).toHaveCount(0);
    await otherContext.close();

    // the admin deletes one
    await page.goto(services);
    await page.getByRole("button", { name: `Delete Ledger ${run}` }).click();
    await page.getByRole("button", { name: "Delete", exact: true }).last().click();
    await expect(page.getByTestId("service-row")).toHaveCount(1);
  });
});
