import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Wiki links", { tag: ["@project"] }, () => {
  test("a page links to a retro, and shows the link as broken once the retro is deleted", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `l${uniqueSuffix()}`;
    const user = await seeder.createUser(`WL ${run}`, `wiki-links-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Links Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WLK', $1, $2) RETURNING id`,
      [`Wiki Links ${run}`, team.id],
    );
    const projectId = rows[0].id;
    const retroName = `Sprint retro ${run}`;
    const retro = await pool.query(
      `INSERT INTO thunderdome.retro (owner_id, team_id, name) VALUES ($1, $2, $3) RETURNING id`,
      [user.id, team.id, retroName],
    );
    const retroId = retro.rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Hub");
    await wiki.bodyField.click();
    await page.keyboard.type(`See [[Sprint retro ${run}`);
    await page
      .getByRole("listbox", { name: "Link to a page" })
      .getByRole("option", { name: `Retro · ${retroName}` })
      .click();
    await wiki.saveButton.click();
    await expect(wiki.title).toHaveText("Hub");

    // a link to something that exists opens it
    const link = wiki.body.getByRole("link", { name: retroName });
    await expect(link).toHaveAttribute("href", new RegExp(`/retro/${retroId}$`));
    await expect(link).toHaveAttribute("title", retroName);
    await page.getByTestId("wiki-broken-links-link").click();
    await expect(page.getByTestId("wiki-broken-none")).toBeVisible();

    // once it is deleted the link says so, and the report lists it
    await pool.query("DELETE FROM thunderdome.retro WHERE id = $1", [retroId]);
    await wiki.goto(projectId);
    await wiki.link("Hub").click();
    await expect(wiki.body.locator('[data-link-state="deleted"]')).toHaveText(retroName);
    await expect(wiki.body.getByRole("link", { name: retroName })).toHaveCount(0);

    await page.getByTestId("wiki-broken-links-link").click();
    const row = page.getByTestId("wiki-broken-row");
    await expect(row).toHaveCount(1);
    await expect(row).toContainText("Hub");
    await expect(row).toContainText(retroName);
  });
});
