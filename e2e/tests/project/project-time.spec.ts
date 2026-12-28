import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

// a project of a team the user is in, with the default time categories a new project gets
async function seedProject(testDatabase, run: string) {
  const { seeder, pool } = testDatabase;
  const sam = await seeder.createUser(`Sam ${run}`, `time-sam-${run}@thunderdome.dev`);
  await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [sam.id]);
  const team = await seeder.createUserTeam(`Time Team ${run}`, sam.id);
  const project = await pool.query(
    `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TIM', $1, $2) RETURNING id`,
    [`Time ${run}`, team.id],
  );
  const projectId = project.rows[0].id;
  const categories = {};
  for (const [order, name] of ["Standup", "Planning", "Retrospective"].entries()) {
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project_time_category (project_id, name, sort_order)
       VALUES ($1, $2, $3) RETURNING id`,
      [projectId, name, order],
    );
    categories[name] = rows[0].id;
  }

  return { sam, team, projectId, categories };
}

async function signIn(page, user) {
  const login = new LoginPage(page);
  await login.goto();
  await login.login(user.email, password);
  await expect(page.locator("h1")).toContainText("Welcome back");
}

test.describe("Project time that isn't on a work item", { tag: ["@project"] }, () => {
  test("logs time against a category, and the timesheet shows it beside work item time", async ({
    page,
    testDatabase,
  }) => {
    const { pool } = testDatabase;
    const run = `pt${uniqueSuffix()}`;
    const { sam, projectId, categories } = await seedProject(testDatabase, run);
    await signIn(page, sam);
    // a work item with an hour logged on it, beside the category time
    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Login page");
    const item = await pool.query(
      "SELECT id FROM thunderdome.project_item WHERE project_id = $1 AND title = 'Login page'",
      [projectId],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_item_worklog (project_id, item_id, user_id, time_spent_minutes, started_at)
       VALUES ($1, $2, $3, 60, NOW())`,
      [projectId, item.rows[0].id, sam.id],
    );

    await page.goto(`/projects/${projectId}/time`);
    await expect(page.getByTestId("project-time-empty")).toBeVisible();

    await page.getByTestId("project-time-log").click();
    await page.getByLabel("Category").selectOption({ label: "Planning" });
    await page.getByLabel("Time spent").fill("45m");
    await page.getByTestId("project-time-save").click();

    const rows = page.getByTestId("project-time-row");
    await expect(rows).toHaveCount(1);
    await expect(rows.first().getByTestId("project-time-row-category")).toHaveText("Planning");
    await expect(rows.first().getByTestId("project-time-row-minutes")).toHaveText("45m");
    await expect(page.getByTestId("project-time-total")).toContainText("45m");

    const stored = await pool.query(
      `SELECT category_id, minutes, ceremony_id, source_type FROM thunderdome.project_time_entry
       WHERE project_id = $1`,
      [projectId],
    );
    expect(stored.rows).toEqual([
      {
        category_id: categories.Planning,
        minutes: 45,
        ceremony_id: null,
        source_type: null,
      },
    ]);

    // the timesheet has the work item and the category time apart, and adds them up
    await page.goto(`/projects/${projectId}/timesheet`);
    await expect(page.getByTestId("timesheet-total")).toHaveText("Total: 1h 45m");
    await expect(page.getByTestId("timesheet-ticket")).toContainText("Login page");
    await expect(page.getByText("Time not on a work item")).toBeVisible();
    await expect(page.getByTestId("timesheet-category")).toContainText("Planning");
    // an entry is named by its category and what it was
    await pool.query(
      "UPDATE thunderdome.project_time_entry SET description = 'Sprint goals' WHERE project_id = $1",
      [projectId],
    );
    await page.reload();
    await expect(page.getByTestId("timesheet-category")).toContainText("Planning - Sprint goals");
  });

  test("a scheduled ceremony is confirmed or skipped, and logs time only when confirmed", async ({
    page,
    testDatabase,
  }) => {
    const { pool } = testDatabase;
    const run = `pc${uniqueSuffix()}`;
    const { sam, projectId } = await seedProject(testDatabase, run);

    await signIn(page, sam);
    await page.goto(`/projects/${projectId}/settings?settings=time`);
    const ceremonies = page.getByTestId("project-ceremonies");
    await ceremonies.getByTestId("project-ceremony-add").click();
    await page.getByLabel("Title").fill("Daily standup");
    await page.getByLabel("Duration").fill("15m");
    await page.getByTestId("project-ceremony-save").click();
    await expect(ceremonies.getByTestId("project-ceremony-title")).toHaveText("Daily standup");
    await expect(ceremonies.getByTestId("project-ceremony-summary")).toContainText("09:00");

    // nothing is logged on its own, and it started today so nothing has finished yet. Moving it back makes
    // days to answer.
    await pool.query(
      "UPDATE thunderdome.project_ceremony SET start_date = CURRENT_DATE - 12 WHERE project_id = $1",
      [projectId],
    );
    const logged = () =>
      pool
        .query(
          "SELECT count(*)::int AS n FROM thunderdome.project_time_entry WHERE project_id = $1",
          [projectId],
        )
        .then((result) => result.rows[0].n);
    expect(await logged()).toBe(0);

    await page.goto(`/projects/${projectId}/time`);
    const pending = page.getByTestId("pending-ceremony");
    await expect(pending.first()).toBeVisible();
    const before = await pending.count();

    // confirming with the minutes adjusted logs one entry tied to the ceremony
    await pending.first().getByLabel("Time attended").fill("20m");
    await pending.first().getByTestId("pending-confirm").click();
    await expect(pending).toHaveCount(before - 1);
    await expect.poll(logged).toBe(1);
    const entry = await pool.query(
      "SELECT minutes, ceremony_id FROM thunderdome.project_time_entry WHERE project_id = $1",
      [projectId],
    );
    expect(entry.rows[0].minutes).toBe(20);
    expect(entry.rows[0].ceremony_id).not.toBeNull();

    // skipping logs nothing and doesn't come back
    await pending.first().getByTestId("pending-skip").click();
    await expect(pending).toHaveCount(before - 2);
    expect(await logged()).toBe(1);
    await page.reload();
    await expect(pending).toHaveCount(before - 2);
  });

  test("time suggested from a Planning Poker game is confirmed, and one dismissed stays gone", async ({
    page,
    testDatabase,
  }) => {
    const { pool } = testDatabase;
    const run = `ps${uniqueSuffix()}`;
    const { sam, projectId, categories } = await seedProject(testDatabase, run);
    // the time page lists this week, so a game never starts before Monday, whenever this runs
    const monday = new Date();
    monday.setHours(0, 0, 0, 0);
    monday.setDate(monday.getDate() - ((monday.getDay() + 6) % 7));
    const game = async (name: string, minutes: number) => {
      const start = Math.max(Date.now() - (minutes + 60) * 60_000, monday.getTime());
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.poker (owner_id, name, created_date, end_time)
         VALUES ($1, $2, $3, $4) RETURNING id`,
        [sam.id, name, new Date(start), new Date(start + minutes * 60_000)],
      );
      await pool.query(
        "INSERT INTO thunderdome.project_poker (poker_id, project_id) VALUES ($1, $2)",
        [rows[0].id, projectId],
      );
      await pool.query("INSERT INTO thunderdome.poker_user (poker_id, user_id) VALUES ($1, $2)", [
        rows[0].id,
        sam.id,
      ]);

      return rows[0].id;
    };
    const kept = await game(`Sprint planning ${run}`, 50);
    await game(`Backlog chat ${run}`, 20);

    await signIn(page, sam);
    await page.goto(`/projects/${projectId}/time`);
    const suggestions = page.getByTestId("time-suggestions");
    const planning = suggestions
      .getByTestId("time-suggestion")
      .filter({ hasText: `Sprint planning ${run}` });
    const chat = suggestions
      .getByTestId("time-suggestion")
      .filter({ hasText: `Backlog chat ${run}` });
    await expect(planning).toBeVisible();
    await expect(chat).toBeVisible();
    // the length of the game is suggested, to adjust before confirming
    await expect(planning.getByLabel("Time attended")).toHaveValue("50m");
    await expect(planning.getByLabel("Category")).toHaveValue(categories.Planning);
    expect(
      (
        await pool.query(
          "SELECT count(*)::int AS n FROM thunderdome.project_time_entry WHERE project_id = $1",
          [projectId],
        )
      ).rows[0].n,
    ).toBe(0);

    await planning.getByLabel("Time attended").fill("40m");
    await planning.getByTestId("suggestion-confirm").click();
    await expect(planning).toHaveCount(0);
    await expect(page.getByTestId("project-time-row")).toHaveCount(1);
    await expect(page.getByTestId("project-time-row-minutes")).toHaveText("40m");

    await chat.getByTestId("suggestion-dismiss").click();
    await expect(chat).toHaveCount(0);

    // neither returns, and only the confirmed one was logged, tied to its game
    await page.reload();
    await expect(page.getByTestId("project-time-row")).toHaveCount(1);
    await expect(page.getByTestId("time-suggestions")).toHaveCount(0);
    const stored = await pool.query(
      "SELECT minutes, source_type, source_id FROM thunderdome.project_time_entry WHERE project_id = $1",
      [projectId],
    );
    expect(stored.rows).toEqual([{ minutes: 40, source_type: "POKER", source_id: kept }]);
  });
});
