import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project pitches", { tag: ["@project"] }, () => {
  test("shapes a pitch, which stays off the backlog until it is bet on, then withdraws the bet", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `p${uniqueSuffix()}`;
    const member = await seeder.createUser(`PI ${run}`, `pitches-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const team = await seeder.createUserTeam(`Pitch Team ${run}`, member.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('PIT', $1, $2) RETURNING id`,
      [`Pitches ${run}`, team.id],
    );
    const projectId = rows[0].id;
    // a project made in the app has pitches turned off until an admin turns them on
    await seeder.turnOffOptInFeatures(projectId);

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/projects/${projectId}/settings`);
    await page.locator("#settings-feature-pitches").check();
    await page.getByTestId("project-features-save").click();
    await expect(page.getByText("Features saved.")).toBeVisible();

    await page.goto(`/projects/${projectId}/pitches`);
    await page.getByTestId("pitch-create").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Title").fill("Faster checkout");
    await dialog.getByRole("textbox", { name: "Problem" }).fill("Checkout takes too long");
    await dialog.getByTestId("item-save").click();

    const row = page.getByTestId("pitches-shaping").getByTestId("pitch-row");
    await expect(row).toContainText("Faster checkout");

    await page.goto(`/projects/${projectId}/backlog`);
    await expect(page.getByTestId("sprint-create")).toBeVisible();
    await expect(page.getByText("Faster checkout")).toHaveCount(0);

    await page.goto(`/projects/${projectId}/pitches`);
    await row.getByRole("link").click();
    await expect(page.getByRole("heading", { name: "Problem" })).toBeVisible();
    await page.getByTestId("item-solution-edit").click();
    await page.getByRole("textbox", { name: "Solution" }).fill("Remember the card");
    await page.getByTestId("item-solution-save").click();
    await expect(page.getByTestId("item-solution")).toContainText("Remember the card");
    await page.getByLabel("Appetite").selectOption("small");
    await page.getByTestId("pitch-ready").click();
    await expect(page.getByTestId("pitch-state")).toHaveText("Ready");

    await page.goto(`/projects/${projectId}/pitches`);
    await expect(page.getByTestId("pitches-ready")).toContainText("Small batch");

    // betting on it puts it in the sprint, and so on the backlog
    await pool.query(
      "INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'Autumn')",
      [projectId],
    );
    await page.getByTestId("betting-link").click();
    await page.getByTestId("betting-bet").click();
    const sprint = page.getByTestId("betting-sprint");
    await expect(sprint.getByTestId("betting-bet-pitch")).toContainText("Faster checkout");
    await expect(sprint.getByTestId("betting-summary")).toContainText("small batches: 1");

    await page.goto(`/projects/${projectId}/backlog`);
    await expect(page.getByTestId("sprint-planned")).toContainText("Faster checkout");

    await page.goto(`/projects/${projectId}/pitches/betting`);
    await page.getByTestId("betting-withdraw").click();
    await expect(page.getByTestId("betting-ready-pitch")).toContainText("Faster checkout");
  });
});
