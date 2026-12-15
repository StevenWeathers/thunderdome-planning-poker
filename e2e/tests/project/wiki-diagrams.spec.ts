import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Wiki diagrams and math", { tag: ["@project"] }, () => {
  test("are written in Markdown and in rich text, and drawn for readers", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${uniqueSuffix()}`;
    const user = await seeder.createUser(`WD ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Diagram Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WDG', $1, $2) RETURNING id`,
      [`Diagrams ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const markdown = [
      "```mermaid",
      "flowchart LR",
      "  A[Plan] --> B[Ship]",
      "```",
      "",
      "```math",
      "x = \\frac{a}{b}",
      "```",
      "",
      "Energy is $E = mc^2$ and a_b and c_d stay words, costing $5 and $6.",
    ].join("\n");
    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Design", format: "markdown", markdown },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);

    // drawn in the page
    await expect(wiki.body.locator('[data-drawn="diagram"] svg')).toBeVisible();
    await expect(wiki.body.locator('[data-drawn="diagram"]')).toContainText("Plan");
    await expect(wiki.body.locator('[data-drawn="equation"] .katex-display')).toBeVisible();
    await expect(wiki.body.locator('p [data-drawn="equation"] .katex')).toHaveCount(1);
    await expect(wiki.body).toContainText("a_b and c_d stay words, costing $5 and $6.");

    // and kept as text through rich text
    await wiki.editButton.click();
    await page.getByTestId("wiki-mode-rich").click();
    await expect(wiki.bodyField.locator('[data-language="mermaid"]')).toContainText("flowchart LR");
    // a diagram being written is drawn beside it
    await wiki.bodyField.locator('[data-language="mermaid"]').click();
    await expect(page.getByTestId("drawn-preview").locator("svg")).toBeVisible();

    // a new one, from the slash menu
    await wiki.bodyField.locator("p", { hasText: "Energy" }).click();
    await page.keyboard.press("End");
    await page.keyboard.press("Enter");
    await page.keyboard.type("/diagram");
    await page.keyboard.press("Enter");
    await expect(wiki.bodyField.locator('[data-language="mermaid"]')).toHaveCount(2);
    await wiki.saveButton.click();
    await expect(wiki.body.locator('[data-drawn="diagram"] svg')).toHaveCount(2);

    // what cannot be drawn says so in place
    await wiki.editButton.click();
    await page.getByTestId("wiki-mode-markdown").click();
    await page.getByTestId("wiki-markdown").fill("```mermaid\nnot a diagram\n```");
    await wiki.saveButton.click();
    await expect(wiki.body.locator('[data-drawn="error"]')).toContainText("Can’t be drawn");
    await expect(wiki.body.locator('[data-drawn="error"] pre')).toHaveText("not a diagram");
  });
});
