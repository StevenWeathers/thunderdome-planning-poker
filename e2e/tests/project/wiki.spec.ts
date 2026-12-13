import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project wiki", { tag: ["@project"] }, () => {
  test("pages are written, nested, saved over and deleted", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `w${uniqueSuffix()}`;
    const user = await seeder.createUser(`WK ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WIKI', $1, $2) RETURNING id`,
      [`Wiki ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await expect(wiki.pages).toContainText("No pages yet.");

    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");
    await expect(wiki.body).toContainText("How we work");

    await wiki.addSubpageButton.click();
    await wiki.write("Onboarding", "Your first day");
    await expect(wiki.pages.locator("li li")).toHaveText("Onboarding");

    // out to the top level, and ahead of the page it was under
    await page.getByRole("button", { name: "Move out a level" }).click();
    await expect(wiki.pages.locator("li li")).toHaveCount(0);
    await page.getByRole("button", { name: "Move up" }).click();
    await expect(wiki.pages.getByRole("link")).toHaveText(["Onboarding", "Handbook"]);
    await page.reload();
    await expect(wiki.pages.getByRole("link")).toHaveText(["Onboarding", "Handbook"]);

    // leaving with something typed asks first
    await wiki.editButton.click();
    await wiki.titleField.fill("Starting");
    await wiki.link("Handbook").click();
    await page.getByTestId("confirm-cancel").click();
    await expect(wiki.titleField).toHaveValue("Starting");

    // someone else saves first
    await pool.query(
      `UPDATE thunderdome.wiki_page SET version = version + 1, body_html = '<p>Their first day</p>'
       WHERE title = 'Onboarding' AND wiki_id = (SELECT id FROM thunderdome.wiki WHERE project_id = $1)`,
      [projectId],
    );
    await wiki.saveButton.click();
    await expect(page.getByTestId("wiki-their-version")).toContainText("Their first day");
    await page.getByTestId("wiki-save-over").click();
    await expect(wiki.title).toHaveText("Starting");
    await expect(wiki.body).toContainText("Your first day");

    await wiki.deleteButton.click();
    await page.getByTestId("confirm-confirm").click();
    await expect(wiki.pages.getByRole("link")).toHaveText(["Handbook"]);

    // someone who can only view the project reads it
    await pool.query("UPDATE thunderdome.team_user SET role = 'VIEWER' WHERE user_id = $1", [
      user.id,
    ]);
    await wiki.goto(projectId);
    await wiki.link("Handbook").click();
    await expect(wiki.body).toContainText("How we work");
    await expect(wiki.addPageButton).toHaveCount(0);
    await expect(wiki.editButton).toHaveCount(0);
  });
});
