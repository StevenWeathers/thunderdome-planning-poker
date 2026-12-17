import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Cross project initiatives and quarterly planning", { tag: ["@project"] }, () => {
  test("an organization groups work from two projects, plans it by team and draws it on a roadmap", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `i${uniqueSuffix()}`;
    const admin = await seeder.createUser(`INA ${run}`, `ini-a-${run}@thunderdome.dev`);
    const member = await seeder.createUser(`INM ${run}`, `ini-m-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Ini Org ${run}`, admin.id);
    const payments = await seeder.createOrgTeam(`Payments ${run}`, org.id);
    const growth = await seeder.createOrgTeam(`Growth ${run}`, org.id);
    for (const team of [payments, growth]) {
      await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    }
    await seeder.addUserToTeam(member.id, payments.id, "MEMBER");
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')
        ON CONFLICT DO NOTHING`,
      [org.id, member.id],
    );

    // two projects of the organization, and the payments team's own, each with a work item
    const apps = await seeder.createOrganizationProject("APP", `Apps ${run}`, org.id);
    const web = await seeder.createTeamProject("WEB", `Web ${run}`, payments.id);
    const seedItem = async (
      projectId: string,
      key: string,
      title: string,
      status: string,
      points: string,
    ) =>
      pool.query(
        `INSERT INTO thunderdome.project_item
            (project_id, item_key, title, type_id, status_id, story_points, rank, created_by)
          VALUES ($1, $2, $3,
            (SELECT id FROM thunderdome.item_type WHERE type_key = 'task' AND organization_id IS NULL AND team_id IS NULL),
            (SELECT id FROM thunderdome.item_status WHERE status_key = $4 AND organization_id IS NULL AND team_id IS NULL),
            $5, $7, $6)`,
        [projectId, key, title, status, points, admin.id, key],
      );
    await seedItem(apps.id, "APP-1", `Mobile login ${run}`, "done", "5");
    await seedItem(web.id, "WEB-1", `Checkout page ${run}`, "to-do", "3");

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const initiatives = `/organization/${org.id}/initiatives`;
    await page.goto(initiatives);
    await expect(page.getByTestId("initiatives-none")).toBeVisible();

    // the initiative, with dates
    const title = `Launch payments ${run}`;
    await page.getByTestId("initiative-create").click();
    const form = page.getByRole("dialog");
    await form.getByLabel("Initiative", { exact: true }).fill(title);
    await form.getByLabel("Start date").fill("2027-01-01");
    await form.getByLabel("End date").fill("2027-03-31");
    await page.getByTestId("initiative-save").click();
    await page.getByRole("link", { name: title }).click();
    await expect(page.getByTestId("initiative-title")).toHaveText(title);

    // work from both projects is grouped, and progress rolls up from it
    for (const text of ["Mobile login", "Checkout page"]) {
      await page.getByTestId("initiative-item-add").click();
      await page.getByRole("textbox", { name: "Find epics and work items" }).fill(`${text} ${run}`);
      await page.getByTestId("initiative-picker").getByRole("button", { name: "Search" }).click();
      await page.getByTestId("initiative-candidate").filter({ hasText: text }).click();
      await expect(page.getByTestId("initiative-item-row").filter({ hasText: text })).toBeVisible();
    }
    await expect(page.getByTestId("initiative-item-row")).toHaveCount(2);
    await expect(page.getByTestId("initiative-progress")).toContainText("50%");

    // each is placed in the column of the team that will do it
    const place = async (text: string, team: string) => {
      const placed = page.waitForResponse(
        (res) => res.request().method() === "PUT" && res.url().includes("/items/") && res.ok(),
      );
      await page
        .getByTestId("initiative-item-row")
        .filter({ hasText: text })
        .getByTestId("initiative-item-team")
        .selectOption({ label: team });
      await placed;
    };
    await place("Mobile login", `Growth ${run}`);
    await place("Checkout page", `Payments ${run}`);

    // the payments team has a sprint of ten working days in February, giving 10 points, and a holiday in it
    const sprint = await pool.query(
      `INSERT INTO thunderdome.project_sprint (project_id, name, start_date, end_date, team_id)
        VALUES ($1, 'Feb', '2027-02-01', '2027-02-12', $2) RETURNING id`,
      [web.id, payments.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_sprint_capacity (sprint_id, user_id, points, allocation_percent)
        VALUES ($1, $2, 10, 100)`,
      [sprint.rows[0].id, admin.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.calendar_holiday (team_id, name, holiday_date) VALUES ($1, 'Founders', '2027-02-03')`,
      [payments.id],
    );

    // the planning board has a column per team, with the points placed in it
    await page.goto(initiatives);
    await page.getByTestId("initiative-view-plan").click();
    await page.getByTestId("initiative-plan-period").selectOption("2027-Q1");
    const columns = page.getByTestId("initiative-plan-column");
    const column = (team: string) => page.getByRole("region", { name: `${team} ${run}` });
    await expect(columns).toHaveCount(2);
    const paymentsColumn = column("Payments");
    await expect(paymentsColumn).toContainText(title);
    // capacity is what the sprint gives once the holiday is taken from it: 9 of the 10 days
    await expect(paymentsColumn.getByTestId("initiative-plan-capacity")).toContainText(
      "3 of 9 points planned",
    );
    await expect(column("Growth").getByTestId("initiative-plan-capacity")).toContainText(
      "5 points planned",
    );

    // a custom period takes the part of the sprint in it: its second week, which has no holiday, is half the days
    await page.getByTestId("initiative-plan-period").selectOption("custom");
    await page.getByTestId("initiative-plan-from").fill("2027-02-08");
    await page.getByTestId("initiative-plan-to").fill("2027-02-12");
    await expect(paymentsColumn.getByTestId("initiative-plan-capacity")).toContainText(
      "3 of 5 points planned",
    );

    // dragging the initiative to the other team's column moves it
    await page.getByTestId("initiative-plan-period").selectOption("2027-Q1");
    await expect(paymentsColumn).toContainText(title);
    const moved = page.waitForResponse(
      (response) => response.request().method() === "DELETE" && response.url().includes("/teams/"),
    );
    // by its padding, as the middle of the card is its menu
    await paymentsColumn
      .getByTestId("initiative-plan-card")
      .dragTo(column("Growth"), { sourcePosition: { x: 3, y: 3 } });
    await moved;
    await expect(column("Growth")).toContainText(title);
    await expect(paymentsColumn).not.toContainText(title);

    // the roadmap draws it by date
    await page.getByTestId("initiative-view-roadmap").click();
    await expect(page.getByTestId("initiative-roadmap-row")).toHaveCount(1);
    await expect(
      page.getByTestId("initiative-roadmap").getByRole("link", { name: title }),
    ).toBeVisible();

    // a member of the payments team reads it, can't change it, and the other project's work is only a count
    const otherContext = await browser.newContext();
    const other = await otherContext.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(member.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.goto(initiatives);
    await other.getByRole("link", { name: title }).click();
    await expect(other.getByTestId("initiative-title")).toHaveText(title);
    await expect(other.getByTestId("initiative-item-add")).toHaveCount(0);
    await expect(other.getByTestId("initiative-item-row")).toHaveCount(1);
    await expect(other.getByTestId("initiative-item-row")).toContainText("Checkout page");
    await expect(other.getByTestId("initiative-hidden")).toContainText("only: 1");
    await expect(other.getByTestId("initiative-progress")).toContainText("50%");
    await otherContext.close();

    // the admin deletes it
    await page.goto(initiatives);
    await page.getByRole("button", { name: `Delete ${title}` }).click();
    await page.getByRole("button", { name: "Delete", exact: true }).last().click();
    await expect(page.getByTestId("initiatives-none")).toBeVisible();
  });

  test("an objective's key result counts the work of an initiative, which the objective and the work item list", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `k${uniqueSuffix()}`;
    const admin = await seeder.createUser(`KRA ${run}`, `ini-kr-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Kr Org ${run}`, admin.id);
    const apps = await seeder.createOrganizationProject("APP", `Apps ${run}`, org.id);
    const seedItem = async (key: string, status: string) =>
      pool.query(
        `INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank, created_by)
          VALUES ($1, $2, $5,
            (SELECT id FROM thunderdome.item_type WHERE type_key = 'task' AND organization_id IS NULL AND team_id IS NULL),
            (SELECT id FROM thunderdome.item_status WHERE status_key = $3 AND organization_id IS NULL AND team_id IS NULL),
            $6, $4) RETURNING id`,
        [apps.id, key, status, admin.id, key, key],
      );
    const done = await seedItem("APP-1", "done");
    const todo = await seedItem("APP-2", "to-do");
    const title = `Ship apps ${run}`;
    const initiative = await pool.query(
      `INSERT INTO thunderdome.initiative (organization_id, title, start_date, end_date, created_by)
        VALUES ($1, $2, '2027-01-01', '2027-03-31', $3) RETURNING id`,
      [org.id, title, admin.id],
    );
    for (const item of [done, todo]) {
      await pool.query(
        "INSERT INTO thunderdome.initiative_item (initiative_id, item_id) VALUES ($1, $2)",
        [initiative.rows[0].id, item.rows[0].id],
      );
    }

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/organization/${org.id}/objectives`);
    await page.getByTestId("objective-create").click();
    await page.getByRole("dialog").getByLabel("Objective", { exact: true }).fill(`Ship ${run}`);
    await page.getByTestId("objective-save").click();
    await page.getByRole("link", { name: `Ship ${run}` }).click();
    await page.getByTestId("key-result-add").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Key result", { exact: true }).fill("Apps shipped");
    await dialog.getByLabel("Measured by").selectOption("initiatives");
    await page.getByTestId("key-result-save").click();

    await page.getByTestId("key-result-link").click();
    await page.getByTestId("key-result-candidate").filter({ hasText: title }).click();
    await expect(page.getByTestId("key-result-work-row")).toContainText(title);
    await expect(page.getByTestId("key-result-percent")).toHaveText("50%");

    // the initiative lists the objective
    await page.getByRole("link", { name: title }).click();
    await expect(page.getByTestId("initiative-objectives")).toContainText(`Ship ${run}`);

    // and the work item lists the initiative
    await page.goto(`/projects/${apps.id}/items/${todo.rows[0].id}`);
    await expect(page.getByTestId("item-initiatives")).toContainText(title);
    await page.getByTestId("item-initiatives").getByRole("link", { name: title }).click();
    await expect(page).toHaveURL(new RegExp(`/organization/${org.id}/initiatives/`));
  });
});
