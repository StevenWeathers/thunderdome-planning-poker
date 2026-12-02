import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item archive", { tag: ["@project"] }, () => {
  test("archives an item with what is under it and restores it", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `a${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const member = await seeder.createUser(`AM ${run}`, `archive-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Archive Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Archive Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('ARC', $1, $2) RETURNING id`,
      [`Archive ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.createButton.click();
    await items.dialog.getByLabel("Title").fill("Checkout");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await items.openPage("Checkout");
    const subItems = page.getByTestId("sub-items");
    await page.getByTestId("item-add-child").click();
    await subItems.getByRole("textbox", { name: "New child item title" }).fill("Card form");
    await subItems.getByRole("textbox", { name: "New child item title" }).press("Enter");
    await expect(subItems.getByTestId("item-row")).toHaveCount(1);

    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-archive").click();
    await page.getByTestId("confirm-confirm").click();
    await expect(page.getByTestId("item-archived")).toBeVisible();
    await expect(page.getByTestId("item-title-edit")).toBeHidden();
    await expect(subItems.getByTestId("item-row")).toHaveCount(1);
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("history-change").first()).toContainText("Archived the item");

    await items.goto(rows[0].id);
    await expect(page.getByText("No work items yet.")).toBeVisible();
    await page.getByRole("combobox", { name: "Active or archived" }).selectOption({
      label: "Archived items",
    });
    await expect(items.rows).toHaveCount(2);

    // the child waits for its parent
    await items.openPage("Card form");
    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-restore").click();
    await expect(page.getByText("Restore ARC-1 first")).toBeVisible();

    await page.getByRole("link", { name: "ARC-1", exact: true }).first().click();
    await expect(page.getByTestId("item-title")).toContainText("Checkout");
    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-restore").click();
    await expect(page.getByTestId("item-title-edit")).toBeVisible();
    await expect(page.getByTestId("item-archived")).toBeHidden();

    await items.goto(rows[0].id);
    await expect(items.rows).toHaveCount(2);
  });
});
