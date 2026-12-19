import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Views bulk edit", { tag: ["@project"] }, () => {
  test("changes items of several projects and lists what it could not", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `v${uniqueSuffix()}`;
    const member = await seeder.createUser(`VB ${run}`, `viewbulk-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Bulk Org ${run}`, member.id);

    // a team for each project, so the person's role can differ between them
    const projects: { id: string; teamId: string }[] = [];
    for (const [key, name] of [
      ["WEB", "Website"],
      ["OPS", "Operations"],
      ["DOC", "Handbook"],
    ]) {
      const team = await seeder.createOrgTeam(`${name} ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id, "ADMIN");
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ($1, $2, $3) RETURNING id`,
        [key, name, team.id],
      );
      projects.push({ id: rows[0].id, teamId: team.id });
    }
    const [web, ops, doc] = projects;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    for (const [project, title] of [
      [web, "Checkout page"],
      [ops, "Nightly backups"],
      [doc, "Onboarding guide"],
    ] as const) {
      await items.goto(project.id);
      await items.createButton.click();
      await items.dialog.getByLabel("Title").fill(title);
      await items.dialog.getByTestId("item-save").click();
      await items.dialog.waitFor({ state: "detached" });
    }
    // only able to read the third project from here on
    await pool.query(
      "UPDATE thunderdome.team_user SET role = 'VIEWER' WHERE team_id = $1 AND user_id = $2",
      [doc.teamId, member.id],
    );
    await pool.query(
      "UPDATE thunderdome.organization_user SET role = 'MEMBER' WHERE user_id = $1",
      [member.id],
    );

    await page.goto("/my-work");
    await page.getByTestId("query-view-select").selectOption({ label: "Reported by me" });
    const rows = page.getByTestId("query-view-row");
    await expect(rows).toHaveCount(3);

    await page.getByRole("checkbox", { name: "Select all" }).check();
    await page.getByTestId("query-view-bulk-edit").click();
    const dialog = page.getByRole("dialog", { name: "Edit selected" });
    await dialog.getByLabel("Status").selectOption({ label: "In progress" });
    await dialog.getByLabel("Priority").selectOption({ label: "High" });
    await dialog.getByTestId("bulk-apply").click();
    await dialog.waitFor({ state: "detached" });

    const report = page.getByTestId("query-view-bulk-failures");
    await expect(report).toContainText("2 of 3 work items changed");
    await expect(report).toContainText("Handbook: You can only read this project.");
    await expect(rows.filter({ hasText: "In progress" })).toHaveCount(2);
    await expect(rows.filter({ hasText: "Onboarding guide" })).not.toContainText("In progress");
  });
});
