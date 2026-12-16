import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Wiki questions", { tag: ["@project"] }, () => {
  test("a teammate answers, the asker accepts, and the answer becomes a page", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `q${uniqueSuffix()}`;
    const signUp = async (name: string) => {
      const user = await seeder.createUser(`${name} ${run}`, `${name}-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      return user;
    };
    const asker = await signUp("wikiasker");
    const helper = await signUp("wikihelper");
    const team = await seeder.createUserTeam(`Wiki Questions Team ${run}`, asker.id);
    await seeder.addUserToTeam(helper.id, team.id, "MEMBER");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WQA', $1, $2) RETURNING id`,
      [`Wiki Questions ${run}`, team.id],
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
    const title = `How do we roll back ${run}?`;

    // the asker asks, and it is listed as unanswered
    await signIn(asker.email);
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await page.getByTestId("wiki-questions-link").click();
    await page.getByTestId("wiki-question-ask").click();
    await page.getByTestId("wiki-question-title").fill(title);
    await page.getByTestId("wiki-question-submit").click();
    await expect(page.getByTestId("wiki-question-heading")).toHaveText(title);
    const questionUrl = page.url();
    await page.getByTestId("wiki-question-back").click();
    await page.getByTestId("wiki-question-filter-unanswered").click();
    await expect(page.getByTestId("wiki-question-row")).toContainText(title);

    // a teammate answers it, and votes on nothing of their own
    await signIn(helper.email);
    await page.goto(questionUrl);
    await expect(page.getByTestId("wiki-question-heading")).toHaveText(title);
    await page.getByTestId("wiki-answer-form").getByRole("textbox").click();
    await page.keyboard.type("Redeploy the previous tag");
    await page.getByRole("button", { name: "Post answer" }).click();
    await expect(page.getByTestId("wiki-answer")).toContainText("Redeploy the previous tag");
    await expect(page.getByTestId("wiki-answer-vote")).toBeDisabled();

    // the asker is told, accepts the answer, and puts it in the wiki
    await signIn(asker.email);
    await page.goto(questionUrl);
    await expect(page.getByTestId("wiki-answer")).toContainText("Redeploy the previous tag");
    await page.getByTestId("wiki-answer-vote").click();
    await expect(page.getByTestId("wiki-answer-votes")).toHaveText("1");
    await page.getByTestId("wiki-answer-accept").click();
    await expect(page.getByTestId("wiki-answer")).toHaveAttribute("data-accepted", "true");
    await page.getByTestId("wiki-answer-promote").click();
    await page.getByTestId("wiki-promote-title").fill(`Rolling back ${run}`);
    await page.getByTestId("wiki-promote-submit").click();
    await expect(page.getByTestId("wiki-answer-promoted")).toContainText(`Rolling back ${run}`);
    await page.getByTestId("wiki-answer-promoted").click();
    await expect(wiki.title).toHaveText(`Rolling back ${run}`);
    await expect(wiki.body).toContainText("Redeploy the previous tag");
  });
});
