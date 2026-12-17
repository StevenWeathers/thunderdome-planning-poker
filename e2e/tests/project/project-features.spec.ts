import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project features", { tag: ["@project"] }, () => {
  test("an admin hides traceability, incidents, services and dependencies, and brings them back", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `f${uniqueSuffix()}`;
    const admin = await seeder.createUser(`PFA ${run}`, `features-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const team = await seeder.createUserTeam(`Features ${run}`, admin.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('PFT', $1, $2) RETURNING id`,
      [`Features ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const navLink = (path: string) => page.locator(`a[href$="/projects/${projectId}/${path}"]`);

    await page.goto(`/projects/${projectId}`);
    for (const path of ["traceability", "incidents", "services", "dependencies"]) {
      await expect(navLink(path).first()).toBeVisible();
    }

    await page.goto(`/projects/${projectId}/settings`);
    const features = page.getByTestId("project-features");
    for (const name of ["Services", "Dependencies", "Incidents"]) {
      await features.getByRole("checkbox", { name, exact: true }).uncheck();
    }
    await page.getByTestId("project-features-save").click();
    await expect(page.getByText("Features saved.")).toBeVisible();

    await page.goto(`/projects/${projectId}`);
    for (const path of ["services", "dependencies", "incidents"]) {
      await expect(navLink(path)).toHaveCount(0);
    }
    await expect(navLink("traceability").first()).toBeVisible();

    // the page says it is hidden, and the API keeps working
    await page.goto(`/projects/${projectId}/incidents`);
    await expect(page.getByTestId("feature-off")).toBeVisible();
    const api = await page.request.get(`/api/projects/${projectId}/incident-services`);
    expect(api.status()).not.toBe(404);

    await page.goto(`/projects/${projectId}/settings`);
    await features.getByRole("checkbox", { name: "Services", exact: true }).check();
    await page.getByTestId("project-features-save").click();
    await expect(page.getByText("Features saved.")).toBeVisible();
    await page.goto(`/projects/${projectId}`);
    await expect(navLink("services").first()).toBeVisible();
  });
});
