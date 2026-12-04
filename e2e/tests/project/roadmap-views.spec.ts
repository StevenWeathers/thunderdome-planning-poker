import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";

// users seeded by createUser have this password
const password = "kentRules!";

const unique = () => `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;

test.describe("Roadmap views, history and following", { tag: ["@project"] }, () => {
  test("a roadmap is shown as a board and a table, filtered, and saved as an image", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = unique();
    const admin = await seeder.createUser(`RVA ${run}`, `roadmap-va-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMV', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [projectId, admin.id],
    );
    const roadmap = await pool.query(
      `INSERT INTO thunderdome.roadmap (name, team_id) VALUES ('Views plan', $1) RETURNING id`,
      [team.id],
    );

    // the work items are of the global types, statuses and priorities
    const seedItem = async (
      key: string,
      title: string,
      status: string,
      start: string | null,
      end: string | null,
      priority: string | null,
      label: string,
      position: number,
    ) => {
      const item = await pool.query(
        `INSERT INTO thunderdome.project_item
            (project_id, item_key, title, type_id, status_id, priority_id, rank, start_date, end_date, created_by, labels)
          VALUES ($1, $2, $3,
            (SELECT id FROM thunderdome.item_type WHERE type_key = 'task' AND organization_id IS NULL AND team_id IS NULL),
            (SELECT id FROM thunderdome.item_status WHERE status_key = $4 AND organization_id IS NULL AND team_id IS NULL),
            (SELECT id FROM thunderdome.item_priority WHERE priority_key = $5 AND organization_id IS NULL AND team_id IS NULL),
            $10, $6, $7, $8, ARRAY[$9]::text[])
          RETURNING id`,
        [projectId, key, title, status, priority, start, end, admin.id, label, key],
      );
      await pool.query(
        `INSERT INTO thunderdome.roadmap_item (roadmap_id, item_id, position) VALUES ($1, $2, $3)`,
        [roadmap.rows[0].id, item.rows[0].id, position],
      );

      return item.rows[0].id;
    };
    const backend = await seedItem(
      "RMV-1",
      "Backend",
      "in-progress",
      "2030-01-10",
      "2030-02-10",
      "high",
      "api",
      1,
    );
    await seedItem("RMV-2", "Frontend", "to-do", "2090-01-10", "2090-02-10", null, "ui", 2);
    await seedItem("RMV-3", "Shipped", "done", "2029-01-10", "2029-02-10", null, "api", 3);
    await pool.query(
      `INSERT INTO thunderdome.project_item_assignee (item_id, user_id) VALUES ($1, $2)`,
      [backend, admin.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/team/${team.id}/roadmaps/${roadmap.rows[0].id}`);
    await expect(page.getByTestId("roadmap-timeline")).toBeVisible();

    // the board places work by its status and dates
    await page.getByRole("combobox", { name: "Show as" }).selectOption("board");
    await expect(page).toHaveURL(/display=board/);
    await expect(page.getByTestId("roadmap-board-now")).toContainText("Backend");
    await expect(page.getByTestId("roadmap-board-later")).toContainText("Frontend");
    await expect(page.getByTestId("roadmap-board-done")).toContainText("Shipped");

    // the table lists them with their priority, assignees and labels
    await page.getByRole("combobox", { name: "Show as" }).selectOption("table");
    const table = page.getByTestId("roadmap-table");
    await expect(table).toContainText("Backend");
    await expect(table).toContainText("high");
    await expect(table).toContainText(admin.name);
    await expect(table).toContainText("api");

    // the filters narrow what is shown, and are kept in the address
    await page.getByRole("combobox", { name: "Label" }).selectOption("ui");
    await expect(table).toContainText("Frontend");
    await expect(table).not.toContainText("Backend");
    await expect(page).toHaveURL(/label=ui/);
    await page.getByRole("combobox", { name: "Label" }).selectOption("");
    await page.getByRole("combobox", { name: "Priority" }).selectOption("high");
    await expect(table).toContainText("Backend");
    await expect(table).not.toContainText("Frontend");
    await page.getByRole("combobox", { name: "Priority" }).selectOption("");
    await page.getByRole("combobox", { name: "Assignee" }).selectOption({ label: admin.name });
    await expect(table).toContainText("Backend");
    await expect(table).not.toContainText("Shipped");
    await page.getByRole("combobox", { name: "Assignee" }).selectOption("");
    await page.getByRole("combobox", { name: "Status" }).selectOption("open");
    await expect(table).not.toContainText("Shipped");
    await expect(table).toContainText("Frontend");

    // the timeline can be fitted to the page and saved as a picture
    await page.getByRole("combobox", { name: "Show as" }).selectOption("timeline");
    await page.getByRole("combobox", { name: "Zoom" }).selectOption("fit");
    const timeline = page.getByTestId("roadmap-timeline");
    await expect(timeline).toBeVisible();
    await expect
      .poll(() => timeline.evaluate((element) => element.scrollWidth <= element.clientWidth))
      .toBe(true);

    const download = page.waitForEvent("download");
    await page.getByTestId("roadmap-image").click();
    expect((await download).suggestedFilename()).toBe("roadmap-Views-plan.png");
  });

  test("what is done to a roadmap is listed in its history", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = unique();
    const admin = await seeder.createUser(`RHI ${run}`, `roadmap-hi-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMI', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
        VALUES ($1, 'Launch', '2030-01-01', '2030-03-31')`,
      [rows[0].id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/team/${team.id}/roadmaps`);
    await page.getByTestId("roadmap-create").click();
    await page.getByRole("dialog").getByLabel("Roadmap name").fill("History plan");
    await page.getByTestId("roadmap-save").click();
    await page.getByRole("link", { name: "History plan" }).click();
    await page.getByTestId("roadmap-add-items").click();
    await page.getByRole("checkbox", { name: /Launch/ }).check();
    await page.getByTestId("roadmap-add-selected").click();
    await expect(page.getByTestId("roadmap-item")).toContainText("Launch");

    await page.getByTestId("roadmap-history").getByText("History").click();
    const events = page.getByTestId("roadmap-event");
    await expect(events.first()).toContainText(`${admin.name} added Launch`);
    await expect(events.nth(1)).toContainText(`${admin.name} created the roadmap`);
  });

  test("someone who follows a roadmap is notified of each status update", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = unique();
    const admin = await seeder.createUser(`RFA ${run}`, `roadmap-fa-${run}@thunderdome.dev`);
    const follower = await seeder.createUser(`RFF ${run}`, `roadmap-ff-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, follower.id],
    ]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await seeder.addUserToTeam(follower.id, team.id);
    const roadmap = await pool.query(
      `INSERT INTO thunderdome.roadmap (name, team_id) VALUES ('Follow plan', $1) RETURNING id`,
      [team.id],
    );
    const address = `/team/${team.id}/roadmaps/${roadmap.rows[0].id}`;

    // the follower starts following
    const followerContext = await browser.newContext();
    const followerPage = await followerContext.newPage();
    const followerLogin = new LoginPage(followerPage);
    await followerLogin.goto();
    await followerLogin.login(follower.email, password);
    await expect(followerPage.locator("h1")).toContainText("Welcome back");
    await followerPage.goto(address);
    await followerPage.getByTestId("roadmap-watch").click();
    await expect(followerPage.getByTestId("roadmap-watch")).toContainText("Stop following");
    await followerPage.reload();
    await expect(followerPage.getByTestId("roadmap-watch")).toContainText("Stop following");

    // an admin posts an update
    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
    await page.goto(address);
    await page.getByTestId("roadmap-update-open").click();
    await page.getByRole("dialog").getByRole("combobox").selectOption("off_track");
    const posted = page.waitForResponse(
      (response) => response.request().method() === "POST" && response.url().includes("/updates"),
    );
    await page.getByTestId("roadmap-update-post").click();
    await posted;

    // the follower is told, and the one who posted is not
    await followerPage.goto("/");
    await followerPage.getByTestId("user-notifications").click();
    const dialog = followerPage.getByRole("dialog", { name: "Notifications" });
    await expect(dialog).toContainText(`${admin.name} set the status of a roadmap to Off track`);
    await expect(dialog.getByRole("link", { name: /Follow plan/ })).toHaveAttribute(
      "href",
      new RegExp(`/team/${team.id}/roadmaps/${roadmap.rows[0].id}$`),
    );
    const own = await pool.query(
      "SELECT 1 FROM thunderdome.notification WHERE user_id = $1 AND type = 'ROADMAP_HEALTH'",
      [admin.id],
    );
    expect(own.rowCount).toBe(0);
    await followerContext.close();
  });
});
