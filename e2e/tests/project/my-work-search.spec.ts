import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("My work and search", { tag: ["@project"] }, () => {
  test("gathers my items across projects and finds them by their text", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `w${uniqueSuffix()}`;
    const member = await seeder.createUser(`MW ${run}`, `mywork-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Work Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Work Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const projects: string[] = [];
    for (const key of ["WEB", "OPS"]) {
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ($1, $2, $3) RETURNING id`,
        [key, `${key} ${run}`, team.id],
      );
      projects.push(rows[0].id);
    }
    const [web, ops] = projects;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    const create = async (projectId: string, title: string, assign: boolean) => {
      await items.goto(projectId);
      await items.createButton.click();
      await items.dialog.getByLabel("Title").fill(title);
      if (assign) {
        await items.dialog.getByRole("checkbox", { name: `MW ${run}` }).check();
      }
      await items.dialog.getByTestId("item-save").click();
      await items.dialog.waitFor({ state: "detached" });
    };
    await create(web, "Checkout page", true);
    await create(ops, "Nightly backups", true);
    await create(ops, "Rotate keys", false);

    // a word only a comment has
    await items.goto(ops);
    await items.openPage("Rotate keys");
    await page.getByTestId("comment-add").click();
    await page.getByRole("textbox", { name: "Comment" }).pressSequentially(`mind the ${run} vault`);
    await page.getByTestId("comment-submit").click();
    await expect(page.getByTestId("comment")).toHaveCount(1);

    await page.goto("/dashboard");
    await expect(page.getByTestId("my-work").getByTestId("found-item")).toHaveCount(2);
    await page.getByTestId("my-work").getByRole("link", { name: "View all (2)" }).click();
    await expect(page.getByRole("heading", { level: 1, name: "My work" })).toBeVisible();
    await expect(page.getByTestId("query-view-row")).toHaveCount(2);
    // everything made here was reported by the one who made it
    await page.getByTestId("query-view-select").selectOption({ label: "Reported by me" });
    await expect(page.getByTestId("query-view-row")).toHaveCount(3);

    await page.keyboard.press("Control+k");
    const search = page.getByRole("combobox", { name: "Search work items" });
    await expect(search).toBeFocused();
    await search.fill(`${run} vault`);
    const results = page.getByRole("listbox", { name: "Search work items" });
    await expect(results.getByRole("option")).toHaveCount(1);
    await expect(results).toContainText("In a comment");
    await search.press("Enter");
    await expect(page.getByTestId("item-title")).toContainText("Rotate keys");

    // the dialog leaves the page it was opened over
    await items.closeModal();
    await expect(page.getByRole("heading", { level: 1, name: "My work" })).toBeVisible();

    await page.getByTestId("item-search-open").click();
    await search.fill("checkout");
    await results.getByRole("link", { name: /Checkout page/ }).click();
    await expect(page.getByTestId("item-title")).toContainText("Checkout page");

    // the project's own search reads comments too
    await items.goto(ops);
    await page
      .getByRole("searchbox", { name: "Search key, title, reference or text" })
      .fill("vault");
    await page.keyboard.press("Enter");
    await expect(items.rows).toHaveCount(1);
    await expect(items.rows).toContainText("Rotate keys");
  });
});
