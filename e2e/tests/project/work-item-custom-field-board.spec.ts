import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project board custom fields", { tag: ["@project"] }, () => {
  test("shows fields on the cards and has a row for each choice of a field", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `b${uniqueSuffix()}`;
    const admin = await seeder.createUser(
      `CF Board ${run}`,
      `custom-field-board-${run}@thunderdome.dev`,
    );
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const team = await seeder.createUserTeam(`CF Board Team ${run}`, admin.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id, last_item_number)
       VALUES ('CFB', $1, $2, 3) RETURNING id`,
      [`CF Board ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const field = async (name: string, type: string, options: string[], order: number) => {
      const res = await pool.query(
        `INSERT INTO thunderdome.item_custom_field (team_id, name, field_type, options, sort_order)
         VALUES ($1, $2, $3, $4::jsonb, $5) RETURNING id`,
        [team.id, name, type, JSON.stringify(options), order],
      );
      return res.rows[0].id as string;
    };
    const risk = await field("Risk", "select", ["Low", "High"], 0);
    const areas = await field("Areas", "multiselect", ["Web", "API"], 1);

    const item = (n: number, title: string, values: Record<string, unknown>) =>
      pool.query(
        `INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank, created_by, custom_fields)
         VALUES ($1, $2, $3,
           (SELECT id FROM thunderdome.item_type WHERE type_key = 'task' AND organization_id IS NULL),
           (SELECT id FROM thunderdome.item_status WHERE status_key = 'to-do' AND organization_id IS NULL),
           $4, $5, $6::jsonb)`,
        [projectId, `CFB-${n}`, title, `m${n}`, admin.id, JSON.stringify(values)],
      );
    await item(1, "Alpha card", { [risk]: "High", [areas]: ["Web", "API"] });
    await item(2, "Bravo card", { [risk]: "Low" });
    await item(3, "Charlie card", {});

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/projects/${projectId}/board?cardFields=${risk},${areas}`);
    await expect(page.getByTestId("board-card")).toHaveCount(3);
    await expect(page.getByTestId(`card-field-${risk}`).first()).toContainText("Risk: High");
    await expect(page.getByTestId(`card-field-${areas}`)).toContainText("Areas: Web, API");
    // a card with nothing to show has no field list
    await expect(page.getByTestId("card-fields")).toHaveCount(2);

    // the rows are the choices in the order the field lists them, then the cards without a value
    await page.getByLabel("Swimlanes").selectOption(`cf.${risk}`);
    await expect(page.getByTestId("board-lane")).toHaveCount(3);
    await expect(page.getByTestId("board-lane").nth(0)).toContainText("Low");
    await expect(page.getByTestId("board-lane").nth(1)).toContainText("High");
    await expect(page.getByTestId("board-lane").nth(2)).toContainText("No Risk");
    await expect(page).toHaveURL(new RegExp(`swimlane=cf[.]${risk}`));

    // a field that is gone leaves the plain board
    await page.goto(
      `/projects/${projectId}/board?swimlane=cf.00000000-0000-4000-8000-000000000000`,
    );
    await expect(page.getByTestId("board-card")).toHaveCount(3);
    await expect(page.getByTestId("board-lane")).toHaveCount(0);
  });
});
