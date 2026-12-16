import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Wiki decision records", { tag: ["@project"] }, () => {
  test("a record is written from the template, replaced by a newer one and found in the log", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${uniqueSuffix()}`;
    const owner = await seeder.createUser(
      `wikidecider ${run}`,
      `wikidecider-${run}@thunderdome.dev`,
    );
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [owner.id]);
    const team = await seeder.createUserTeam(`Wiki Decisions Team ${run}`, owner.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WDR', $1, $2) RETURNING id`,
      [`Wiki Decisions ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(owner.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    const oldTitle = `Use a single database ${run}`;
    const newTitle = `Use one database per service ${run}`;
    await wiki.goto(projectId);

    // the template has the sections of a record, and the page is numbered when saved
    await page.getByTestId("wiki-template-select").selectOption({ label: "Decision record (ADR)" });
    await expect(wiki.bodyField).toContainText("Options considered");
    await wiki.titleField.fill(oldTitle);
    await wiki.saveButton.click();
    await expect(wiki.title).toHaveText(oldTitle);
    await expect(page.getByTestId("wiki-decision-number")).toHaveText("ADR-1");
    await expect(page.getByTestId("wiki-decision-badge")).toHaveText("Proposed");

    // accepting it dates it
    await page.getByTestId("wiki-decision-edit").click();
    await page.getByTestId("wiki-decision-status").selectOption("accepted");
    await page.getByTestId("wiki-decision-save").click();
    await expect(page.getByTestId("wiki-decision-badge")).toHaveText("Accepted");
    await expect(page.getByTestId("wiki-decision-date")).toBeVisible();

    // a newer record replaces it, which shows on both
    await page.getByTestId("wiki-decisions-link").click();
    await page.getByTestId("wiki-decision-new").click();
    await wiki.titleField.fill(newTitle);
    await wiki.saveButton.click();
    await expect(page.getByTestId("wiki-decision-number")).toHaveText("ADR-2");
    await page.getByTestId("wiki-decision-edit").click();
    await page.getByTestId("wiki-decision-status").selectOption("accepted");
    await page.getByTestId("wiki-decision-supersedes").selectOption({ label: `ADR-1 ${oldTitle}` });
    await page.getByTestId("wiki-decision-save").click();
    await expect(page.getByRole("link", { name: `ADR-1 ${oldTitle}` })).toBeVisible();

    await page.getByRole("link", { name: `ADR-1 ${oldTitle}` }).click();
    await expect(wiki.title).toHaveText(oldTitle);
    await expect(page.getByTestId("wiki-decision-badge")).toHaveText("Superseded");
    await expect(page.getByTestId("wiki-decision-superseded")).toContainText(`ADR-2 ${newTitle}`);

    // the log lists both, and is narrowed by status
    await page.getByTestId("wiki-decisions-link").click();
    await expect(page.getByTestId("wiki-decision-row")).toHaveCount(2);
    await page.getByTestId("wiki-decision-filter-status").selectOption("superseded");
    await expect(page.getByTestId("wiki-decision-row")).toHaveCount(1);
    await expect(page.getByTestId("wiki-decision-row")).toContainText(oldTitle);
  });
});
