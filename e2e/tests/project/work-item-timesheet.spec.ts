import * as fs from "fs";
import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project timesheet", { tag: ["@project"] }, () => {
  test("members' work is laid out by ticket and day, for one member or all, and exported", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${uniqueSuffix()}`;
    const sam = await seeder.createUser(`Sam ${run}`, `ts-sam-${run}@thunderdome.dev`);
    const alex = await seeder.createUser(`Alex ${run}`, `ts-alex-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [sam.id, alex.id],
    ]);
    const team = await seeder.createUserTeam(`Timesheet Team ${run}`, sam.id);
    await seeder.addUserToTeam(alex.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TSH', $1, $2) RETURNING id`,
      [`Timesheet ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(sam.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Login page");
    await items.create("Search");

    // Sam logs work in the dialog, and Alex's is in the database
    await items.openPage("Login page");
    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-log-work-action").click();
    await page.getByLabel("Time spent").fill("1h 30m");
    await page.getByTestId("item-save-worklog").click();
    await expect(page.getByTestId("item-worklog-total")).toHaveText("1h 30m");

    const item = await pool.query(
      `SELECT id FROM thunderdome.project_item WHERE project_id = $1 AND title = 'Search'`,
      [projectId],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_item_worklog (project_id, item_id, user_id, time_spent_minutes, started_at)
      VALUES ($1, $2, $3, 45, NOW())`,
      [projectId, item.rows[0].id, alex.id],
    );

    // the timesheet is in the project's menu, and shows this week
    await items.goto(projectId);
    await page.getByTestId("project-nav-item").filter({ hasText: "Timesheet" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toContainText("Timesheet");
    const members = page.getByTestId("timesheet-member");
    await expect(members).toHaveCount(2);
    await expect(page.getByTestId("timesheet-total")).toHaveText("Total: 2h 15m");

    const samSection = members.filter({ hasText: sam.name });
    await expect(samSection.getByTestId("timesheet-member-total")).toHaveText("Total: 1h 30m");
    await expect(samSection.getByTestId("timesheet-ticket")).toHaveCount(1);
    await expect(samSection.getByTestId("timesheet-ticket")).toContainText("Login page");
    const alexSection = members.filter({ hasText: alex.name });
    await expect(alexSection.getByTestId("timesheet-ticket")).toContainText("Search");
    // a column for each day of the week, beside the ticket and the total
    await expect(samSection.locator("thead th")).toHaveCount(1 + 7 + 1);

    // one member's time alone
    await page.getByLabel("Member").selectOption({ label: alex.name });
    await expect(members).toHaveCount(1);
    await expect(members.first()).toContainText(alex.name);
    await expect(page.getByTestId("timesheet-total")).toHaveText("Total: 45m");
    await page.getByLabel("Member").selectOption({ label: "All members" });
    await expect(members).toHaveCount(2);

    // a ticket opens its item
    await samSection.getByRole("link", { name: /Login page/ }).click();
    await expect(page.getByTestId("item-title")).toContainText("Login page");
    await page.goBack();

    // the week before has nothing
    await page.getByRole("button", { name: "Previous period" }).click();
    await expect(page.getByTestId("timesheet-empty")).toBeVisible();
    await expect(page.getByTestId("timesheet-export")).toBeDisabled();
    await page.getByTestId("timesheet-this-week").click();
    await expect(members).toHaveCount(2);

    // what is shown is exported, with the time in hours
    const download = page.waitForEvent("download");
    await page.getByTestId("timesheet-export").click();
    const file = await download;
    expect(file.suggestedFilename()).toMatch(
      /^timesheet-\d{4}-\d{2}-\d{2}-\d{4}-\d{2}-\d{2}\.csv$/,
    );
    const csv = fs.readFileSync((await file.path()) as string, "utf8");
    expect(csv).toContain("Member,Type,Ticket,Title,Date,Hours");
    expect(csv).toMatch(
      new RegExp(`${sam.name},Work item,TSH-\\d+,Login page,\\d{4}-\\d{2}-\\d{2},1\\.50`),
    );
    expect(csv).toMatch(
      new RegExp(`${alex.name},Work item,TSH-\\d+,Search,\\d{4}-\\d{2}-\\d{2},0\\.75`),
    );
  });
});
