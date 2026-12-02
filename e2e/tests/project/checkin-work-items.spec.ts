import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { TeamCheckinPage } from "@fixtures/pages/checkin-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Work items in check-ins", { tag: ["@project", "@checkin"] }, () => {
  test("a check-in names work items found by key or title, which the team sees", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const author = await seeder.createUser(`CI ${run}`, `checkin-a-${run}@thunderdome.dev`);
    const teammate = await seeder.createUser(`CT ${run}`, `checkin-b-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [author.id, teammate.id],
    ]);
    const team = await seeder.createUserTeam(`Check-in Team ${run}`, author.id);
    await seeder.addUserToTeam(teammate.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CKI', $1, $2) RETURNING id`,
      [`Check-ins ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(author.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Upgrade the database");
    await items.create("Fix the login page");

    const checkin = new TeamCheckinPage(page);
    await checkin.goto(team.id);
    await page.getByTestId("check-in").click();

    // typing finds by title or key, and the one clicked is named under that field
    const blockers = page.getByTestId("checkin-work-item-picker-blockers");
    await blockers.getByLabel("Work items").fill("database");
    await blockers.getByTestId("checkin-work-item-result").click();
    await expect(blockers.getByTestId("checkin-work-item-chosen")).toContainText("CKI-1");

    const today = page.getByTestId("checkin-work-item-picker-today");
    await today.getByLabel("Work items").fill("CKI-2");
    await today.getByLabel("Work items").press("Enter");
    await expect(today.getByTestId("checkin-work-item-chosen")).toContainText("Fix the login page");

    await page.getByTestId("save").click();

    // the check-in shows them with a link to the item
    const link = page
      .getByTestId("checkin-work-items-blockers")
      .getByTestId("checkin-work-item-link");
    await expect(link).toContainText("Upgrade the database");
    await expect(link).toHaveAttribute("href", new RegExp(`/projects/${rows[0].id}/items/`));

    // a teammate in the team sees the keys, and the titles as they can open the project
    const context = await browser.newContext();
    const other = await context.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(teammate.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await new TeamCheckinPage(other).goto(team.id);
    await expect(other.getByTestId("checkin-work-items-blockers")).toContainText("CKI-1");
    await context.close();
  });

  test("the API names, replaces and keeps work items, and refuses ones the person can't open", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const author = await seeder.createUser(`CA ${run}`, `checkin-api-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [author.id]);
    const team = await seeder.createUserTeam(`Check-in API Team ${run}`, author.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CKA', $1, $2) RETURNING id`,
      [`Check-in API ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(author.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("First item");
    const list = await page.request.get(`/api/projects/${rows[0].id}/items`);
    const itemId = (await list.json()).data[0].id;

    const made = await page.request.post(`/api/teams/${team.id}/checkins`, {
      data: {
        checkinDate: "2026-03-01",
        yesterday: "y",
        today: "t",
        blockers: "b",
        discuss: "",
        goalsMet: true,
        workItems: { yesterday: [itemId], today: [], blockers: [] },
      },
    });
    expect(made.status()).toBe(200);

    const read = async () =>
      (await (await page.request.get(`/api/teams/${team.id}/checkins?date=2026-03-01`)).json())
        .data[0];
    let checkinRead = await read();
    expect(checkinRead.workItems).toHaveLength(1);
    expect(checkinRead.workItems[0]).toMatchObject({
      field: "yesterday",
      item: { itemKey: "CKA-1" },
    });

    // left out when updating, the ones named stay
    const kept = await page.request.put(`/api/teams/${team.id}/checkins/${checkinRead.id}`, {
      data: { yesterday: "y2", today: "t", blockers: "b", discuss: "", goalsMet: true },
    });
    expect(kept.status()).toBe(200);
    expect((await read()).workItems).toHaveLength(1);

    // not an ID, or one that doesn't exist
    for (const bad of ["nope", "00000000-0000-0000-0000-000000000000"]) {
      const refused = await page.request.put(`/api/teams/${team.id}/checkins/${checkinRead.id}`, {
        data: {
          yesterday: "y3",
          today: "t",
          blockers: "b",
          discuss: "",
          goalsMet: true,
          workItems: { today: [bad] },
        },
      });
      expect(refused.status()).toBe(400);
    }
    checkinRead = await read();
    expect(checkinRead.yesterday).toContain("y2");
    expect(checkinRead.workItems).toHaveLength(1);

    // an empty set names none
    const cleared = await page.request.put(`/api/teams/${team.id}/checkins/${checkinRead.id}`, {
      data: {
        yesterday: "y4",
        today: "t",
        blockers: "b",
        discuss: "",
        goalsMet: true,
        workItems: { yesterday: [], today: [], blockers: [] },
      },
    });
    expect(cleared.status()).toBe(200);
    expect((await read()).workItems).toHaveLength(0);
  });
});
