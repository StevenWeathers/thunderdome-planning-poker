import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project dependency graph", { tag: ["@project"] }, () => {
  test("draws the chain behind an item, its critical path and who blocks a card", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${uniqueSuffix()}`;
    const user = await seeder.createUser(`DG ${run}`, `deps-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const org = await seeder.createOrganization(`Deps Org ${run}`, user.id);
    const team = await seeder.createOrgTeam(`Deps Team ${run}`, org.id);
    await seeder.addUserToTeam(user.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('DEP', $1, $2) RETURNING id`,
      [`Deps ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    const create = async (title: string) => {
      await items.goto(projectId);
      await items.createButton.click();
      await items.dialog.getByLabel("Title").fill(title);
      await items.dialog.getByTestId("item-save").click();
      await items.dialog.waitFor({ state: "detached" });
    };
    await create("Design the schema");
    await create("Build the API");
    await create("Ship the app");

    // the schema blocks the API, which blocks the app
    const blockedBy = async (title: string, blockerKey: string) => {
      await items.goto(projectId);
      await items.openPage(title);
      await page.getByTestId("item-add-link").click();
      await page.getByRole("combobox", { name: "Link type" }).selectOption({ label: "Blocked by" });
      await page.getByRole("combobox", { name: "Item to link" }).fill(blockerKey);
      await page.getByRole("option", { name: new RegExp(`${blockerKey} `) }).click();
      await expect(page.getByTestId("item-links-blockedBy")).toContainText(blockerKey);
    };
    await blockedBy("Build the API", "DEP-1");
    await blockedBy("Ship the app", "DEP-2");

    await test.step("a blocked item names what holds it up", async () => {
      await items.goto(projectId);
      await expect(items.rows.getByTestId("item-blocked").first()).toContainText("Blocked by DEP-");
    });

    await test.step("the page draws the chain and its critical path", async () => {
      await page.goto(`/projects/${projectId}/dependencies`);
      await expect(page.getByTestId("dependency-node")).toHaveCount(3);
      await expect(page.getByTestId("dependency-edge")).toHaveCount(2);
      const path = page.getByTestId("dependency-critical-path");
      await expect(path).toContainText("DEP-1");
      await expect(path).toContainText("DEP-3");
      await expect(path).toContainText("3 items in a row");
      await expect(page.getByTestId("dependency-top-blockers")).toContainText("Blocks 2");
      await expect(page.getByTestId("dependency-cycles")).toContainText("No cycles.");
    });

    await test.step("filters hide what does not match", async () => {
      await page.getByTestId("dependency-type").selectOption({ index: 1 });
      await expect(page.getByTestId("dependency-node")).toHaveCount(3);
      await page.getByTestId("dependency-type").selectOption({ index: 0 });
    });

    await test.step("a single item gives its chain from the item page", async () => {
      await items.goto(projectId);
      await items.openPage("Build the API");
      await page.getByTestId("item-dependency-graph").click();
      await expect(page).toHaveURL(/scope=item/);
      await expect(page.getByTestId("dependency-item-scope")).toContainText("Chains of DEP-2");
      await expect(page.getByTestId("dependency-node")).toHaveCount(3);
      await page.getByRole("button", { name: "Show the whole project" }).click();
      await expect(page).not.toHaveURL(/scope=item/);
    });

    await test.step("opens an item from the graph", async () => {
      await page.getByTestId("dependency-node").filter({ hasText: "DEP-1" }).click();
      await expect(items.modal).toBeVisible();
      await expect(items.modal.getByTestId("item-title")).toContainText("Design the schema");
    });
  });
});
