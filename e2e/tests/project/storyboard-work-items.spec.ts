import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Work items made from storyboards", { tag: ["@project"] }, () => {
  test("a storyboard story gets a work item, and others who can't open the project see only its key", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const owner = await seeder.createUser(`SB ${run}`, `session-board-${run}@thunderdome.dev`);
    const guest = await seeder.createUser(`SG ${run}`, `session-guest-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [owner.id, guest.id],
    ]);
    const team = await seeder.createUserTeam(`Board Team ${run}`, owner.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SBD', $1, $2) RETURNING id`,
      [`Board ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(owner.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const created = await page.request.post(`/api/users/${owner.id}/storyboards`, {
      data: { storyboardName: "Map", joinCode: "", facilitatorCode: "" },
    });
    const board = (await created.json()).data;
    const story = await pool.query(
      `INSERT INTO thunderdome.storyboard_story (storyboard_id, name, content)
      VALUES ($1, 'Sign in', '<p>As a user</p>') RETURNING id`,
      [board.id],
    );

    const made = await page.request.post(
      `/api/storyboards/${board.id}/stories/${story.rows[0].id}/work-item`,
      { data: { projectId: rows[0].id } },
    );
    expect(made.status()).toBe(200);
    expect((await made.json()).data.item.itemKey).toBe("SBD-1");

    const mine = await page.request.get(`/api/storyboards/${board.id}/work-items`);
    expect((await mine.json()).data[0].item.title).toBe("Sign in");

    // someone in the storyboard without access to the project only learns the key
    await pool.query(
      "INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id, active) VALUES ($1, $2, true)",
      [board.id, guest.id],
    );
    const context = await browser.newContext();
    const other = await context.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(guest.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    const theirs = await other.request.get(`/api/storyboards/${board.id}/work-items`);
    const [entry] = (await theirs.json()).data;
    expect(entry.item).toMatchObject({ itemKey: "SBD-1", restricted: true, title: "" });
    await context.close();
  });
});
