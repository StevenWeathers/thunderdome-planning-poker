import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project timeline", { tag: ["@project"] }, () => {
  test("shows the epics and releases that have dates, and links them to their pages", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${uniqueSuffix()}`;
    const user = await seeder.createUser(`TL ${run}`, `timeline-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Timeline Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TLN', $1, $2) RETURNING id`,
      [`Timeline ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await seeder.turnOffOptInFeatures(projectId);

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    // nothing has dates yet
    await page.goto(`/projects/${projectId}/timeline`);
    await expect(page.getByText("No epics, releases or sprints with dates yet.")).toBeVisible();
    await expect(page.getByTestId("timeline-epics-chart")).toHaveCount(0);

    // a standard item is not an epic, so it never shows even with dates
    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Accounts", { type: "Epic" });
    await items.create("Sign in");
    await pool.query(
      `UPDATE thunderdome.project_item SET start_date = '2030-02-01', end_date = '2030-04-30'
        WHERE project_id = $1`,
      [projectId],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
        VALUES ($1, 'Launch', '2030-03-01', '2030-05-31')`,
      [projectId],
    );

    await page.goto(`/projects/${projectId}/timeline`);
    const epics = page.getByTestId("timeline-epics-chart");
    await expect(epics).toBeVisible();
    await expect(epics.getByTestId("timeline-bar")).toHaveCount(1);
    await expect(epics.getByRole("link", { name: "TLN-1 Accounts", exact: true })).toBeVisible();
    await expect(epics.getByText("Sign in")).toHaveCount(0);

    const releases = page.getByTestId("timeline-releases-chart");
    await expect(releases.getByTestId("timeline-bar")).toHaveCount(1);
    await expect(releases.getByRole("link", { name: "Launch", exact: true })).toBeVisible();

    // the zoom changes the chart without losing what is shown
    await page.getByRole("combobox", { name: "Zoom" }).selectOption("quarters");
    await expect(epics.getByTestId("timeline-bar")).toHaveCount(1);
    await expect(releases.getByTestId("timeline-bar")).toHaveCount(1);

    // a release's name leads to its page
    await releases.getByRole("link", { name: "Launch", exact: true }).click();
    await expect(page).toHaveURL(new RegExp(`/projects/${projectId}/releases/`));
  });
});
