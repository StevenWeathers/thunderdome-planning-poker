import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item clone to another project", { tag: ["@project"] }, () => {
  test("an item is cloned into another project, leaving the original", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${uniqueSuffix()}`;
    const user = await seeder.createUser(`CP ${run}`, `clone-project-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Clone Project Team ${run}`, user.id);
    const project = async (key: string) => {
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ($1, $2, $3) RETURNING id`,
        [key, `${key} ${run}`, team.id],
      );

      return rows[0].id as string;
    };
    const sourceId = await project("CPS");
    const targetId = await project("CPT");

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(sourceId);
    await items.create("Shared rollout");
    await items.openPage("Shared rollout");

    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-clone-to").click();
    await page.getByTestId("item-move-target").selectOption(targetId);
    await page.getByTestId("item-move-submit").click();

    await expect(page).toHaveURL(new RegExp(targetId));
    await expect(page.getByText("CPT-1").first()).toBeVisible();

    await items.goto(sourceId);
    await expect(page.getByRole("link", { name: /^CPS-1\s+Shared rollout$/ })).toBeVisible();
  });
});
