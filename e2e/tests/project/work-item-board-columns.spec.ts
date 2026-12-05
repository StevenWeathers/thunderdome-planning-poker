import { expect, test } from "@fixtures/test-setup";
import type { Page } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

// a column of a board by status, found by its heading: its status's name and the number of cards
const column = (page: Page, name: string) =>
  page
    .getByTestId("board-scroll")
    .locator("section", { has: page.getByRole("heading", { name: new RegExp(`^${name}`) }) });

test.describe("Project board columns by status", { tag: ["@project"] }, () => {
  test("a column for each status, moves set the exact status, and admins set it for the project", async ({
    page,
    testDatabase,
  }) => {
    // wide enough for a column for each of the statuses, so that nothing scrolls while dragging
    await page.setViewportSize({ width: 3400, height: 1100 });
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const user = await seeder.createUser(`BC ${run}`, `columns-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Columns Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BCT', $1, $2) RETURNING id`,
      [`Columns ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Plan it", { status: "To do" });
    await items.create("Build it", { status: "In progress" });
    await items.gotoBoard(projectId);
    await expect(items.cards("todo")).toHaveCount(1);

    // by category, then by status, which is kept in the address
    const columns = page.getByRole("combobox", { name: "Columns" });
    await expect(columns).toHaveValue("category");
    await columns.selectOption("status");
    await expect(page).toHaveURL(/columns=status/);
    await expect(column(page, "To do").getByRole("link", { name: /Plan it/ })).toBeVisible();
    await expect(column(page, "In progress").getByRole("link", { name: /Build it/ })).toBeVisible();
    await expect(column(page, "In review").getByTestId("board-card")).toHaveCount(0);
    await expect(items.column("todo")).toHaveCount(0);

    // a card dropped in a column takes that exact status
    await items.dragCard("Plan it", column(page, "In review").getByRole("list"));
    await expect(column(page, "In review").getByRole("link", { name: /Plan it/ })).toBeVisible();
    const status = page.getByRole("combobox", { name: "Status of BCT-1" });
    await expect(status.locator("option:checked")).toHaveText("In review");

    // it stays after loading again, and the choice with it
    await page.reload();
    await expect(column(page, "In review").getByRole("link", { name: /Plan it/ })).toBeVisible();

    // a person's own choice is not the project's until an admin makes it so
    await page.goto(`/projects/${projectId}/board`);
    await expect(items.column("todo")).toBeVisible();
    await page.getByRole("combobox", { name: "Columns" }).selectOption("status");
    await page.getByTestId("board-columns-save").click();
    await expect(page.getByText("The board will have these columns for everyone.")).toBeVisible();
    await expect(page.getByTestId("board-columns-save")).toHaveCount(0);
    await page.goto(`/projects/${projectId}/board`);
    await expect(column(page, "In review").getByRole("link", { name: /Plan it/ })).toBeVisible();
    await expect(page).not.toHaveURL(/columns=/);

    // limits belong to the status, and the category's are kept for going back
    await page.getByTestId("board-limits-edit").click();
    await page.getByRole("dialog").getByLabel("In review").fill("1");
    await page.getByTestId("board-limits-save").click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(column(page, "In review").getByTestId(/board-count-/)).toHaveText("1/1");
    await expect(column(page, "In review").getByTestId(/board-count-/)).toHaveAttribute(
      "data-limit-state",
      "at",
    );
  });

  test("dims the columns a card's workflow does not lead to, and keeps it where it is", async ({
    page,
    testDatabase,
  }) => {
    await page.setViewportSize({ width: 3400, height: 1100 });
    const { seeder, pool } = testDatabase;
    const run = `w${uniqueSuffix()}`;
    const user = await seeder.createUser(`BW ${run}`, `columns-flow-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Columns Flow ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BCW', $1, $2) RETURNING id`,
      [`Columns Flow ${run}`, team.id],
    );
    const projectId = rows[0].id;
    // a story in To do can only go to In progress
    await pool.query(
      `INSERT INTO thunderdome.item_workflow_transition (team_id, type_id, from_status_id, to_status_id)
        SELECT $1, t.id, f.id, s.id
          FROM thunderdome.item_type t, thunderdome.item_status f, thunderdome.item_status s
         WHERE t.type_key = 'story' AND t.team_id IS NULL AND t.organization_id IS NULL
           AND f.status_key = 'to-do' AND f.team_id IS NULL AND f.organization_id IS NULL
           AND s.status_key = 'in-progress' AND s.team_id IS NULL AND s.organization_id IS NULL`,
      [team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Follow it", { type: "Story", status: "To do" });
    await page.goto(`/projects/${projectId}/board?columns=status`);
    await expect(column(page, "To do").getByRole("link", { name: /Follow it/ })).toBeVisible();

    // picked up, the columns it can't go to are dimmed
    const card = page.getByTestId("board-card").filter({ hasText: "Follow it" });
    const from = (await card.boundingBox())!;
    const refused = column(page, "Done").getByRole("list");
    const allowed = column(page, "In progress").getByRole("list");
    const target = (await refused.boundingBox())!;
    await page.mouse.move(from.x + 8, from.y + from.height / 2);
    await page.mouse.down();
    await page.mouse.move(from.x + 18, from.y + from.height / 2, { steps: 5 });
    await expect(refused).toHaveAttribute("data-disallowed", "true");
    await expect(allowed).not.toHaveAttribute("data-disallowed", "true");

    // and dropped there it goes back where it was
    await page.mouse.move(target.x + target.width / 2, target.y + 12, { steps: 25 });
    await page.waitForTimeout(400);
    await page.mouse.up();
    await expect(column(page, "To do").getByRole("link", { name: /Follow it/ })).toBeVisible();
    await expect(column(page, "Done").getByTestId("board-card")).toHaveCount(0);
    await expect(refused).not.toHaveAttribute("data-disallowed", "true");

    // where it can go it goes
    await items.dragCard("Follow it", allowed);
    await expect(
      column(page, "In progress").getByRole("link", { name: /Follow it/ }),
    ).toBeVisible();
  });
});
