import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Wiki page sign-off", { tag: ["@project"] }, () => {
  test("a reviewer approves a page, and an edit takes the approval back", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `a${uniqueSuffix()}`;
    const signUp = async (name: string) => {
      const user = await seeder.createUser(`${name} ${run}`, `${name}-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      return user;
    };
    const author = await signUp("wikiauthor");
    const alice = await signUp("wikireviewer");
    const team = await seeder.createUserTeam(`Wiki Approval Team ${run}`, author.id);
    await seeder.addUserToTeam(alice.id, team.id, "MEMBER");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WAP', $1, $2) RETURNING id`,
      [`Wiki Approval ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    const signIn = async (email: string) => {
      await page.context().clearCookies();
      await page.goto("/");
      await page.evaluate(() => localStorage.clear());
      await login.goto();
      await login.login(email, password);
      await expect(page.locator("h1")).toContainText("Welcome back");
    };
    const status = page.getByTestId("wiki-approval").getByTestId("wiki-approval-status");

    // the author asks alice to sign the runbook off
    await signIn(author.email);
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Deploy runbook", "Step one");
    const pageUrl = page.url();
    await page.getByTestId("wiki-approval-manage").click();
    await page.getByRole("checkbox", { name: alice.name }).click();
    await page.getByTestId("wiki-approval-save").click();
    await expect(status).toContainText("Draft");
    await page.getByTestId("wiki-approval-request").click();
    await expect(status).toContainText("In review");
    await expect(wiki.treeLinks.filter({ hasText: "Deploy runbook" })).toContainText("In review");

    // alice asks for changes, with a reason, and then approves what was changed
    await signIn(alice.email);
    await page.goto(pageUrl);
    await expect(status).toContainText("In review");
    await page.getByTestId("wiki-approval-changes").click();
    await page.getByTestId("wiki-approval-comment").fill("Say how to roll back");
    await page.getByTestId("wiki-approval-submit").click();
    await expect(status).toContainText("Changes requested");

    await signIn(author.email);
    await page.goto(pageUrl);
    await expect(status).toContainText("Changes requested");
    await wiki.editButton.click();
    await wiki.bodyField.click();
    await page.keyboard.press("Control+End");
    await page.keyboard.type(" Step two: roll back");
    await wiki.saveButton.click();
    await expect(status).toContainText("In review");

    await signIn(alice.email);
    await page.goto(pageUrl);
    await page.getByTestId("wiki-approval-approve").click();
    await page.getByTestId("wiki-approval-submit").click();
    await expect(status).toContainText("Approved");
    await page.getByTestId("wiki-approval-history").locator("summary").click();
    await expect(page.getByTestId("wiki-approval-history-entry")).toHaveCount(2);

    // a later edit takes the approval back, and the page shows it changed
    await signIn(author.email);
    await page.goto(pageUrl);
    await wiki.editButton.click();
    await wiki.bodyField.click();
    await page.keyboard.press("Control+End");
    await page.keyboard.type(" Step three");
    await wiki.saveButton.click();
    await expect(status).toContainText("In review");
    await expect(page.getByTestId("wiki-approval-changed")).toBeVisible();

    // the search narrows to the pages in a state of sign-off
    await wiki.goto(projectId);
    await page.getByTestId("wiki-search-filters").click();
    await page.getByTestId("wiki-search-approval").selectOption("approved");
    await expect(page.getByTestId("wiki-search-results")).toContainText("No pages match.");
    await page.getByTestId("wiki-search-approval").selectOption("in_review");
    await expect(page.getByTestId("wiki-search-result")).toContainText("Deploy runbook");
  });
});
