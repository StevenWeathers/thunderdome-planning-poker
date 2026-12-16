import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Availability and time off", { tag: ["@project"] }, () => {
  test("working days, time off and holidays reduce sprint capacity", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `a${uniqueSuffix()}`;
    const adminName = `Admin ${run}`;
    const memberName = `Member ${run}`;
    const admin = await seeder.createUser(adminName, `avail-admin-${run}@thunderdome.dev`);
    const member = await seeder.createUser(memberName, `avail-member-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Availability Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Availability Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await seeder.addUserToTeam(member.id, team.id);
    const project = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('AVL', $1, $2) RETURNING id`,
      [`Availability ${run}`, team.id],
    );
    // two working weeks, Monday 4 January to Friday 15 January 2027
    const sprint = await pool.query(
      `INSERT INTO thunderdome.project_sprint (project_id, name, start_date, end_date)
       VALUES ($1, 'Sprint 1', '2027-01-04', '2027-01-15') RETURNING id`,
      [project.rows[0].id],
    );
    const availabilityPage = `/organization/${org.id}/team/${team.id}/availability`;
    const sprintPage = `/projects/${project.rows[0].id}/sprints/${sprint.rows[0].id}`;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(availabilityPage);
    const availability = page.getByTestId("team-availability");
    await expect(availability).toBeVisible();

    // the admin stops working Fridays and gives 80% of the time to planned work
    await page.getByTestId(`availability-day-${admin.id}-5`).click();
    await page.getByLabel(`Focus %: ${adminName}`, { exact: true }).fill("80");
    await page.getByTestId(`availability-save-${admin.id}`).click();
    await expect(page.getByTestId(`availability-day-${admin.id}-5`)).toHaveAttribute(
      "aria-pressed",
      "false",
    );

    // time off for the member, which an admin may record
    await page.locator("#time-off-person").selectOption(member.id);
    await page.getByTestId("time-off-start").fill("2027-01-11");
    await page.getByTestId("time-off-end").fill("2027-01-12");
    await page.getByTestId("time-off-add").click();
    const timeOff = page.getByTestId("time-off");
    await expect(timeOff).toContainText(memberName);
    await expect(timeOff).toContainText("Jan 11, 2027");

    // a holiday for the whole team
    await page.getByTestId("holiday-name").fill("Founders Day");
    await page.getByTestId("holiday-date").fill("2027-01-06");
    await page.getByTestId("holiday-add").click();
    await expect(page.getByTestId("holidays")).toContainText("Founders Day");

    // the sprint now plans on what is left of each person
    await page.goto(sprintPage);
    const capacity = page.getByTestId("sprint-capacity");
    await expect(capacity).toBeVisible();
    await expect(capacity.getByTestId("capacity-holidays")).toContainText("Founders Day");
    // Monday to Thursday twice is 8 days, less the holiday is 7, at 80% focus: 20 x 0.8 x 7/10
    await page.getByLabel(`Points: ${adminName}`, { exact: true }).fill("20");
    await page.getByTestId(`capacity-save-${admin.id}`).click();
    const adminAvailable = capacity.getByTestId(`capacity-available-${admin.id}`);
    await expect(adminAvailable).toContainText("11.2 pts / 0 h");
    await expect(adminAvailable).toContainText("7 of 10 days");

    // ten days, less the holiday and two days off is 7: 20 x 7/10
    await page.getByLabel(`Points: ${memberName}`, { exact: true }).fill("20");
    await page.getByTestId(`capacity-save-${member.id}`).click();
    const memberAvailable = capacity.getByTestId(`capacity-available-${member.id}`);
    await expect(memberAvailable).toContainText("14 pts / 0 h");
    await expect(memberAvailable).toContainText("7 of 10 days");

    // a member sees the dates of the team's time off, and changes only their own
    const memberContext = await browser.newContext();
    const memberPage = await memberContext.newPage();
    const memberLogin = new LoginPage(memberPage);
    await memberLogin.goto();
    await memberLogin.login(member.email, password);
    await expect(memberPage.locator("h1")).toContainText("Welcome back");

    await memberPage.goto(availabilityPage);
    await expect(memberPage.getByTestId("time-off")).toContainText(memberName);
    await expect(memberPage.getByTestId(`availability-save-${member.id}`)).toBeVisible();
    await expect(memberPage.getByTestId(`availability-save-${admin.id}`)).toHaveCount(0);
    await expect(memberPage.getByTestId("holiday-add")).toHaveCount(0);
    await expect(memberPage.locator('[data-testid^="time-off-remove-"]')).toHaveCount(1);
    await memberContext.close();
  });
});
