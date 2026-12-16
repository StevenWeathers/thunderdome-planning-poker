import { readFile } from "node:fs/promises";
import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { ProjectTraceabilityPage } from "@fixtures/pages/project-traceability-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project requirements", { tag: ["@project"] }, () => {
  test("traces requirements to the work that satisfies them", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `q${uniqueSuffix()}`;
    const user = await seeder.createUser(`RQ ${run}`, `requirements-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const org = await seeder.createOrganization(`Requirements Org ${run}`, user.id);
    const team = await seeder.createOrgTeam(`Requirements Team ${run}`, org.id);
    await seeder.addUserToTeam(user.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WEB', $1, $2) RETURNING id`,
      [`Web ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Sign in", { type: "Requirement" });
    await items.create("Export data", { type: "Requirement" });
    await items.create("Login form", { type: "Story", status: "Done" });
    await items.create("Tidy the footer", { type: "Task" });

    // a requirement is numbered with its own prefix and starts as a draft
    await expect(items.row("Sign in")).toContainText("REQ-1");
    await expect(items.row("Sign in")).toContainText("Draft");
    await expect(items.row("Login form")).toContainText("WEB-3");

    // work satisfies a requirement
    await items.openPage("Login form");
    await page.getByTestId("item-add-link").click();
    await page.getByRole("combobox", { name: "Link type" }).selectOption({ label: "Satisfies" });
    await page.getByRole("combobox", { name: "Item to link" }).fill("REQ-1");
    await page.getByRole("option", { name: /REQ-1 Sign in/ }).click();
    await expect(page.getByTestId("item-links-satisfies").getByTestId("item-link")).toContainText(
      "REQ-1",
    );

    // a requirement can't satisfy another
    await page.getByTestId("item-add-link").click();
    await page.getByRole("combobox", { name: "Link type" }).selectOption({ label: "Verifies" });
    await page.getByRole("combobox", { name: "Item to link" }).fill("WEB-4");
    await page.getByRole("option", { name: /WEB-4 Tidy the footer/ }).click();
    await expect(page.getByText("can't be linked that way")).toBeVisible();

    const trace = new ProjectTraceabilityPage(page);
    await trace.goto(projectId);
    await expect(trace.stat("requirements")).toHaveText("2");
    await expect(trace.stat("with-work")).toHaveText("1");
    await expect(trace.stat("work-done")).toHaveText("1 (50%)");
    await expect(trace.rows).toHaveCount(2);
    await expect(trace.rows.first()).toContainText("REQ-1 Sign in");
    await expect(trace.rows.first().getByRole("link", { name: "WEB-3" })).toBeVisible();

    await trace.view("noWork");
    await expect(trace.rows).toHaveCount(1);
    await expect(trace.rows).toContainText("Export data");

    await trace.view("noRequirement");
    await expect(page.getByTestId("traceability-without-requirement")).toContainText(
      "Tidy the footer",
    );

    const download = page.waitForEvent("download");
    await trace.exportButton.click();
    const file = await (await download).path();
    const csv = await readFile(file, "utf8");
    expect(csv).toContain("REQ-1");
    expect(csv).toContain("WEB-3");
    expect(csv).toContain("noWork");
    expect(csv).toContain("noRequirement");
  });
});
