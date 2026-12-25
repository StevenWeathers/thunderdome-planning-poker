import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Diagram templates", { tag: ["@project"] }, () => {
  test("starts from a built-in template, and keeps it as the project's", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${uniqueSuffix()}`;
    const user = await seeder.createUser(`DT ${run}`, `template-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Template Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TPL', $1, $2) RETURNING id`,
      [`Template ${run}`, team.id],
    );
    // a subscription, for where the instance needs one
    await pool.query(
      `INSERT INTO thunderdome.subscription (user_id, team_id, customer_id, subscription_id, expires, type)
      VALUES ($1, $2, $3, $3, NOW() + INTERVAL '1 day', 'team')`,
      [user.id, team.id, run],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const list = `/projects/${rows[0].id}/diagrams`;
    await page.goto(list);
    await page.getByTestId("diagram-templates-open").click();
    await page.getByRole("button", { name: "Web architecture" }).click();
    await expect(page.getByTestId("diagram-actions")).toBeVisible();

    await page.getByTestId("diagram-actions").click();
    await page.getByTestId("diagram-template-save").click();
    await page.getByTestId("diagram-save-template-name").fill("Our web stack");
    await page.getByTestId("diagram-save-template-submit").click();
    await expect(page.getByTestId("diagram-save-template")).toHaveCount(0);

    await page.goto(list);
    await page.getByTestId("diagram-templates-open").click();
    await page.getByRole("button", { name: "Our web stack" }).click();
    await expect(page.getByTestId("diagram-actions")).toBeVisible();
    await expect(page.getByTestId("diagram-name")).toHaveValue("Our web stack");

    await page.goto(list);
    await page.getByTestId("diagram-templates-open").click();
    await page.getByTestId("diagram-template-delete").click();
    await page.getByTestId("diagram-template-delete-confirm").click();
    await expect(page.getByTestId("diagram-templates-none")).toBeVisible();
  });
});
