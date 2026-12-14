import { expect, test } from "@fixtures/test-setup";
import type { Page } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project intake forms", { tag: ["@project"] }, () => {
  const signIn = async (page: Page, email: string) => {
    const login = new LoginPage(page);
    await login.goto();
    await login.login(email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
  };

  test("a viewer sends a form, and the work item it makes is reported by them", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `f${uniqueSuffix()}`;
    const admin = await seeder.createUser(`FA ${run}`, `form-admin-${run}@thunderdome.dev`);
    const viewer = await seeder.createUser(`FV ${run}`, `form-viewer-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, viewer.id],
    ]);
    const team = await seeder.createUserTeam(`Form Team ${run}`, admin.id);
    await seeder.addUserToTeam(viewer.id, team.id, "VIEWER");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FRM', $1, $2) RETURNING id`,
      [`Forms ${run}`, team.id],
    );
    const projectId: string = rows[0].id;

    // an admin sets the form up
    await signIn(page, admin.email);
    await page.goto(`/projects/${projectId}/settings?settings=work-items`);
    await page.getByTestId("item-template-add").click();
    await page.getByTestId("template-name").fill("Report a bug");
    await page.getByTestId("template-type").selectOption({ label: "Task" });
    await page.getByTestId("template-prefix").fill("Bug: ");
    await page.getByTestId("template-is-form").check();
    await page.getByTestId("template-form-intro").fill("Tell us what broke");
    await page.getByTestId("template-field-storyPoints").check();
    await page.getByTestId("template-save").click();
    await expect(page.getByTestId("item-template-form-badge")).toBeVisible();

    // a viewer finds it on the project, and can't make work items any other way
    const context = await browser.newContext();
    const other = await context.newPage();
    await signIn(other, viewer.email);
    await other.goto(`/projects/${projectId}`);
    await other.getByTestId("item-form-entry").click();
    await expect(other.getByTestId("item-form-intro")).toHaveText("Tell us what broke");
    await expect(other.getByTestId("item-form-priority")).toHaveCount(0);

    const refused = await other.request.post(`/api/projects/${projectId}/items`, {
      data: { title: "Sneaky", typeId: "00000000-0000-4000-8000-000000000000" },
    });
    expect(refused.status()).toBe(403);

    await other.getByTestId("item-form-title").fill("Crash on start");
    await other.getByTestId("item-form-points").fill("5");
    await other.getByTestId("item-form-submit").click();
    await expect(other.getByTestId("item-form-sent")).toContainText("FRM-1");
    await other.getByTestId("item-form-another").click();
    await expect(other.getByTestId("item-form-title")).toHaveValue("");

    // the admin sees it, with the viewer as its reporter
    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await expect(items.row("Bug: Crash on start")).toBeVisible();
    await items.openPage("Bug: Crash on start");
    await expect(page.getByRole("combobox", { name: "Reporter" })).toHaveValue(viewer.name);
    await context.close();
  });

  test("a person may send only so many forms an hour", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `l${uniqueSuffix()}`;
    const user = await seeder.createUser(`FL ${run}`, `form-limit-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Limit Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('LIM', $1, $2) RETURNING id`,
      [`Limits ${run}`, team.id],
    );
    const projectId: string = rows[0].id;
    const type = await pool.query(
      `SELECT id FROM thunderdome.item_type WHERE team_id IS NULL AND organization_id IS NULL AND name = 'task'`,
    );
    const form = await pool.query(
      `INSERT INTO thunderdome.project_item_template (project_id, name, type_id, is_form)
       VALUES ($1, 'Ask', $2, true) RETURNING id`,
      [projectId, type.rows[0].id],
    );

    await signIn(page, user.email);
    const send = async () =>
      page.request.post(`/api/projects/${projectId}/item-forms/${form.rows[0].id}`, {
        data: { title: "Another" },
      });
    for (let sent = 0; sent < 20; sent++) {
      expect((await send()).status()).toBe(200);
    }
    expect((await send()).status()).toBe(429);
  });
});
