import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

test.describe("Roadmap keyboard shortcuts", { tag: ["@project", "@registered"] }, () => {
  test("a roadmap is read, rescheduled and shown from the keyboard", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${uniqueSuffix()}`;
    const user = await seeder.createUser("Alex Morgan", `roadmap-keys-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const org = await seeder.createOrganization(`Keyboard Org ${run}`, user.id);
    const team = await seeder.createOrgTeam(`E2E KEYBOARD ROADMAP ${run}`, org.id);
    await seeder.addUserToTeam(user.id, team.id, "ADMIN");
    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, "kentRules!");
    await expect(page.locator("h1")).toContainText("Welcome back");
    const { rows: projects } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('KBR', $1, $2) RETURNING id`,
      [`Keyboard roadmap ${run}`, team.id],
    );
    const { rows: releases } = await pool.query(
      `INSERT INTO thunderdome.project_release (project_id, name, start_date, target_date)
        VALUES ($1, 'Beta', '2030-01-01', '2030-02-28'), ($1, 'Launch', '2030-03-01', '2030-04-30')
        RETURNING id, name`,
      [projects[0].id],
    );

    await page.goto(`/team/${team.id}/roadmaps`);
    await page.getByTestId("roadmap-create").click();
    await page.getByRole("dialog").getByLabel("Roadmap name").fill("2030 plan");
    await page.getByTestId("roadmap-save").click();
    await page.getByRole("link", { name: "2030 plan" }).click();
    await expect(page.getByTestId("roadmap-items-none")).toBeVisible();

    // N adds what there already is
    await page.keyboard.press("n");
    for (const release of ["Beta", "Launch"]) {
      await page.getByRole("checkbox", { name: new RegExp(release) }).check();
    }
    await page.getByTestId("roadmap-add-selected").click();
    const items = page.getByTestId("roadmap-item");
    await expect(items).toHaveCount(2);
    const first = (await items.first().innerText()).includes("Beta") ? "Beta" : "Launch";
    const moved = first === "Beta" ? "2030-01-03 2030-03-03" : "2030-03-03 2030-05-03";

    // J and K move between items, E goes to the timeline bar, which the arrows move
    await page.keyboard.press("j");
    await expect(items.first()).toBeFocused();
    await page.keyboard.press("j");
    await page.keyboard.press("k");
    await expect(items.first()).toBeFocused();
    await page.keyboard.press("e");
    const bar = page.getByTestId("timeline-bar").first();
    await expect(bar).toBeFocused();
    await page.keyboard.press("ArrowRight");
    await page.keyboard.press("ArrowRight");
    await page.keyboard.press("Shift+ArrowRight");
    await expect(bar).toBeFocused();
    await expect
      .poll(async () => {
        const { rows } = await pool.query(
          `SELECT to_char(start_date, 'YYYY-MM-DD') AS s, to_char(target_date, 'YYYY-MM-DD') AS t
            FROM thunderdome.project_release WHERE id = $1`,
          [releases.find((release) => release.name === first).id],
        );
        return `${rows[0].s} ${rows[0].t}`;
      })
      .toBe(moved);
    await page.keyboard.press("Escape");
    await expect(items.first()).toBeFocused();

    // the number keys change how it is shown
    await page.keyboard.press("3");
    await expect(page.getByTestId("roadmap-board")).toBeVisible();
    await page.keyboard.press("4");
    await expect(page.getByTestId("roadmap-table")).toBeVisible();
    await page.keyboard.press("2");
    await expect(page.getByTestId("roadmap-calendar")).toBeVisible();
    await page.keyboard.press("1");
    await expect(page.getByTestId("roadmap-timeline")).toBeVisible();

    await page.keyboard.press("?");
    const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
    await expect(help).toContainText("On a timeline bar, move it by a day");
    await expect(help).toContainText("Show as: Calendar");
    await page.keyboard.press("Escape");
    await expect(help).toHaveCount(0);
    // focus comes back a moment after the dialog goes, which would take it from the next key's move
    await expect(items.first()).toBeFocused();

    // Enter opens the focused item
    await page.keyboard.press("j");
    await page.keyboard.press("Enter");
    await expect(page).toHaveURL(new RegExp(`/projects/${projects[0].id}/releases/`));
  });
});
