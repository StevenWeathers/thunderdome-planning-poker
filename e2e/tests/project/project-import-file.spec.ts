import fs from "node:fs";
import path from "node:path";
import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectImportPage } from "@fixtures/pages/project-import-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

// imports from a file need no connection, only a project and who may import into it. CI runs without subscriptions.
test.describe("Importing a file into a project", { tag: ["@project"] }, () => {
  test("reads the issues of a CSV file, matches them and makes the work items", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${uniqueSuffix()}`;
    const user = await seeder.createUser(`CI ${run}`, `csv-import-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`CSV Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CSV', $1, $2) RETURNING id`,
      [`CSV ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const importing = new ProjectImportPage(page);
    await importing.goto(projectId);
    await importing.readFile("CSV file", {
      name: "issues.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(
        [
          "Key,Title,Type,Status,Priority,Story Points",
          "REF-1,Fix the login page,Bug,To Do,High,3",
          "REF-2,Add dark mode,Task,Done,Low,5",
        ].join("\n"),
      ),
    });

    // each kind, status and priority in the file is offered to match
    for (const select of [
      importing.typeSelect("Bug"),
      importing.typeSelect("Task"),
      importing.statusSelect("To Do"),
      importing.statusSelect("Done"),
      importing.prioritySelect("High"),
      importing.prioritySelect("Low"),
    ]) {
      await expect(select).toBeVisible();
    }

    await importing.run();
    await expect(importing.report).toContainText("The import is done");
    await expect(importing.report).toContainText("2 made");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await expect(items.rows).toHaveCount(2);
    await expect(items.row("Fix the login page")).toBeVisible();
    await expect(items.row("Add dark mode")).toBeVisible();

    // importing the same file again leaves what is there alone
    await importing.goto(projectId);
    await page.getByTestId("import-again").click();
    await importing.readFile("CSV file", {
      name: "issues.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(
        [
          "Key,Title,Type,Status,Priority,Story Points",
          "REF-1,Fix the login page,Bug,To Do,High,3",
          "REF-2,Add dark mode,Task,Done,Low,5",
          "REF-3,Brand new,Task,To Do,Low,1",
        ].join("\n"),
      ),
    });
    await importing.run();
    await expect(importing.report).toContainText("1 made, 2 skipped");
    await items.goto(projectId);
    await expect(items.rows).toHaveCount(3);
  });

  test("reads a Jira XML export", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${uniqueSuffix()}`;
    const user = await seeder.createUser(`CX ${run}`, `xml-import-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`XML Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('XML', $1, $2) RETURNING id`,
      [`XML ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const importing = new ProjectImportPage(page);
    await importing.goto(projectId);
    await importing.readFile("Jira XML file", {
      name: "tdjira.xml",
      mimeType: "text/xml",
      buffer: fs.readFileSync(path.resolve(__dirname, "../../fixtures/tdjira.xml")),
    });
    await importing.run();
    await expect(importing.report).toContainText("The import is done");
    await expect(importing.report).toContainText("1 made");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await expect(items.row("Just another ticket")).toBeVisible();
  });
});
