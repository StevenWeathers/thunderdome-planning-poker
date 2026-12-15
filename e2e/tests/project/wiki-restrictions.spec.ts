import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Wiki page restrictions", { tag: ["@project"] }, () => {
  test("a page restricted to some is not found by the rest of the team", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${uniqueSuffix()}`;
    const signUp = async (name: string) => {
      const user = await seeder.createUser(`${name} ${run}`, `${name}-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      return user;
    };
    const owner = await signUp("wikiowner");
    const alice = await signUp("wikialice");
    const bob = await signUp("wikibob");
    const team = await seeder.createUserTeam(`Wiki Restrict Team ${run}`, owner.id);
    await seeder.addUserToTeam(alice.id, team.id, "MEMBER");
    await seeder.addUserToTeam(bob.id, team.id, "MEMBER");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WRS', $1, $2) RETURNING id`,
      [`Wiki Restrict ${run}`, team.id],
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

    // the owner writes a page and an open one, and restricts the first to alice
    await signIn(owner.email);
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Salary bands", "Only for some");
    const restrictedUrl = page.url();
    await wiki.addPageButton.click();
    await wiki.write("Open notes", "For everyone");

    await page.goto(restrictedUrl);
    await wiki.moreMenu.click();
    await page.getByTestId("wiki-restrictions").click();
    await page.getByRole("radio", { name: "Only the people chosen below" }).first().click();
    await page.getByRole("checkbox", { name: `Let in ${alice.name}` }).click();
    await page.getByTestId("wiki-restriction-save").click();
    await expect(page.getByTestId("wiki-page-restricted")).toBeVisible();
    await expect(wiki.treeLinks.filter({ hasText: "Salary bands" })).toBeVisible();

    // alice is let in, and sees it marked
    await signIn(alice.email);
    await page.goto(restrictedUrl);
    await expect(wiki.title).toContainText("Salary bands");
    await expect(page.getByTestId("wiki-page-restricted")).toBeVisible();
    await expect(wiki.treeLinks).toHaveText(["Salary bands", "Open notes"]);

    // bob doesn't find it in the tree, by its address or by search
    await signIn(bob.email);
    await wiki.goto(projectId);
    await expect(wiki.treeLinks).toHaveText(["Open notes"]);
    await page.goto(restrictedUrl);
    await expect(page.getByTestId("wiki-missing")).toBeVisible();
    await expect(wiki.title).toHaveCount(0);

    // the owner lifts it, and bob finds it
    await signIn(owner.email);
    await page.goto(restrictedUrl);
    await wiki.moreMenu.click();
    await page.getByTestId("wiki-restrictions").click();
    await page.getByRole("radio", { name: "Everyone who can open the wiki" }).click();
    await page.getByTestId("wiki-restriction-save").click();
    await expect(page.getByTestId("wiki-page-restricted")).toHaveCount(0);
    await signIn(bob.email);
    await wiki.goto(projectId);
    await expect(wiki.treeLinks).toHaveText(["Salary bands", "Open notes"]);
  });

  test("a page restricted to those who may change it is read by the rest", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `e${uniqueSuffix()}`;
    const signUp = async (name: string) => {
      const user = await seeder.createUser(`${name} ${run}`, `${name}-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      return user;
    };
    const owner = await signUp("wikiedowner");
    const bob = await signUp("wikiedbob");
    const team = await seeder.createUserTeam(`Wiki Edit Team ${run}`, owner.id);
    await seeder.addUserToTeam(bob.id, team.id, "MEMBER");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WRE', $1, $2) RETURNING id`,
      [`Wiki Edit ${run}`, team.id],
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

    await signIn(owner.email);
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Policy", "Settled text");
    const pageUrl = page.url();
    await wiki.moreMenu.click();
    await page.getByTestId("wiki-restrictions").click();
    await page.getByRole("radio", { name: "Only the people chosen below" }).nth(1).click();
    await page.getByTestId("wiki-restriction-save").click();
    await expect(wiki.editButton).toBeVisible();

    await signIn(bob.email);
    await page.goto(pageUrl);
    await expect(wiki.body).toContainText("Settled text");
    await expect(page.getByTestId("wiki-page-read-only")).toBeVisible();
    await expect(wiki.editButton).toHaveCount(0);
    await expect(wiki.addSubpageButton).toHaveCount(0);
  });
});
