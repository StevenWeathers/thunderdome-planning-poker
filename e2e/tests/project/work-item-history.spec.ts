import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item history", { tag: ["@project"] }, () => {
  test("records edits and shows who made them", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `h${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const member = await seeder.createUser(`HM ${run}`, `history-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`History Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`History Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('HIS', $1, $2) RETURNING id`,
      [`History ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.createButton.click();
    await items.dialog.getByLabel("Title").fill("Checkout");
    const description = items.dialog.getByRole("textbox", { name: "Description" });
    await description.click();
    await description.pressSequentially("Pay by card");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await items.open("Checkout");

    const history = page.getByTestId("item-history");
    const changes = history.getByTestId("history-change");
    await page.getByTestId("item-history-toggle").click();
    await expect(changes).toHaveCount(1);
    await expect(changes).toContainText("Created the item");

    // saving again without touching anything records nothing, the description included
    await page.getByTestId("item-edit").click();
    await expect(description).toContainText("Pay by card");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });

    await page.getByTestId("item-edit").click();
    await items.dialog.getByLabel("Title").fill("Checkout flow");
    await items.dialog.getByLabel("Status", { exact: true }).selectOption({ label: "Done" });
    await items.dialog.getByLabel("Labels").fill("payments");
    await items.dialog.getByLabel("Labels").press("Enter");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });

    // the open history follows the item
    await expect(changes).toHaveCount(2);
    const latest = changes.first();
    await expect(latest).toContainText(member.name);
    await expect(latest.getByRole("listitem")).toHaveCount(3);
    await expect(latest).toContainText(/Status:\s*Not started\s*to\s*Done/);
    await expect(latest).toContainText(/Title:\s*Checkout\s*to\s*Checkout flow/);
    await expect(latest).toContainText(/Labels:\s*added payments/);
    await expect(history).not.toContainText("Description updated");
  });
});
