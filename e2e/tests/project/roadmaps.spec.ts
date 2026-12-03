import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project roadmaps", { tag: ["@project"] }, () => {
  test("an organization plans a roadmap of its projects' releases", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RMA ${run}`, `roadmap-a-${run}@thunderdome.dev`);
    const member = await seeder.createUser(`RMM ${run}`, `roadmap-m-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await seeder.addUserToTeam(member.id, team.id);
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')
        ON CONFLICT DO NOTHING`,
      [org.id, member.id],
    );
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMP', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
        VALUES ($1, 'Launch', '2030-01-01', '2030-03-31')`,
      [projectId],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const roadmaps = `/organization/${org.id}/roadmaps`;
    await page.goto(roadmaps);
    await expect(page.getByTestId("roadmaps-none")).toBeVisible();
    await page.getByTestId("roadmap-create").click();
    await page.getByRole("dialog").getByLabel("Roadmap name").fill("2030 plan");
    await page.getByTestId("roadmap-save").click();
    await page.getByRole("link", { name: "2030 plan" }).click();
    await expect(page.getByTestId("roadmap-items-none")).toBeVisible();

    await page.getByTestId("roadmap-add-items").click();
    await page.getByRole("checkbox", { name: /Launch/ }).check();
    await page.getByTestId("roadmap-add-selected").click();
    await expect(page.getByTestId("roadmap-item")).toContainText("Launch");
    await expect(page.getByTestId("roadmap-timeline")).toBeVisible();

    // a member reads the roadmap but doesn't change it
    const otherContext = await browser.newContext();
    const other = await otherContext.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(member.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.goto(roadmaps);
    await expect(other.getByTestId("roadmap-create")).toHaveCount(0);
    await other.getByRole("link", { name: "2030 plan" }).click();
    await expect(other.getByTestId("roadmap-item")).toContainText("Launch");
    await expect(other.getByTestId("roadmap-add-items")).toHaveCount(0);
    await expect(other.getByTestId("roadmap-item-remove")).toHaveCount(0);
    await otherContext.close();

    // the admin takes it off again
    await page.getByRole("button", { name: "Remove Launch from the roadmap" }).click();
    await expect(page.getByTestId("roadmap-items-none")).toBeVisible();
  });

  test("a project and a team each have their own roadmaps", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RPA ${run}`, `roadmap-p-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMQ', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [projectId, admin.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, target_date) VALUES ($1, 'Beta', '2030-05-01')`,
      [projectId],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    // the project's roadmap holds its releases, and is in its navigation
    await page.goto(`/projects/${projectId}/roadmaps`);
    await page.getByTestId("roadmap-create").click();
    await page.getByRole("dialog").getByLabel("Roadmap name").fill("Project plan");
    await page.getByTestId("roadmap-save").click();
    await page.getByRole("link", { name: "Project plan" }).click();
    await page.getByTestId("roadmap-add-items").click();
    await page.getByRole("checkbox", { name: /Beta/ }).check();
    await page.getByTestId("roadmap-add-selected").click();
    await expect(page.getByTestId("roadmap-item")).toContainText("Beta");

    // the team's roadmap is separate, and can take the project's release as well
    await page.goto(`/organization/${org.id}/team/${team.id}/roadmaps`);
    await expect(page.getByRole("link", { name: "Project plan" })).toHaveCount(0);
    await page.getByTestId("roadmap-create").click();
    await page.getByRole("dialog").getByLabel("Roadmap name").fill("Team plan");
    await page.getByTestId("roadmap-save").click();
    await page.getByRole("link", { name: "Team plan" }).click();
    await page.getByTestId("roadmap-add-items").click();
    await expect(page.getByRole("checkbox", { name: /Beta/ })).toBeVisible();
  });

  test("bars are dragged to change dates, and the roadmap is filtered and grouped", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RDA ${run}`, `roadmap-d-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMD', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [projectId, admin.id],
    );
    const roadmap = await pool.query(
      `INSERT INTO thunderdome.roadmap (name, team_id) VALUES ('Drag plan', $1) RETURNING id`,
      [team.id],
    );
    for (const [position, name, start, target] of [
      [1, "Alpha", "2030-01-10", "2030-01-20"],
      [2, "Beta", "2030-03-01", "2030-03-31"],
    ] as const) {
      const release = await pool.query(
        `INSERT INTO thunderdome.project_release (project_id, name, description, start_date, target_date)
          VALUES ($1, $2, 'keep me', $3, $4) RETURNING id`,
        [projectId, name, start, target],
      );
      await pool.query(
        `INSERT INTO thunderdome.roadmap_item (roadmap_id, release_id, position) VALUES ($1, $2, $3)`,
        [roadmap.rows[0].id, release.rows[0].id, position],
      );
    }

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const address = `/team/${team.id}/roadmaps/${roadmap.rows[0].id}`;
    await page.goto(address);
    const alpha = page
      .getByRole("img", { name: /^Alpha/ })
      .or(page.getByRole("link", { name: /^Alpha, / }));
    await expect(alpha).toHaveAttribute("title", "2030-01-10 – 2030-01-20");

    // five days at eight pixels a day
    const box = (await alpha.boundingBox())!;
    const y = box.y + box.height / 2;
    await page.mouse.move(box.x + box.width / 2, y);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width / 2 + 20, y, { steps: 4 });
    await page.mouse.move(box.x + box.width / 2 + 40, y, { steps: 4 });
    const firstSave = page.waitForResponse(
      (response) => response.request().method() === "PUT" && response.url().includes("/releases/"),
    );
    await page.mouse.up();
    await firstSave;
    await expect(alpha).toHaveAttribute("title", "2030-01-15 – 2030-01-25");

    // the end is dragged on its own, and the description is kept
    const moved = (await alpha.boundingBox())!;
    const end = page.getByTestId("timeline-handle-end").first();
    const handle = (await end.boundingBox())!;
    await page.mouse.move(handle.x + handle.width / 2, moved.y + moved.height / 2);
    await page.mouse.down();
    await page.mouse.move(handle.x + handle.width / 2 + 24, moved.y + moved.height / 2, {
      steps: 4,
    });
    const secondSave = page.waitForResponse(
      (response) => response.request().method() === "PUT" && response.url().includes("/releases/"),
    );
    await page.mouse.up();
    await secondSave;
    await expect(alpha).toHaveAttribute("title", "2030-01-15 – 2030-01-28");

    await page.reload();
    await expect(alpha).toHaveAttribute("title", "2030-01-15 – 2030-01-28");
    const saved = await pool.query(
      `SELECT description FROM thunderdome.project_release WHERE name = 'Alpha' AND project_id = $1`,
      [projectId],
    );
    expect(saved.rows[0].description).toBe("keep me");

    // filtering keeps the view in the address
    await page.getByRole("searchbox", { name: "Filter by key or title" }).fill("beta");
    await expect(page.getByTestId("roadmap-item")).toHaveCount(1);
    expect(new URL(page.url()).searchParams.get("q")).toBe("beta");
    await page.getByRole("searchbox", { name: "Filter by key or title" }).fill("");
    await page.getByRole("combobox", { name: "Group by" }).selectOption("project");
    await expect(page.getByTestId("timeline-group")).toHaveCount(1);
  });

  test("an admin posts a status update that gives the roadmap its health", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RHA ${run}`, `roadmap-h-${run}@thunderdome.dev`);
    const member = await seeder.createUser(`RHM ${run}`, `roadmap-hm-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMH', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    const release = await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
        VALUES ($1, 'Launch', '2030-01-01', '2030-03-31') RETURNING id`,
      [rows[0].id],
    );
    const roadmap = await pool.query(
      `INSERT INTO thunderdome.roadmap (name, team_id) VALUES ('Health plan', $1) RETURNING id`,
      [team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.roadmap_item (roadmap_id, release_id, position) VALUES ($1, $2, 1)`,
      [roadmap.rows[0].id, release.rows[0].id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const address = `/team/${team.id}/roadmaps/${roadmap.rows[0].id}`;
    await page.goto(address);
    await page.getByTestId("roadmap-update-open").click();
    await page.getByRole("combobox", { name: "Health" }).selectOption("at_risk");
    await page.getByTestId("roadmap-update-note").fill("Waiting on the vendor");
    await page.getByTestId("roadmap-update-post").click();
    await expect(page.getByTestId("roadmap-update")).toContainText("Waiting on the vendor");

    // the list of roadmaps shows the health too
    await page.goto(`/team/${team.id}/roadmaps`);
    await expect(page.getByTestId("roadmap-row").getByTestId("roadmap-health")).toHaveText(
      "At risk",
    );

    // a member reads the update but can't post one
    const memberPage = await (await browser.newContext()).newPage();
    const memberLogin = new LoginPage(memberPage);
    await memberLogin.goto();
    await memberLogin.login(member.email, password);
    await expect(memberPage.locator("h1")).toContainText("Welcome back");
    await memberPage.goto(address);
    await expect(memberPage.getByTestId("roadmap-update")).toContainText("Waiting on the vendor");
    await expect(memberPage.getByTestId("roadmap-update-open")).toHaveCount(0);
  });

  test("a shared roadmap is read by anyone with its link, as keys and titles only", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RSA ${run}`, `roadmap-s-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMS', $1, $2) RETURNING id`,
      [`Secret project ${run}`, team.id],
    );
    const release = await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, description, start_date, target_date)
        VALUES ($1, 'Launch', 'private notes', '2030-01-01', '2030-03-31') RETURNING id`,
      [rows[0].id],
    );
    const roadmap = await pool.query(
      `INSERT INTO thunderdome.roadmap (name, team_id) VALUES ('Share plan', $1) RETURNING id`,
      [team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.roadmap_item (roadmap_id, release_id, position) VALUES ($1, $2, 1)`,
      [roadmap.rows[0].id, release.rows[0].id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/team/${team.id}/roadmaps/${roadmap.rows[0].id}`);
    await page.getByTestId("roadmap-share").click();
    await page.getByTestId("roadmap-share-create").click();
    const link = await page.getByLabel("Share link").inputValue();
    expect(link).toContain("/shared/roadmaps/");

    // someone who isn't signed in
    const visitor = await (await browser.newContext()).newPage();
    await visitor.goto(link);
    await expect(visitor.getByRole("heading", { name: "Share plan" })).toBeVisible();
    await expect(visitor.getByTestId("shared-roadmap-timeline")).toBeVisible();
    await expect(visitor.getByText("Launch").first()).toBeVisible();
    await expect(visitor.getByText("Secret project")).toHaveCount(0);
    await expect(visitor.getByText("private notes")).toHaveCount(0);

    // once sharing stops the link doesn't work
    await page.getByTestId("roadmap-share-stop").click();
    await expect(page.getByTestId("roadmap-share-create")).toBeVisible();
    await visitor.reload();
    await expect(visitor.getByTestId("shared-roadmap-missing")).toBeVisible();
  });

  test("a person saves a view of a roadmap, as a calendar, and gets it back", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RVA ${run}`, `roadmap-v-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMV', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    const release = await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
        VALUES ($1, 'Launch', '2030-01-10', '2030-01-20') RETURNING id`,
      [rows[0].id],
    );
    const roadmap = await pool.query(
      `INSERT INTO thunderdome.roadmap (name, team_id) VALUES ('View plan', $1) RETURNING id`,
      [team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.roadmap_item (roadmap_id, release_id, position) VALUES ($1, $2, 1)`,
      [roadmap.rows[0].id, release.rows[0].id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const address = `/team/${team.id}/roadmaps/${roadmap.rows[0].id}`;
    await page.goto(address);
    await expect(page.getByTestId("roadmap-timeline")).toBeVisible();
    await page.getByRole("combobox", { name: "Show as" }).selectOption("calendar");
    await expect(page.getByTestId("roadmap-calendar")).toBeVisible();

    await page.getByTestId("roadmap-view-save").click();
    await page.getByRole("dialog").getByLabel("View name").fill("Month by month");
    await page.getByTestId("roadmap-view-confirm").click();
    await expect(page.getByTestId("roadmap-view-delete")).toBeVisible();

    // a fresh visit shows the timeline, and the saved view brings the calendar back
    await page.goto(address);
    await expect(page.getByTestId("roadmap-timeline")).toBeVisible();
    await page
      .getByRole("combobox", { name: "Saved views" })
      .selectOption({ label: "Month by month" });
    await expect(page.getByTestId("roadmap-calendar")).toBeVisible();
    await expect(page).toHaveURL(/display=calendar/);
  });

  test("an admin reorders a roadmap and makes a work item on it", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`ROA ${run}`, `roadmap-o-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [admin.id]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RMO', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [rows[0].id, admin.id],
    );
    const roadmap = await pool.query(
      `INSERT INTO thunderdome.roadmap (name, team_id) VALUES ('Order plan', $1) RETURNING id`,
      [team.id],
    );
    for (const [position, name] of [
      [1, "Alpha"],
      [2, "Beta"],
    ] as const) {
      const release = await pool.query(
        `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
          VALUES ($1, $2, '2030-01-10', '2030-01-20') RETURNING id`,
        [rows[0].id, name],
      );
      await pool.query(
        `INSERT INTO thunderdome.roadmap_item (roadmap_id, release_id, position) VALUES ($1, $2, $3)`,
        [roadmap.rows[0].id, release.rows[0].id, position],
      );
    }

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/team/${team.id}/roadmaps/${roadmap.rows[0].id}`);
    const titles = page.getByTestId("roadmap-item");
    await expect(titles.first()).toContainText("Alpha");
    await page.getByRole("button", { name: "Move Alpha down" }).click();
    await expect(titles.first()).toContainText("Beta");
    await page.reload();
    await expect(titles.first()).toContainText("Beta");

    await page.getByTestId("roadmap-create-item").click();
    await page.getByRole("dialog").getByLabel("Title").fill("Big bet");
    await page.getByRole("dialog").getByLabel("Start date").fill("2030-04-01");
    await page.getByTestId("roadmap-item-create").click();
    await expect(titles.filter({ hasText: "Big bet" })).toHaveCount(1);
    const created = await pool.query(
      `SELECT i.title FROM thunderdome.roadmap_item ri JOIN thunderdome.project_item i ON i.id = ri.item_id
        WHERE ri.roadmap_id = $1`,
      [roadmap.rows[0].id],
    );
    expect(created.rows.map((row) => row.title)).toEqual(["Big bet"]);
  });

  test("a roadmap changes on its own when someone else changes it", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const watcher = await seeder.createUser(`RLW ${run}`, `roadmap-lw-${run}@thunderdome.dev`);
    const author = await seeder.createUser(`RLA ${run}`, `roadmap-la-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [watcher.id, author.id],
    ]);
    const org = await seeder.createOrganization(`Roadmap Org ${run}`, watcher.id);
    const team = await seeder.createOrgTeam(`Roadmap Team ${run}`, org.id);
    await seeder.addUserToTeam(watcher.id, team.id, "ADMIN");
    await seeder.addUserToTeam(author.id, team.id, "ADMIN");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RML', $1, $2) RETURNING id`,
      [`Roadmap ${run}`, team.id],
    );
    for (const id of [watcher.id, author.id]) {
      await pool.query(
        `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
        [rows[0].id, id],
      );
    }
    const release = await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
        VALUES ($1, 'Launch', '2030-01-10', '2030-01-20') RETURNING id`,
      [rows[0].id],
    );
    const roadmap = await pool.query(
      `INSERT INTO thunderdome.roadmap (name, team_id) VALUES ('Live plan', $1) RETURNING id`,
      [team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.roadmap_item (roadmap_id, release_id, position) VALUES ($1, $2, 1)`,
      [roadmap.rows[0].id, release.rows[0].id],
    );

    const address = `/team/${team.id}/roadmaps/${roadmap.rows[0].id}`;
    const watching = new LoginPage(page);
    await watching.goto();
    await watching.login(watcher.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
    await page.goto(address);
    await expect(page.getByTestId("roadmap-item")).toContainText("Launch");
    await expect(page.getByTestId("roadmap-health")).toHaveCount(0);

    // someone else posts an update, which shows without the page being reloaded
    const otherPage = await (await browser.newContext()).newPage();
    const other = new LoginPage(otherPage);
    await other.goto();
    await other.login(author.email, password);
    await expect(otherPage.locator("h1")).toContainText("Welcome back");
    await otherPage.goto(address);
    await otherPage.getByTestId("roadmap-update-open").click();
    await otherPage.getByRole("dialog").getByRole("combobox").selectOption("off_track");
    await otherPage.getByTestId("roadmap-update-post").click();

    await expect(page.getByTestId("roadmap-health").first()).toHaveText("Off track");
  });
});
