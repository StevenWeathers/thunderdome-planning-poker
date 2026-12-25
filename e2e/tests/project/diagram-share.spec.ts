import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Diagram public link", { tag: ["@project"] }, () => {
  test("shows a published diagram to anyone, until it is taken away", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `s${uniqueSuffix()}`;
    const user = await seeder.createUser(`DS ${run}`, `share-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Share Team ${run}`, user.id);
    // a subscription, for where the instance needs one
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SHR', $1, $2) RETURNING id`,
      [`Share ${run}`, team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.subscription (user_id, team_id, customer_id, subscription_id, expires, type)
      VALUES ($1, $2, $3, $3, NOW() + INTERVAL '1 day', 'team')`,
      [user.id, team.id, run],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const diagrams = `/api/projects/${rows[0].id}/diagrams`;
    const node = {
      id: "a",
      type: "rectangle",
      x: 0,
      y: 0,
      w: 160,
      h: 80,
      text: "Gateway",
      color: "default",
    };
    const made = await page.request.post(diagrams, {
      data: { name: "Request flow", data: { nodes: [node], edges: [] } },
    });
    const id = (await made.json()).data.id;
    await page.request.post(`${diagrams}/${id}/versions`, { data: { revision: 1 } });

    await page.goto(`/projects/${rows[0].id}/diagrams/${id}`);
    await page.getByTestId("diagram-actions").click();
    await page.getByTestId("diagram-share").click();
    await page.getByTestId("diagram-share-create").click();
    const link = await page.getByLabel("Link address").inputValue();

    const anyone = await (await browser.newContext()).newPage();
    await anyone.goto(link);
    await expect(anyone.locator("h1")).toContainText("Request flow");
    await expect(anyone.getByTestId("shared-diagram")).toContainText("Gateway");

    await page.getByTestId("diagram-share-stop").click();
    await expect(page.getByTestId("diagram-share-stop")).toHaveCount(0);
    await anyone.reload();
    await expect(anyone.getByTestId("shared-diagram-missing")).toBeVisible();
    await anyone.context().close();
  });
});
