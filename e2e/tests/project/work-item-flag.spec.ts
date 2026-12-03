import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item flags", { tag: ["@project"] }, () => {
  test("an item is flagged with a reason, found by the filter and cleared", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const user = await seeder.createUser(`FL ${run}`, `flag-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Flag Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FLG', $1, $2) RETURNING id`,
      [`Flags ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Stuck item");
    await items.create("Fine item");
    await items.openPage("Stuck item");

    // a reason is asked for, but not needed, in a dialog opened from the actions menu
    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-flag-action").click();
    await expect(page.getByRole("dialog", { name: "Flag item" })).toBeVisible();
    await expect(page.getByTestId("item-flag-save")).toBeEnabled();
    await page.getByLabel("Why does this item need attention? (optional)").fill("Waiting on legal");
    await page.getByTestId("item-flag-save").click();
    // a small flag icon by the title tells of it, rather than a banner
    await expect(page.getByTestId("item-flag")).toHaveAttribute(
      "aria-label",
      "Flagged: Waiting on legal",
    );

    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-flag-action").click();
    await page.getByLabel("Why does this item need attention? (optional)").fill("Legal said no");
    await page.getByTestId("item-flag-save").click();
    await expect(page.getByTestId("item-flag")).toHaveAttribute(
      "aria-label",
      "Flagged: Legal said no",
    );

    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByText("Flagged: Waiting on legal")).toBeVisible();
    await expect(page.getByText("Changed flag: Legal said no")).toBeVisible();

    // the list shows the badge, and the filter leaves out the item that isn't flagged
    await items.goto(rows[0].id);
    await expect(page.getByTestId("item-flagged")).toHaveCount(1);
    await expect(page.getByText("Fine item")).toBeVisible();
    await page.getByLabel("Flag", { exact: true }).selectOption("true");
    await expect(page.getByText("Stuck item")).toBeVisible();
    await expect(page.getByText("Fine item")).toHaveCount(0);

    await items.openPage("Stuck item");
    // the icon opens a dialog to clear the flag, with a reason for it
    await page.getByTestId("item-flag").click();
    await page.getByLabel("Why is the flag being cleared? (optional)").fill("Legal agreed");
    await page.getByTestId("item-flag-clear").click();
    await expect(page.getByTestId("item-flag")).toHaveCount(0);
    await page.getByTestId("item-actions").click();
    await expect(page.getByTestId("item-flag-action")).toHaveText("Flag item");
    await page.keyboard.press("Escape");
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByText("Cleared flag: Legal agreed")).toBeVisible();
  });
});
