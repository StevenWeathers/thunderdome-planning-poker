import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item time tracking", { tag: ["@project"] }, () => {
  test("work is logged in a dialog, read in the work log tab, changed and removed", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const user = await seeder.createUser(`TT ${run}`, `worklog-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Time Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TTK', $1, $2) RETURNING id`,
      [`Time ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Worked on");
    await items.openPage("Worked on");

    // time tracking is kept out of the item, and opened from the actions menu
    await expect(page.getByTestId("item-worklog")).toHaveCount(0);
    await page.getByTestId("item-actions").click();
    await page.getByTestId("item-log-work-action").click();
    const dialog = page.getByRole("dialog", { name: "Time tracking" });
    await expect(dialog).toBeVisible();

    // time spent is needed, and has to say hours or minutes
    await expect(page.getByTestId("item-save-worklog")).toBeDisabled();
    await page.getByLabel("Time spent").fill("90");
    await expect(page.getByTestId("item-save-worklog")).toBeDisabled();

    await page.getByLabel("Time spent").fill("1h 30m");
    await page.getByLabel("Time remaining (optional)").fill("4h");
    await page.getByRole("textbox", { name: "Work description (optional)" }).click();
    await page.keyboard.type("Pairing on the import");
    await page.getByTestId("item-save-worklog").click();

    await expect(page.getByTestId("item-worklog-total")).toHaveText("1h 30m");
    await expect(page.getByTestId("item-worklog-remaining")).toHaveText("4h");
    await expect(dialog.getByTestId("item-worklog-entry")).toHaveCount(1);
    await expect(dialog.getByTestId("item-worklog-entry")).toContainText("Pairing on the import");

    // nothing remaining is an estimate too, after another has been given
    await page.getByTestId("item-log-work").click();
    await page.getByLabel("Time spent").fill("45m");
    await page.getByLabel("Time remaining (optional)").fill("0");
    await page.getByTestId("item-save-worklog").click();
    await expect(page.getByTestId("item-worklog-total")).toHaveText("2h 15m");
    await expect(page.getByTestId("item-worklog-remaining")).toHaveText("0m");

    // cancel and log work sit side by side, and cancelling saves nothing
    await page.getByTestId("item-log-work").click();
    await page.getByLabel("Time spent").fill("10m");
    await page.getByTestId("item-cancel-worklog").click();
    await expect(page.getByTestId("item-worklog-form")).toHaveCount(0);
    await expect(page.getByTestId("item-worklog-total")).toHaveText("2h 15m");

    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);

    // the work log tab lists it, under the activity heading
    await expect(page.getByRole("heading", { name: "Activity" })).toBeVisible();
    await page.getByTestId("item-worklog-toggle").click();
    const entries = page.getByTestId("item-worklog-activity-entry");
    await expect(entries).toHaveCount(2);
    await expect(page.getByTestId("item-worklog-activity-total")).toHaveText("2h 15m");
    await expect(entries.filter({ hasText: "Pairing on the import" })).toContainText(user.name);

    // the Q key opens the dialog too, with the form ready
    await page.getByRole("heading", { name: "Activity" }).click();
    await page.keyboard.press("q");
    await expect(dialog).toBeVisible();
    await expect(page.getByLabel("Time spent")).toBeFocused();
    await page.getByTestId("item-cancel-worklog").click();

    // an entry is changed, then removed
    await dialog
      .getByTestId("item-worklog-entry")
      .filter({ hasText: "1h 30m" })
      .getByRole("button", { name: "Edit 1h 30m of work" })
      .click();
    await page.getByLabel("Time spent").fill("2h");
    await page.getByTestId("item-save-worklog").click();
    await expect(page.getByTestId("item-worklog-total")).toHaveText("2h 45m");

    await dialog.getByRole("button", { name: "Remove 2h of work" }).click();
    await expect(dialog.getByTestId("item-worklog-entry")).toHaveCount(1);
    await expect(page.getByTestId("item-worklog-total")).toHaveText("45m");

    await page.keyboard.press("Escape");
    await expect(entries).toHaveCount(1);
  });
});
