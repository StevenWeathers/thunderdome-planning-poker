import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Favorite projects", { tag: ["@project"] }, () => {
  test("a favorite comes first, and is only theirs", async ({ page, browser, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `f${uniqueSuffix()}`;
    const first = await seeder.createUser(`FA ${run}`, `fav-a-${run}@thunderdome.dev`);
    const second = await seeder.createUser(`FB ${run}`, `fav-b-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [first.id, second.id],
    ]);
    const team = await seeder.createUserTeam(`Fav Team ${run}`, first.id);
    await seeder.addUserToTeam(second.id, team.id);
    // alphabetical order would put Alpha first
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id)
       VALUES ('ALP', $1, $3), ('ZUL', $2, $3) RETURNING id, name`,
      [`Alpha ${run}`, `Zulu ${run}`, team.id],
    );
    const zulu = rows.find((r) => r.name.startsWith("Zulu"));

    const login = new LoginPage(page);
    await login.goto();
    await login.login(first.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/projects/${zulu.id}`);
    await page.getByRole("button", { name: `Add Zulu ${run} to favorites` }).click();
    await expect(
      page.getByRole("button", { name: `Remove Zulu ${run} from favorites` }),
    ).toHaveAttribute("aria-pressed", "true");

    // the star outlasts the page, and puts the project first
    await page.goto(`/team/${team.id}/projects`);
    const names = page.getByTestId("project-name");
    await expect(names.first()).toContainText(`Zulu ${run}`);
    await page.getByTestId("project-show-favorites").check();
    await expect(page.getByText(`Alpha ${run}`)).toHaveCount(0);
    await expect(page.getByText(`Zulu ${run}`).first()).toBeVisible();

    // another member of the team sees no star
    const context = await browser.newContext();
    const other = await context.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(second.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.goto(`/projects/${zulu.id}`);
    await expect(other.getByRole("button", { name: `Add Zulu ${run} to favorites` })).toBeVisible();
    await context.close();
  });
});
