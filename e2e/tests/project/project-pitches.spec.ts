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

  test("shows a bet with its scopes, the time left and when it can be marked done", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `b${uniqueSuffix()}`;
    const member = await seeder.createUser(`BE ${run}`, `bet-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const team = await seeder.createUserTeam(`Bet Team ${run}`, member.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BET', $1, $2) RETURNING id`,
      [`Bets ${run}`, team.id],
    );
    const projectId = rows[0].id;
    const sprint = await pool.query(
      `INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'Autumn') RETURNING id`,
      [projectId],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    // the app's own API, as the signed in member
    const api = `/api/projects/${projectId}`;
    const options = (await (await page.request.get(`${api}/item-options`)).json()).data;
    const typeId = (key: string) => options.types.find((type: any) => type.key === key).id;
    const create = async (title: string, type: string, parentId = "") => {
      const made = await page.request.post(`${api}/items`, {
        data: { title, typeId: typeId(type), parentId },
      });
      expect(made.ok()).toBeTruthy();

      return (await made.json()).data.id as string;
    };
    const pitch = await create("Faster search", "pitch");
    const scope = await create("Index titles", "story", pitch);
    await create("Highlight matches", "story", pitch);
    await create("Choose a ranker", "sub-task", scope);
    const bet = await page.request.put(`${api}/item-sprint`, {
      data: { itemIds: [pitch], sprintId: sprint.rows[0].id },
    });
    expect(bet.ok()).toBeTruthy();

    await page.goto(`/projects/${projectId}/items/${pitch}`);
    await expect(page.getByTestId("bet-time-left")).toContainText("Not started");
    await expect(page.getByTestId("bet-task")).toContainText("Choose a ranker");
    await page
      .getByTestId("bet-scope")
      .filter({ hasText: "Highlight matches" })
      .getByLabel("Nice to have")
      .check();

    const done = options.statuses.find((status: any) => status.key === "done").id;
    const finished = await page.request.patch(`${api}/items/${scope}`, {
      data: { statusId: done },
    });
    expect(finished.ok()).toBeTruthy();
    await page.reload();
    await page.getByTestId("bet-mark-done").click();
    await expect(page.getByTestId("bet-done-offer")).toHaveCount(0);
  });

  test("drops an unfinished bet unless it is extended", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const member = await seeder.createUser(`CB ${run}`, `breaker-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const team = await seeder.createUserTeam(`Breaker Team ${run}`, member.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CB', $1, $2) RETURNING id`,
      [`Breaker ${run}`, team.id],
    );
    const projectId = rows[0].id;
    const sprint = async (name: string) =>
      (
        await pool.query(
          `INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, $2) RETURNING id`,
          [projectId, name],
        )
      ).rows[0].id as string;
    const now = await sprint("Now");
    await sprint("Later");

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const api = `/api/projects/${projectId}`;
    const options = (await (await page.request.get(`${api}/item-options`)).json()).data;
    const typeId = options.types.find((type: any) => type.key === "pitch").id;
    const bet = async (title: string) => {
      const made = await page.request.post(`${api}/items`, { data: { title, typeId } });
      const id = (await made.json()).data.id as string;
      const placed = await page.request.put(`${api}/item-sprint`, {
        data: { itemIds: [id], sprintId: now },
      });
      expect(placed.ok()).toBeTruthy();
    };
    await bet("Abandoned idea");
    await bet("Worth more time");
    const started = await page.request.post(`${api}/sprints/${now}/start`, {
      data: { startDate: "2027-03-01", endDate: "2027-04-09" },
    });
    expect(started.ok()).toBeTruthy();

    await page.goto(`/projects/${projectId}/backlog`);
    await page.getByTestId("sprint-complete").click();
    await expect(page.getByTestId("sprint-bet")).toHaveCount(2);
    await page
      .getByTestId("sprint-bet")
      .filter({ hasText: "Worth more time" })
      .getByRole("combobox")
      .selectOption({ label: "Extend into Later" });
    await page.getByTestId("sprint-complete-confirm").click();

    const later = page.getByRole("region", { name: "Later" });
    await expect(later).toContainText("Worth more time");
    await expect(later).not.toContainText("Abandoned idea");
  });
});
