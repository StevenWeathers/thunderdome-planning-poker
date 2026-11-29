import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectPage } from "@fixtures/pages/project-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project pages", { tag: ["@project"] }, () => {
  // a fresh organization with an admin and a member for each test, so they can run in parallel
  const seedOrganization = async ({ seeder, pool }, label: string) => {
    const run = `${label}${Date.now().toString().slice(-6)}`;
    const admin = await seeder.createUser(`PA ${run}`, `project-admin-${run}@thunderdome.dev`);
    const member = await seeder.createUser(`PM ${run}`, `project-member-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Project Org ${run}`, admin.id);
    await seeder.addUserToOrg(member.id, org.id);

    return { run, org, admin, member };
  };

  const signIn = async (page, email: string) => {
    const login = new LoginPage(page);
    await login.goto();
    await login.login(email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
  };

  test("an organization admin creates a project and changes its settings", async ({
    page,
    testDatabase,
  }) => {
    const { org, admin } = await seedOrganization(testDatabase, "s");
    const projectPage = new ProjectPage(page);
    await signIn(page, admin.email);

    await page.goto(`/organization/${org.id}/projects`);
    await projectPage.createFromOwnerList("APOLLO", "Apollo");
    await expect(page.getByTestId("project-name")).toHaveText("Apollo");
    await expect(page.getByTestId("project-visibility")).toHaveText("Private");

    await page.getByRole("link", { name: "View Project" }).click();
    await expect(projectPage.title).toContainText("Apollo");
    await expect(projectPage.owners).toContainText(org.name);

    await projectPage.settingsLink.click();
    await projectPage.nameField.fill("Apollo 11");
    await projectPage.descriptionField.fill("To the moon");
    await projectPage.submitProjectButton.click();

    await expect(projectPage.nameField).toHaveValue("Apollo 11");

    await page.getByTestId("project-nav-item").filter({ hasText: "Project" }).first().click();
    await expect(projectPage.title).toContainText("Apollo 11");
    await expect(projectPage.description).toHaveText("To the moon");

    await projectPage.settingsLink.click();
    await projectPage.deleteFromSettings();
    await expect(page).toHaveURL(/\/projects$/);
    await expect(page.getByText("You have no projects yet.")).toBeVisible();
  });

  test("a member finds a public project and adds a game they facilitate", async ({
    page,
    testDatabase,
  }) => {
    const { run, org, member } = await seedOrganization(testDatabase, "p");
    const { rows } = await testDatabase.pool.query(
      `INSERT INTO thunderdome.project (project_key, name, organization_id, is_public)
       VALUES ('PUB', $1, $2, TRUE) RETURNING id`,
      [`Public ${run}`, org.id],
    );
    const projectPage = new ProjectPage(page);
    await signIn(page, member.email);

    const game = await page.request.post(`/api/users/${member.id}/battles`, {
      data: { name: `Loose ${run}`, pointValuesAllowed: ["1"], pointAverageRounding: "ceil" },
    });
    expect(game.ok()).toBeTruthy();

    await page.getByTestId("nav-projects").click();
    await page.getByRole("link", { name: `Public ${run}` }).click();
    await expect(projectPage.title).toContainText(`Public ${run}`);
    await expect(projectPage.settingsLink).toHaveCount(0);

    await projectPage.addExistingGame(`Loose ${run}`);
    await expect(page.getByTestId("battle-name")).toHaveText(`Loose ${run}`);

    // access without being added means there is nothing to leave
    await projectPage.gotoUsers(rows[0].id);
    await expect(page.getByTestId("user-add")).toHaveCount(0);
    await expect(page.getByTestId("project-leave")).toHaveCount(0);
  });

  test("an invited outsider joins and then leaves", async ({ page, testDatabase }) => {
    const { run, org, admin } = await seedOrganization(testDatabase, "i");
    const guest = await testDatabase.seeder.createUser(
      `PG ${run}`,
      `project-guest-${run}@thunderdome.dev`,
    );
    const { rows } = await testDatabase.pool.query(
      `INSERT INTO thunderdome.project (project_key, name, organization_id)
       VALUES ('INV', $1, $2) RETURNING id`,
      [`Invite ${run}`, org.id],
    );
    const projectId = rows[0].id;
    const projectPage = new ProjectPage(page);

    await signIn(page, admin.email);
    await projectPage.gotoUsers(projectId);
    await projectPage.addUserByEmail(guest.email);
    await expect(page.getByTestId("invite-user-email")).toHaveText(guest.email);
    await expect(page.getByTestId("invite-resend")).toBeVisible();

    const invite = await testDatabase.pool.query(
      "SELECT invite_id FROM thunderdome.project_user_invite WHERE project_id = $1",
      [projectId],
    );

    // the guest follows the emailed link while signed out
    await page.context().clearCookies();
    await page.evaluate(() => localStorage.clear());
    await page.goto(`/invite/project/${invite.rows[0].invite_id}`);
    await page.waitForURL(/\/login\/project\//);
    await new LoginPage(page).login(guest.email, password);
    await expect(page.getByText("You have successfully joined the project")).toBeVisible();
    await page.getByRole("link", { name: "Continue" }).click();
    await expect(projectPage.title).toContainText(`Invite ${run}`);

    await projectPage.gotoUsers(projectId);
    await projectPage.leave();
    await expect(page).toHaveURL(/\/projects$/);
    await expect(page.getByText("You have no projects yet.")).toBeVisible();
  });
});
