import { readFile } from "node:fs/promises";
import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project flow", { tag: ["@project"] }, () => {
  test("reports show a control chart and forecast, and a full column can be blocked", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `f${uniqueSuffix()}`;
    const user = await seeder.createUser(`FL ${run}`, `flow-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Flow Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FLW', $1, $2) RETURNING id`,
      [`Flow ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    for (let i = 1; i <= 6; i++) {
      await items.create(`Shipped ${i}`);
    }
    await items.create("Going", { status: "In progress" });
    await items.create("Waiting", { status: "To do" });

    // six items were started and finished, one a day with one that took far longer
    await pool.query(
      `WITH shipped AS (
        UPDATE thunderdome.project_item i SET created_at = NOW() - interval '60 days',
          status_id = (SELECT id FROM thunderdome.item_status WHERE status_key = 'done' AND organization_id IS NULL
            AND team_id IS NULL LIMIT 1)
        WHERE project_id = $1 AND title LIKE 'Shipped%'
        RETURNING id, substring(title from '[0-9]+')::int AS n
      )
      INSERT INTO thunderdome.project_item_history (item_id, field, old_value, new_value, created_at)
      SELECT id, 'status', '[{"category":"todo"}]'::jsonb, '[{"category":"in_progress"}]'::jsonb,
        NOW() - make_interval(days => CASE WHEN n = 4 THEN 50 ELSE 9 - n END) FROM shipped
      UNION ALL
      SELECT id, 'status', '[{"category":"in_progress"}]'::jsonb, '[{"category":"done"}]'::jsonb,
        NOW() - make_interval(days => 8 - n) FROM shipped`,
      [projectId],
    );

    await page.goto(`/projects/${projectId}/reports`);
    await expect(page.getByRole("img", { name: "Control chart" })).toBeVisible();
    await expect(page.getByTestId("control-average")).toBeVisible();
    await expect(page.getByTestId("forecast-items")).toHaveText("2 items to finish");
    await expect(page.getByTestId("forecast-85")).toContainText("85% confidence");
    await page.getByRole("radio", { name: "How many by a date?" }).check();
    await expect(page.getByTestId("forecast-85")).toContainText("At least");

    const download = page.waitForEvent("download");
    await page.getByTestId("cycle-export").click();
    const csv = await readFile(await (await download).path(), "utf8");
    expect(csv.trim().split("\r\n")).toHaveLength(7);
    expect(csv).toContain("FLW-1,Shipped 1,");

    // a limit of one only warns, until the board blocks a full column
    await items.gotoBoard(projectId);
    await page.getByTestId("board-limits-edit").click();
    await page.getByRole("dialog").getByLabel("In progress").fill("1");
    await page.getByTestId("board-limits-block").check();
    await page.getByTestId("board-limits-save").click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page.getByTestId("board-count-in_progress")).toHaveText("1/1");
    const status = page.getByRole("combobox", { name: "Status of FLW-8" });
    await status.selectOption({ label: "In progress" });
    await expect(page.getByText(/is full, at its limit of 1 card/)).toBeVisible();
    await expect(items.cards("in_progress")).toHaveCount(1);
    await expect(items.cards("todo").filter({ hasText: "Waiting" })).toBeVisible();
  });
});
