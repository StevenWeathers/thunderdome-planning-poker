import { expect, test, nodeBUrl } from "./fixtures";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Wiki live editing across two instances", { tag: ["@cluster"] }, () => {
  test.setTimeout(90 * 1000);

  test("two people on different instances write a page together and a late joiner is caught up", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const users = [];
    for (const name of ["Ada", "Grace", "Linus"]) {
      const user = await seeder.createUser(
        `${name} ${run}`,
        `${name.toLowerCase()}-${run}@thunderdome.dev`,
      );
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      users.push(user);
    }
    const team = await seeder.createUserTeam(`Cluster Live Team ${run}`, users[0].id);
    await seeder.addUserToTeam(users[1].id, team.id);
    await seeder.addUserToTeam(users[2].id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WCL', $1, $2) RETURNING id`,
      [`Cluster Live ${run}`, team.id],
    );

    // Ada is on the first instance, Grace and Linus on the second
    // each in a browser of their own, as they would sign in as one another otherwise
    const contexts = [
      await browser.newContext({ baseURL: nodeBUrl }),
      await browser.newContext({ baseURL: nodeBUrl }),
    ];
    const pages = [page, await contexts[0].newPage(), await contexts[1].newPage()];
    for (const [index, each] of pages.entries()) {
      const login = new LoginPage(each);
      await login.goto();
      await login.login(users[index].email, password);
      await expect(each.locator("h1")).toContainText("Welcome back");
    }
    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Runbook", bodyHtml: "<p>Saved text</p>" },
    });
    const pageId = (await made.json()).data.id;

    const [ada, grace, linus] = pages.map((each) => new ProjectWikiPage(each));
    await ada.goto(rows[0].id, pageId);
    await ada.editButton.click();
    await expect(ada.bodyField).toContainText("Saved text");
    await ada.bodyField.click();
    await page.keyboard.press("ControlOrMeta+End");
    await page.keyboard.type(" from Ada");

    // Grace's instance starts her from what Ada typed on the other, and each sees the other
    await grace.goto(rows[0].id, pageId);
    await grace.editButton.click();
    await expect(grace.bodyField).toHaveText("Saved text from Ada");
    await expect(page.getByTestId("wiki-live")).toContainText(users[1].name);
    await expect(pages[1].getByTestId("wiki-live")).toContainText(users[0].name);

    await grace.bodyField.click();
    await pages[1].keyboard.press("ControlOrMeta+End");
    await pages[1].keyboard.type(" and Grace");
    await expect(ada.bodyField).toHaveText("Saved text from Ada and Grace");

    // joining later on either instance gives the same document, not a second copy of the page
    await linus.goto(rows[0].id, pageId);
    await linus.editButton.click();
    await expect(linus.bodyField).toHaveText("Saved text from Ada and Grace");
    await expect(page.getByTestId("wiki-live")).toContainText(users[2].name);

    await ada.saveButton.click();
    await expect(ada.body).toHaveText("Saved text from Ada and Grace");
    await expect(pages[1].getByText(`${users[0].name} saved this page.`)).toBeVisible();
    await Promise.all(contexts.map((each) => each.close()));
  });
});
