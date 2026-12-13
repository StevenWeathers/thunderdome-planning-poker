import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item custom field lists", { tag: ["@project"] }, () => {
  test("filters, sorts, groups and shows custom fields in the table", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const admin = await seeder.createUser(`CF ${run}`, `custom-field-lists-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const team = await seeder.createUserTeam(`CF Team ${run}`, admin.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id, last_item_number)
       VALUES ('CFL', $1, $2, 3) RETURNING id`,
      [`CF ${run}`, team.id],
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
    const area = await field("Area", "select", ["Backend", "Frontend"], 0);
    const points = await field("Points", "number", [], 1);

    const item = (n: number, title: string, values: Record<string, unknown>) =>
      pool.query(
        `INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank, created_by, custom_fields)
         VALUES ($1, $2, $3,
           (SELECT id FROM thunderdome.item_type WHERE type_key = 'task' AND organization_id IS NULL),
           (SELECT id FROM thunderdome.item_status WHERE status_key = 'to-do' AND organization_id IS NULL),
           $4, $5, $6::jsonb)`,
        [projectId, `CFL-${n}`, title, `m${n}`, admin.id, JSON.stringify(values)],
      );
    await item(1, "Alpha api", { [area]: "Backend", [points]: 8 });
    await item(2, "Bravo screen", { [area]: "Frontend", [points]: 2 });
    await item(3, "Charlie job", { [area]: "Backend", [points]: 5 });

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await page.goto(
      `/projects/${projectId}/items?layout=table&columns=key,title,cf.${area},cf.${points}`,
    );
    await expect(items.rows).toHaveCount(3);
    await expect(page.getByTestId(`item-field-${area}`).first()).toBeVisible();

    // the filter narrows the list through the address
    await page.getByTestId(`item-filter-field-${area}`).selectOption("Frontend");
    await expect(items.rows).toHaveCount(1);
    await expect(items.rows.first()).toContainText("Bravo screen");
    await expect(page).toHaveURL(new RegExp(`cf[.]${area}=Frontend`));
    await page.getByTestId("item-filters-clear").click();
    await expect(items.rows).toHaveCount(3);

    // numbers sort as numbers, not text
    await page.getByTestId(`sort-cf.${points}`).click();
    await expect(items.rows.first()).toContainText("Bravo screen");
    await page.getByTestId(`sort-cf.${points}`).click();
    await expect(items.rows.first()).toContainText("Alpha api");

    await page.getByTestId("table-group-by").selectOption(`cf.${area}`);
    await expect(page.getByTestId("item-group")).toHaveCount(2);

    // a stale reference is dropped instead of breaking the list
    await page.goto(
      `/projects/${projectId}/items?layout=table&cf.00000000-0000-0000-0000-000000000000=x`,
    );
    await expect(items.rows).toHaveCount(3);
  });
});
