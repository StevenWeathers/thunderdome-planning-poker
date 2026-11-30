import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item links", { tag: ["@project"] }, () => {
  test("links items across projects, giving only the key to those who can't open one", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `l${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    // one works in both teams, the other only in the first
    const both = await seeder.createUser(`LB ${run}`, `links-both-${run}@thunderdome.dev`);
    const one = await seeder.createUser(`LO ${run}`, `links-one-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [both.id, one.id],
    ]);
    const org = await seeder.createOrganization(`Links Org ${run}`, both.id);
    const projects: string[] = [];
    for (const key of ["WEB", "API"]) {
      const team = await seeder.createOrgTeam(`${key} Team ${run}`, org.id);
      await seeder.addUserToTeam(both.id, team.id);
      if (key === "WEB") {
        await seeder.addUserToTeam(one.id, team.id);
      }
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ($1, $2, $3) RETURNING id`,
        [key, `${key} ${run}`, team.id],
      );
      projects.push(rows[0].id);
    }
    const [web, api] = projects;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(both.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    const create = async (projectId: string, title: string) => {
      await items.goto(projectId);
      await items.createButton.click();
      await items.dialog.getByLabel("Title").fill(title);
      await items.dialog.getByTestId("item-save").click();
      await items.dialog.waitFor({ state: "detached" });
    };
    // the run makes the title unique across the database the search reaches
    await create(api, `Token endpoint ${run}`);
    await create(web, "Sign in page");
    await items.openPage("Sign in page");

    await page.getByTestId("item-add-link").click();
    await page.getByRole("combobox", { name: "Link type" }).selectOption({ label: "Blocked by" });
    await page.getByRole("combobox", { name: "Item to link" }).fill(run);
    await page.getByRole("option", { name: new RegExp(`API-1 Token endpoint ${run}`) }).click();

    const links = page.getByTestId("item-links");
    await expect(links.getByTestId("item-links-blockedBy").getByTestId("item-link")).toContainText(
      "API-1",
    );
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("history-change").first()).toContainText("Linked:");
    const webItem = page.url();

    await items.goto(web);
    await expect(items.rows.getByTestId("item-blocked")).toBeVisible();
    await page.goto(webItem.replace(/\/items\/.*$/, "/board"));
    await expect(page.getByTestId("board-card").getByTestId("item-blocked")).toBeVisible();

    // someone who can't open the other project learns the key and no more
    const otherContext = await browser.newContext();
    const other = await otherContext.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(one.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.goto(webItem);
    await expect(other.getByTestId("item-add-link")).toBeVisible();
    const row = other.getByTestId("item-link");
    await expect(row).toContainText("API-1");
    await expect(row.getByRole("link")).toHaveCount(0);
    await expect(row.getByRole("button")).toHaveCount(0);
    await other.getByTestId("item-history-toggle").click();
    await expect(other.getByTestId("history-change").first()).toContainText("API-1");
    await expect(other.getByText(`Token endpoint ${run}`)).toHaveCount(0);
    await expect(other.getByText(`API ${run}`)).toHaveCount(0);
    const otherItems = new ProjectItemsPage(other);
    await otherItems.goto(web);
    await expect(otherItems.rows.getByTestId("item-blocked")).toBeVisible();
    await otherContext.close();

    // the link reads the other way round from the other project
    await page.goto(webItem);
    await links.getByRole("link", { name: /API-1/ }).click();
    await expect(page.getByTestId("item-title")).toContainText("Token endpoint");
    await expect(links.getByTestId("item-links-blocks").getByTestId("item-link")).toContainText(
      "WEB-1",
    );

    await page.getByRole("button", { name: "Remove link to WEB-1" }).click();
    await expect(page.getByTestId("item-link")).toHaveCount(0);
    await items.goto(web);
    await expect(items.rows).toHaveCount(1);
    await expect(page.getByTestId("item-blocked")).toHaveCount(0);
  });
});
