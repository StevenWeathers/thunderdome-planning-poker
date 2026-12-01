import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item basics", { tag: ["@project"] }, () => {
  test("sub-items, labels and a reporter from the organization", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `s${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const member = await seeder.createUser(`SM ${run}`, `basics-${run}@thunderdome.dev`);
    // in the organization, without access to the team's project
    const colleague = await seeder.createUser(
      `SC ${run}`,
      `basics-colleague-${run}@thunderdome.dev`,
    );
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [member.id, colleague.id],
    ]);
    const org = await seeder.createOrganization(`Basics Org ${run}`, member.id);
    await seeder.addUserToOrg(colleague.id, org.id);
    const team = await seeder.createOrgTeam(`Basics Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BAS', $1, $2) RETURNING id`,
      [`Basics ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.createButton.click();
    await items.dialog.getByLabel("Title").fill("Checkout");
    await expect(items.dialog.getByRole("combobox", { name: "Reporter" })).toHaveValue(member.name);
    await items.dialog.getByRole("combobox", { name: "Reporter" }).click();
    await items.dialog.getByRole("combobox", { name: "Reporter" }).fill(`SC ${run}`);
    await items.dialog.getByRole("option", { name: colleague.name }).click();
    await items.dialog.getByLabel("Labels").fill("payments");
    await items.dialog.getByLabel("Labels").press("Enter");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await expect(items.row("Checkout").getByTestId("item-label")).toHaveText("payments");

    await items.openPage("Checkout");
    await expect(page.getByRole("combobox", { name: "Reporter" })).toHaveValue(colleague.name);

    const subItems = page.getByTestId("sub-items");
    await page.getByTestId("item-add-child").click();
    await subItems.getByRole("textbox", { name: "New child item title" }).fill("Card form");
    await subItems.getByRole("textbox", { name: "New child item title" }).press("Enter");
    await expect(subItems.getByTestId("item-row")).toHaveCount(1);

    await page.getByTestId("item-child-details").click();
    await expect(
      items.dialog.getByLabel("Type", { exact: true }).locator("option:checked"),
    ).toHaveText("Sub-task");
    await expect(items.dialog.getByLabel("Parent").locator("option:checked")).toContainText(
      "BAS-1",
    );
    await items.dialog.getByLabel("Title").fill("Receipt email");
    await items.dialog.getByLabel("Status", { exact: true }).selectOption({ label: "Done" });
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await expect(subItems.getByTestId("item-row")).toHaveCount(2);
    await expect(subItems).toContainText("1 of 2 done");

    // a label typed in other capitals is the same label
    await items.goto(rows[0].id);
    await items.createButton.click();
    await items.dialog.getByLabel("Title").fill("Refunds");
    await items.dialog.getByLabel("Labels").fill("PAYMENTS");
    await items.dialog.getByLabel("Labels").press("Enter");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await expect(items.row("Refunds").getByTestId("item-label")).toHaveText("payments");

    await page.getByRole("combobox", { name: "All labels" }).selectOption({ label: "payments" });
    await expect(items.rows).toHaveCount(2);
  });
});
