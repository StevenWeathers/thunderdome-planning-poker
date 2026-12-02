import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item web links", { tag: ["@project"] }, () => {
  test("a web link is added, followed and removed", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const user = await seeder.createUser(`WL ${run}`, `weblink-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Web Link Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WLK', $1, $2) RETURNING id`,
      [`Web links ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Has links");
    await items.openPage("Has links");

    const section = page.getByTestId("item-web-links");
    await page.getByTestId("item-add-web-link").click();

    // script can't be put in a link
    await page.getByLabel("Address").fill("javascript:alert(1)");
    await page.getByTestId("item-save-web-link").click();
    await expect(section.getByTestId("item-web-link")).toHaveCount(0);

    await page.getByLabel("Address").fill("https://example.com/design/1");
    await page.getByLabel("Title (optional)").fill("Design");
    await page.getByTestId("item-save-web-link").click();

    const row = section.getByTestId("item-web-link");
    await expect(row).toHaveCount(1);
    await expect(row.getByRole("link", { name: "Design" })).toHaveAttribute(
      "href",
      "https://example.com/design/1",
    );
    await expect(row.getByRole("link", { name: "Design" })).toHaveAttribute("target", "_blank");
    await expect(row).toContainText(user.name);

    // without a title the site's name is used, and the same address is not added twice
    await page.getByTestId("item-add-web-link").click();
    await page.getByLabel("Address").fill("https://example.com/design/1");
    await page.getByTestId("item-save-web-link").click();
    await expect(page.getByText("This item already has that web link.").first()).toBeVisible();
    await page.getByLabel("Address").fill("https://github.com/org/repo/pull/3");
    await page.getByTestId("item-save-web-link").click();
    await expect(row).toHaveCount(2);
    await expect(section.getByRole("link", { name: "github.com", exact: true })).toBeVisible();

    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByText("Added web link: Design")).toBeVisible();

    await row.first().getByRole("button", { name: "Remove Design" }).click();
    await expect(row).toHaveCount(1);
    await expect(page.getByText("Removed web link: Design")).toBeVisible();
  });
});
