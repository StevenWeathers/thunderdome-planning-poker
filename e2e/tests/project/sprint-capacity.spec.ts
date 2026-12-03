import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Sprint capacity", { tag: ["@project"] }, () => {
  test("admins set anyone's capacity, members only their own", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const adminName = `Admin ${run}`;
    const memberName = `Member ${run}`;
    const admin = await seeder.createUser(adminName, `cap-admin-${run}@thunderdome.dev`);
    const member = await seeder.createUser(memberName, `cap-member-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Capacity Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Capacity Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await seeder.addUserToTeam(member.id, team.id);
    const project = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CAP', $1, $2) RETURNING id`,
      [`Capacity ${run}`, team.id],
    );
    const projectId = project.rows[0].id;
    // two working weeks, so ten working days
    const sprint = await pool.query(
      `INSERT INTO thunderdome.project_sprint (project_id, name, start_date, end_date)
       VALUES ($1, 'Sprint 1', '2027-01-04', '2027-01-15') RETURNING id`,
      [projectId],
    );
    const sprintId = sprint.rows[0].id;
    const sprintPage = `/projects/${projectId}/sprints/${sprintId}`;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(sprintPage);
    const capacity = page.getByTestId("sprint-capacity");
    await expect(capacity).toBeVisible();
    await expect(capacity).toContainText("10 working days");
    await expect(capacity.getByTestId(`capacity-available-${admin.id}`)).toContainText("Not set");

    // two days off of ten leaves 16 of 20 points and 64 of 80 hours
    await page.getByLabel(`Points: ${adminName}`, { exact: true }).fill("20");
    await page.getByLabel(`Hours: ${adminName}`, { exact: true }).fill("80");
    await page.getByLabel(`Days off: ${adminName}`, { exact: true }).fill("2");
    await page.getByTestId(`capacity-save-${admin.id}`).click();
    await expect(capacity.getByTestId(`capacity-available-${admin.id}`)).toContainText(
      "16 pts / 64 h",
    );

    // an admin sets another member's
    await page.getByLabel(`Points: ${memberName}`, { exact: true }).fill("10");
    await page.getByLabel(`Hours: ${memberName}`, { exact: true }).fill("40");
    await page.getByLabel(`Allocation %: ${memberName}`, { exact: true }).fill("50");
    await page.getByTestId(`capacity-save-${member.id}`).click();
    await expect(capacity.getByTestId(`capacity-available-${member.id}`)).toContainText(
      "5 pts / 20 h",
    );
    const summary = capacity.getByTestId("capacity-summary");
    await expect(summary).toContainText("0 of 21 points planned");
    await expect(summary).toContainText("84 hours available");

    await page.reload();
    await expect(page.getByLabel(`Points: ${adminName}`, { exact: true })).toHaveValue("20");
    await expect(page.getByLabel(`Allocation %: ${memberName}`, { exact: true })).toHaveValue("50");

    // a member can change their own row and no one else's
    const memberContext = await browser.newContext();
    const memberPage = await memberContext.newPage();
    const memberLogin = new LoginPage(memberPage);
    await memberLogin.goto();
    await memberLogin.login(member.email, password);
    await expect(memberPage.locator("h1")).toContainText("Welcome back");

    await memberPage.goto(sprintPage);
    const memberCapacity = memberPage.getByTestId("sprint-capacity");
    await expect(memberCapacity).toContainText(adminName);
    await expect(memberPage.getByTestId(`capacity-save-${admin.id}`)).toHaveCount(0);
    await memberPage.getByLabel(`Days off: ${memberName}`, { exact: true }).fill("5");
    await memberPage.getByTestId(`capacity-save-${member.id}`).click();
    await expect(memberCapacity.getByTestId(`capacity-available-${member.id}`)).toContainText(
      "2.5 pts / 10 h",
    );

    // the server refuses what the page doesn't offer
    const refused = await memberPage.request.put(
      `/api/projects/${projectId}/sprints/${sprintId}/capacity/${admin.id}`,
      { data: { points: 99, allocationPercent: 100 } },
    );
    expect(refused.status()).toBe(403);
    await memberContext.close();

    // clearing takes a member back out of the total
    await page.reload();
    await page.getByTestId(`capacity-clear-${member.id}`).click();
    await expect(capacity.getByTestId(`capacity-available-${member.id}`)).toContainText("Not set");
    await expect(summary).toContainText("0 of 16 points planned");

    // a completed sprint's capacity is fixed
    await pool.query(
      `UPDATE thunderdome.project_sprint SET started_at = NOW(), completed_at = NOW() WHERE id = $1`,
      [sprintId],
    );
    await page.reload();
    await expect(capacity).toContainText(adminName);
    await expect(page.getByTestId(`capacity-save-${admin.id}`)).toHaveCount(0);
  });
});
