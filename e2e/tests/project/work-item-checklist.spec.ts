import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item checklist", { tag: ["@project"] }, () => {
  test("steps are added, checked, moved and made a sub-item", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `k${uniqueSuffix()}`;
    const user = await seeder.createUser(`CL ${run}`, `checklist-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Checklist Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CHK', $1, $2) RETURNING id`,
      [`Checklist ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Has steps", { type: "Story" });
    await items.openPage("Has steps");

    const section = page.getByTestId("item-checklist");
    const entries = section.getByTestId("checklist-entry");
    const add = page.getByPlaceholder("Add an entry, or paste a list");
    for (const step of ["Write", "Review", "Ship"]) {
      await add.fill(step);
      await add.press("Enter");
      await expect(entries.filter({ hasText: step })).toHaveCount(1);
    }
    await expect(section.getByTestId("checklist-count")).toHaveText("0/3");

    await page.getByRole("checkbox", { name: "Mark Write as done" }).check();
    await expect(section.getByTestId("checklist-count")).toHaveText("1/3");

    await page.getByRole("button", { name: "Move Ship up" }).click();
    await expect(entries.nth(1)).toContainText("Ship");

    // the order and the check outlast the page
    await page.reload();
    await expect(section.getByTestId("checklist-count")).toHaveText("1/3");
    await expect(entries.nth(1)).toContainText("Ship");
    await expect(page.getByRole("checkbox", { name: "Mark Write as done" })).toBeChecked();

    await page.getByRole("button", { name: "Make Review a sub-item" }).click();
    await expect(entries).toHaveCount(2);
    await expect(page.getByText("Review").first()).toBeVisible();

    await page.getByRole("button", { name: "Remove Ship" }).click();
    await expect(entries).toHaveCount(1);
    await expect(section.getByTestId("checklist-count")).toHaveText("1/1");

    // the list shows the progress
    await items.goto(rows[0].id);
    await expect(items.row("Has steps").getByTestId("item-checklist-progress")).toContainText(
      "1/1",
    );
  });
});
