import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { RetroPage } from "@fixtures/pages/retro-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Work items made from retros", { tag: ["@project"] }, () => {
  test("a retro action item gets a work item whose status shows in the retro", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const user = await seeder.createUser(`SW ${run}`, `session-work-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Session Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SWI', $1, $2) RETURNING id`,
      [`Session ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const created = await page.request.post(`/api/users/${user.id}/retros`, {
      data: { retroName: "Work item retro", maxVotes: 3, brainstormVisibility: "visible" },
    });
    const retro = (await created.json()).data;
    await pool.query(
      "INSERT INTO thunderdome.retro_action (retro_id, content) VALUES ($1, 'Write the runbook')",
      [retro.id],
    );
    await pool.query("UPDATE thunderdome.retro SET phase = 'action' WHERE id = $1", [retro.id]);

    const retroPage = new RetroPage(page);
    await retroPage.goto(retro.id);
    await retroPage.openActionItemEditor();

    const form = page.getByTestId("session-work-item-form");
    await form.getByTestId("session-work-item-new").click();
    await form.getByLabel("Project", { exact: true }).selectOption({ label: `Session ${run}` });
    await form.getByTestId("session-work-item-create").click();

    // the dialog and the retro itself show the item, which is the action item's text in the project
    await expect(form.getByTestId("session-work-item-link")).toHaveText("SWI-1");
    await expect(page.getByTestId("session-work-item-link")).toHaveCount(2);
    const item = await pool.query(
      "SELECT title, description FROM thunderdome.project_item WHERE project_id = $1",
      [rows[0].id],
    );
    expect(item.rows).toHaveLength(1);
    expect(item.rows[0].title).toBe("Write the runbook");
    expect(item.rows[0].description).toContain(`/retro/${retro.id}`);

    // it can't be made twice
    await expect(form.getByTestId("session-work-item-new")).toHaveCount(0);
    const again = await page.request.post(
      `/api/retros/${retro.id}/actions/${await actionId(pool, retro.id)}/work-item`,
      { data: { projectId: rows[0].id } },
    );
    expect(again.status()).toBe(409);

    // a change of status in the project shows when the retro is read again
    await pool.query(
      `UPDATE thunderdome.project_item SET status_id =
        (SELECT id FROM thunderdome.item_status WHERE category = 'done' AND organization_id IS NULL AND team_id IS NULL LIMIT 1)
        WHERE project_id = $1`,
      [rows[0].id],
    );
    await retroPage.goto(retro.id);
    await expect(page.getByTestId("session-work-item-status").first()).toContainText("Done");
  });
});

async function actionId(
  pool: { query: (sql: string, values: unknown[]) => Promise<any> },
  retroId: string,
) {
  const { rows } = await pool.query("SELECT id FROM thunderdome.retro_action WHERE retro_id = $1", [
    retroId,
  ]);
  return rows[0].id;
}
