import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project board", { tag: ["@project"] }, () => {
  test("limits warn, swimlanes group cards and quick filters narrow them", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const user = await seeder.createUser(`BD ${run}`, `board-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Board Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BRD', $1, $2) RETURNING id`,
      [`Board ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Accounts", { type: "Epic" });
    await items.create("Sign in", { parent: "BRD-1 Accounts", assignee: user.name });
    await items.create("Sign out");
    await items.create("Reset password");
    await items.gotoBoard(rows[0].id);
    await expect(items.cards("todo")).toHaveCount(4);

    // a column over its limit is marked, and nothing stops a card being there
    await page.getByTestId("board-limits-edit").click();
    await page.getByRole("dialog").getByLabel("To do").fill("0");
    await expect(page.getByTestId("board-limits-save")).toBeDisabled();
    await page.getByRole("dialog").getByLabel("To do").fill("3");
    await page.getByTestId("board-limits-save").click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page.getByTestId("board-count-todo")).toHaveText("4/3");
    await expect(page.getByTestId("board-count-todo")).toHaveAttribute("data-limit-state", "over");
    await page.reload();
    await expect(page.getByTestId("board-count-todo")).toHaveText("4/3");

    // the limit is kept, and clearing it takes the marker away
    await page.getByTestId("board-limits-edit").click();
    await page.getByRole("dialog").getByLabel("To do").fill("4");
    await page.getByTestId("board-limits-save").click();
    await expect(page.getByTestId("board-count-todo")).toHaveAttribute("data-limit-state", "at");

    // rows for each assignee, those with nobody last
    await page.getByRole("combobox", { name: "Swimlanes" }).selectOption("assignee");
    await expect(page.getByTestId("board-lane")).toHaveCount(2);
    await expect(
      page
        .getByTestId("board-lane")
        .first()
        .getByRole("link", { name: /Sign in/ }),
    ).toBeVisible();
    await expect(
      page
        .getByTestId("board-lane")
        .last()
        .getByRole("link", { name: /Sign out/ }),
    ).toBeVisible();
    await page.reload();
    await expect(page.getByRole("combobox", { name: "Swimlanes" })).toHaveValue("assignee");

    // rows for each epic, a row can be hidden
    await page.getByRole("combobox", { name: "Swimlanes" }).selectOption("epic");
    const epicRow = page.getByTestId("board-lane").first();
    await expect(epicRow.getByRole("button", { name: /BRD-1 Accounts/ })).toBeVisible();
    await expect(epicRow.getByRole("link", { name: /Sign in/ })).toBeVisible();
    await epicRow.getByRole("button", { name: /BRD-1 Accounts/ }).click();
    await expect(epicRow.getByRole("link", { name: /Sign in/ })).toHaveCount(0);
    await page.getByRole("combobox", { name: "Swimlanes" }).selectOption("");
    await expect(page.getByTestId("board-lane")).toHaveCount(0);

    // quick filters
    await page.getByRole("button", { name: "Unassigned" }).click();
    await expect(page.getByRole("link", { name: /Sign in/ })).toHaveCount(0);
    await expect(page.getByRole("link", { name: /Sign out/ })).toBeVisible();
    await page.getByRole("button", { name: "Unassigned" }).click();
    await page.getByRole("button", { name: "My items" }).click();
    await expect(page.getByRole("link", { name: /Sign in/ })).toBeVisible();
    await expect(page.getByRole("link", { name: /Sign out/ })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "My items" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
  });
});
