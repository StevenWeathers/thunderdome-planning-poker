import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work items in Poker Planning", { tag: ["@project", "@poker"] }, () => {
  test("estimates chosen work items and imports more into the game", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `p${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const member = await seeder.createUser(`PM ${run}`, `poker-items-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Poker Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Poker Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('PKR', $1, $2) RETURNING id`,
      [`Poker ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    for (const title of ["Checkout", "Search", "Profile"]) {
      await items.create(title);
    }

    await page.getByRole("checkbox", { name: "Select PKR-1" }).check();
    await page.getByRole("checkbox", { name: "Select PKR-2" }).check();
    await page.getByTestId("game-from-items").click();
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByLabel("Game Name")).toHaveValue(`Poker ${run}`);
    await dialog.getByRole("button", { name: "Create Game" }).click();

    await expect(page).toHaveURL(/\/game\//);
    const names = page.getByTestId("plan-name");
    await expect(names).toHaveText([/Checkout/, /Search/]);

    // each story links back to its work item
    const link = await page.locator("a[href*='/items/']").first().getAttribute("href");
    const gamePage = page.url();
    await page.goto(link!);
    await expect(page.getByTestId("item-title")).toContainText("Checkout");
    await page.goto(gamePage);

    // one more from within the game
    await page.getByRole("button", { name: "Import Stories" }).click();
    await page.getByTestId("import-from-work-items").click();
    const importer = page.getByRole("dialog");
    await importer.getByLabel("Project", { exact: true }).selectOption({ label: `Poker ${run}` });
    await importer.getByRole("checkbox", { name: /Profile/ }).check();
    await importer.getByTestId("import-work-items").click();
    await expect(names).toHaveText([/Checkout/, /Search/, /Profile/]);

    // the final points reach the work item
    await page.getByTestId("plan-activate").first().click();
    await page.locator('[data-testid="pointCard"][data-point="5"][data-locked="false"]').click();
    await page.locator('select[name="planPoints"]').selectOption("5");
    await page.getByTestId("voting-save").click();
    await expect(page.getByTestId("plans-pointed")).toContainText("(1)");

    await items.goto(projectId);
    await expect(items.row("Checkout")).toContainText("Story points: 5");
    await expect(items.row("Search")).not.toContainText("Story points");
    await items.open("Checkout");
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("history-change").first()).toContainText("Story points");

    // the backlog offers its items too, those without points chosen
    await page.goto(`/projects/${projectId}/backlog`);
    await page.getByTestId("backlog-game").click();
    await expect(dialog.getByTestId("item-picker").getByRole("checkbox")).toHaveCount(3);
    await expect(dialog.getByRole("checkbox", { name: /Checkout/ })).not.toBeChecked();
    await expect(dialog.getByRole("checkbox", { name: /Search/ })).toBeChecked();
  });
});
