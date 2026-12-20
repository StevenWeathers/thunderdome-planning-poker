import { expect, test } from "@fixtures/test-setup";
import type { Browser } from "@playwright/test";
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

  // someone else signed in at the same time, in their own browser context
  const signInAs = async (browser: Browser, email: string) => {
    const context = await browser.newContext();
    const page = await context.newPage();
    await signIn(page, email);

    return { context, page, projectPage: new ProjectPage(page) };
  };

  test("a department lists its projects, private ones only to its admins", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { run, org, admin, member } = await seedOrganization(testDatabase, "d");
    const department = await testDatabase.seeder.createDepartment(`Project Dept ${run}`, org.id);
    await testDatabase.seeder.addUserToDept(member.id, department.id);
    const departmentPath = `/organization/${org.id}/department/${department.id}`;
    const projectPage = new ProjectPage(page);
    await signIn(page, admin.email);

    await page.goto(departmentPath);
    await page.getByTestId("department-nav-item").filter({ hasText: "Projects" }).click();
    await expect(page.locator("h1")).toContainText(department.name);
    await projectPage.createFromOwnerList("HIDDEN", "Hidden work");
    await expect(projectPage.row("Hidden work")).toContainText("HIDDEN");
    await expect(projectPage.row("Hidden work").getByTestId("project-visibility")).toHaveText(
      "Private",
    );
    await projectPage.createFromOwnerList("OPEN", "Open work", { isPublic: true });
    await expect(projectPage.row("Open work").getByTestId("project-visibility")).toHaveText(
      "Public",
    );

    const other = await signInAs(browser, member.email);
    await other.page.goto(`${departmentPath}/projects`);
    await expect(other.projectPage.row("Open work")).toBeVisible();
    await expect(other.projectPage.row("Hidden work")).toHaveCount(0);
    await expect(other.projectPage.createButton).toHaveCount(0);
    // the favorite star is the only button, none that change the project
    await expect(other.projectPage.row("Open work").getByRole("button")).toHaveAccessibleName(
      "Add Open work to favorites",
    );
    await other.context.close();
  });

  test("a team lists its own projects and the ones it takes part in", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { run, org, admin, member } = await seedOrganization(testDatabase, "t");
    const department = await testDatabase.seeder.createDepartment(`Project Dept ${run}`, org.id);
    await testDatabase.seeder.addUserToDept(member.id, department.id);
    const team = await testDatabase.seeder.createOrgTeam(
      `Project Team ${run}`,
      null,
      department.id,
    );
    await testDatabase.seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await testDatabase.seeder.addUserToTeam(member.id, team.id);
    const { rows } = await testDatabase.pool.query(
      `INSERT INTO thunderdome.project (project_key, name, organization_id)
       VALUES ('SHARED', 'Shared work', $1) RETURNING id`,
      [org.id],
    );
    await testDatabase.pool.query(
      "INSERT INTO thunderdome.project_team (project_id, team_id) VALUES ($1, $2)",
      [rows[0].id, team.id],
    );
    const projectsPath = `/organization/${org.id}/department/${department.id}/team/${team.id}/projects`;
    const projectPage = new ProjectPage(page);
    await signIn(page, admin.email);

    await page.goto(projectsPath);
    await projectPage.createButton.click();
    // a team project is always open to its team, so there is no choice to make
    await expect(projectPage.keyField).toBeVisible();
    await expect(projectPage.publicCheckbox).toHaveCount(0);
    await projectPage.keyField.fill("OWN");
    await projectPage.nameField.fill("Own work");
    await projectPage.submitProjectButton.click();

    await expect(projectPage.row("Own work").getByRole("button", { name: "Edit" })).toBeVisible();
    await expect(projectPage.row("Own work").getByTestId("project-visibility")).toHaveCount(0);
    // the organization's project is changed through the organization
    await expect(projectPage.row("Shared work")).toBeVisible();
    await expect(projectPage.row("Shared work").getByRole("button")).toHaveAccessibleName(
      "Add Shared work to favorites",
    );

    const other = await signInAs(browser, member.email);
    await other.page.goto(projectsPath);
    await expect(other.projectPage.row("Own work")).toBeVisible();
    await expect(other.projectPage.row("Shared work")).toBeVisible();
    await expect(other.projectPage.createButton).toHaveCount(0);
    await expect(other.projectPage.row("Own work").getByRole("button")).toHaveAccessibleName(
      "Add Own work to favorites",
    );
    await other.context.close();
  });

  test("making a project public in its settings opens it to the organization", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { run, org, admin, member } = await seedOrganization(testDatabase, "v");
    const { rows } = await testDatabase.pool.query(
      `INSERT INTO thunderdome.project (project_key, name, organization_id)
       VALUES ('VIS', $1, $2) RETURNING id`,
      [`Visibility ${run}`, org.id],
    );
    const projectPage = new ProjectPage(page);
    await signIn(page, admin.email);
    const other = await signInAs(browser, member.email);
    await other.page.goto("/projects");
    await expect(other.page.getByText("You have no projects yet.")).toBeVisible();

    await page.goto(`/projects/${rows[0].id}/settings`);
    await expect(projectPage.publicCheckbox).not.toBeChecked();
    await projectPage.publicCheckboxLabel.click();
    const saved = page.waitForResponse((res) => res.request().method() === "PUT" && res.ok());
    await projectPage.submitProjectButton.click();
    await saved;
    await page.reload();
    await expect(projectPage.publicCheckbox).toBeChecked();

    await other.page.reload();
    await other.page.getByRole("link", { name: `Visibility ${run}` }).click();
    await expect(other.projectPage.title).toContainText(`Visibility ${run}`);
    await other.context.close();
  });

  test("a project admin adds and removes a team", async ({ page, browser, testDatabase }) => {
    const { run, org, admin, member } = await seedOrganization(testDatabase, "m");
    const team = await testDatabase.seeder.createOrgTeam(`Joining Team ${run}`, org.id);
    await testDatabase.seeder.addUserToTeam(member.id, team.id);
    const { rows } = await testDatabase.pool.query(
      `INSERT INTO thunderdome.project (project_key, name, organization_id)
       VALUES ('CREW', $1, $2) RETURNING id`,
      [`Crew ${run}`, org.id],
    );
    const projectPage = new ProjectPage(page);
    await signIn(page, admin.email);
    const other = await signInAs(browser, member.email);

    await projectPage.gotoUsers(rows[0].id);
    await expect(page.getByText("No teams have been added yet.")).toBeVisible();
    await projectPage.addTeam(team.name);
    await expect(projectPage.teamNames).toHaveText(team.name);

    await other.page.goto("/projects");
    await expect(other.page.getByRole("link", { name: `Crew ${run}` })).toBeVisible();

    await projectPage.removeTeam(team.name);
    await expect(projectPage.teamNames).toHaveCount(0);

    await other.page.reload();
    await expect(other.page.getByText("You have no projects yet.")).toBeVisible();
    await other.context.close();
  });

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

    await page.getByTestId("my-projects-link").click();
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
      "REGISTERED",
      true,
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
    await expect(page.getByText("You have been invited to join a project")).toBeVisible();

    // the header lists the invite until it's answered
    await expect(page.getByTestId("user-notifications-dot")).toBeVisible();
    await page.getByTestId("user-notifications").click();
    await expect(page.getByTestId("user-notification")).toContainText(`Invite ${run}`);
    await page.getByRole("checkbox", { name: "Select all" }).check();
    await page.getByRole("button", { name: "Mark read" }).click();
    await expect(page.getByTestId("user-notifications-dot")).toHaveCount(0);
    await page.getByRole("checkbox", { name: "Select all" }).check();
    await page.getByRole("button", { name: "Mark unread" }).click();
    await expect(page.getByTestId("user-notifications-dot")).toBeVisible();
    // opening it marks it read
    await page.getByTestId("user-notification").click();
    await expect(page.getByTestId("user-notifications-dot")).toHaveCount(0);

    // dismissing only hides the notification, the invite can still be accepted
    await page.getByTestId("user-notifications").click();
    await page.getByTestId("user-notification-dismiss").click();
    await expect(page.getByTestId("user-notification")).toHaveCount(0);
    await page.keyboard.press("Escape");

    await page.getByTestId("invite-accept").click();
    await expect(page.getByText("You have successfully joined the project")).toBeVisible();
    await page.getByTestId("user-notifications").click();
    await expect(page.getByTestId("user-notification")).toHaveCount(0);
    await page.keyboard.press("Escape");
    await page.getByRole("link", { name: "Continue" }).click();
    await expect(projectPage.title).toContainText(`Invite ${run}`);

    await projectPage.gotoUsers(projectId);
    await projectPage.leave();
    await expect(page).toHaveURL(/\/projects$/);
    await expect(page.getByText("You have no projects yet.")).toBeVisible();
  });
});
