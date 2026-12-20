import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// a single black pixel, a real image as the browser reads it before sending it
const pixel = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==",
  "base64",
);

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Organization, department and team wikis", { tag: ["@team"] }, () => {
  test("each has its own wiki, which viewers only read", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `ow${uniqueSuffix()}`;
    const signUp = async (name: string) => {
      const user = await seeder.createUser(`${name} ${run}`, `${name}-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      return user;
    };
    const author = await signUp("owiki");
    const viewer = await signUp("owikiviewer");
    const org = await seeder.createOrganization(`Wiki Org ${run}`, author.id);
    const department = await seeder.createDepartment(`Wiki Dept ${run}`, org.id);
    await seeder.addUserToDept(author.id, department.id, "ADMIN");
    const team = await seeder.createOrgTeam(`Wiki Team ${run}`, null, department.id);
    await seeder.addUserToTeam(author.id, team.id, "ADMIN");
    await seeder.addUserToOrg(viewer.id, org.id, "VIEWER");

    const login = new LoginPage(page);
    await login.goto();
    await login.login(author.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    const organizationPath = `/organization/${org.id}`;
    const departmentPath = `${organizationPath}/department/${department.id}`;
    const teamPath = `${departmentPath}/team/${team.id}`;

    // the organization's, from its sidebar
    await page.goto(organizationPath);
    await page.getByTestId("organization-nav-item").filter({ hasText: "Wiki" }).click();
    await expect(wiki.pages).toContainText("No pages yet.");
    await wiki.addPageButton.click();
    await wiki.write("Company handbook", "For everyone");
    const companyPage = page.url();

    // the department's, from its page, with none of the organization's pages
    await page.goto(departmentPath);
    await page.getByTestId("department-nav-item").filter({ hasText: "Wiki" }).click();
    await expect(wiki.pages).toContainText("No pages yet.");
    await wiki.addPageButton.click();
    await wiki.write("Department notes", "For the department");

    // the team's, with an image that is served to it
    await page.goto(teamPath);
    await page.getByTestId("team-nav-item").filter({ hasText: "Wiki" }).click();
    await expect(wiki.pages).toContainText("No pages yet.");
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Team runbook");
    await page.getByRole("button", { name: "Insert image" }).click();
    await page
      .getByLabel("Image file")
      .setInputFiles({ name: "pixel.png", mimeType: "image/png", buffer: pixel });
    await expect(page.getByRole("img", { name: "pixel" })).toHaveAttribute(
      "src",
      new RegExp(`/api/teams/${team.id}/wiki/files/`),
    );
    await wiki.saveButton.click();
    await expect(wiki.body.getByRole("img", { name: "pixel" })).toHaveJSProperty("naturalWidth", 1);

    // an organization viewer reads the organization's wiki, and isn't let into the team's
    await page.context().clearCookies();
    await page.evaluate(() => localStorage.clear());
    await login.goto();
    await login.login(viewer.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(companyPage);
    await expect(wiki.body).toContainText("For everyone");
    await expect(wiki.addPageButton).toHaveCount(0);
    await expect(wiki.editButton).toHaveCount(0);

    const refused = await page.request.get(`/api/teams/${team.id}/wiki/pages`);
    expect(refused.status()).toBe(403);
  });
});
