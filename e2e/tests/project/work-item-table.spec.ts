import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

// copies of a test can start in the same millisecond, so the time alone is not unique
const uniqueRun = (prefix: string) => `${prefix}${uniqueSuffix()}`;

test.describe("Project work item table", { tag: ["@project"] }, () => {
  test("sorts the whole list across pages, groups it, and keeps the layout in a saved view", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = uniqueRun("t");
    const admin = await seeder.createUser(`TB ${run}`, `work-table-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const team = await seeder.createUserTeam(`Table Team ${run}`, admin.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id, last_item_number)
       VALUES ('TBL', $1, $2, 60) RETURNING id`,
      [`Table ${run}`, team.id],
    );
    const projectId = rows[0].id;
    // more than the 50 a page holds, ranked in the order of their titles
    await pool.query(
      `INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank, created_by)
       SELECT $1, 'TBL-' || n, 'Row ' || lpad(n::text, 2, '0'),
         (SELECT id FROM thunderdome.item_type WHERE type_key = 'task' AND organization_id IS NULL),
         (SELECT id FROM thunderdome.item_status WHERE status_key = 'to-do' AND organization_id IS NULL),
         'm' || lpad(n::text, 5, '0'), $2
       FROM generate_series(1, 60) AS n`,
      [projectId, admin.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await expect(items.rows).toHaveCount(50);
    await expect(items.rows.first()).toContainText("Row 01");

    await page.getByTestId("layout-table").click();
    await expect(page.getByTestId("item-table")).toBeVisible();
    await expect(page).toHaveURL(/layout=table/);

    // pressing a header sorts every item, not only those on the page
    await page.getByTestId("sort-title").click();
    await page.getByTestId("sort-title").click();
    await expect(page.getByRole("columnheader", { name: /Title/ })).toHaveAttribute(
      "aria-sort",
      "descending",
    );
    await expect(items.rows.first()).toContainText("Row 60");
    await expect(page).toHaveURL(/sort=title&order=desc/);

    await page.getByRole("button", { name: "Next" }).click();
    await expect(items.rows.first()).toContainText("Row 10");
    await expect(items.rows).toHaveCount(10);

    // a third press goes back to the rank
    await page.getByTestId("sort-title").click();
    await expect(items.rows.first()).toContainText("Row 01");
    await expect(page).not.toHaveURL(/sort=/);

    await page.getByTestId("table-columns").click();
    await page.getByTestId("table-column-priority").uncheck();
    await page.getByTestId("table-column-reporter").check();
    await page.getByTestId("table-columns-save").click();
    await expect(page.getByRole("columnheader", { name: /Reporter/ })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /Priority/ })).toHaveCount(0);

    await page.getByTestId("table-group-by").selectOption({ label: "Group by: Status" });
    await expect(page.getByTestId("item-group")).toHaveCount(1);
    await expect(page.getByTestId("item-group")).toContainText(/to.?do/i);
    await page.getByTestId("table-group-by").selectOption({ label: "No grouping" });
    await expect(page.getByTestId("item-group")).toHaveCount(0);

    await page.getByTestId("sort-title").click();
    await page.getByTestId("item-view-new").click();
    await page.getByTestId("item-view-name").fill("Titles table");
    await page.getByTestId("item-view-save").click();
    await expect(page.getByTestId("item-views-select")).toHaveValue(/.+/);

    // a fresh visit starts as the list, and the view brings the table back
    await items.goto(projectId);
    await expect(page.getByTestId("item-list")).toBeVisible();
    await page.getByTestId("item-views-select").selectOption({ label: "Titles table" });
    await expect(page.getByTestId("item-table")).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /Title/ })).toHaveAttribute(
      "aria-sort",
      "ascending",
    );
    await expect(page.getByRole("columnheader", { name: /Reporter/ })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: /Priority/ })).toHaveCount(0);

    await page.getByTestId("layout-list").click();
    await expect(page.getByTestId("item-list")).toBeVisible();
    await expect(page).not.toHaveURL(/layout=/);
  });
});
