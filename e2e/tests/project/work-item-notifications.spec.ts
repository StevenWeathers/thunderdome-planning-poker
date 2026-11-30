import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item notifications", { tag: ["@project"] }, () => {
  test("mentions someone, who is notified and follows the replies", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `n${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const author = await seeder.createUser(`Ann ${run}`, `notify-a-${run}@thunderdome.dev`);
    const reader = await seeder.createUser(`Bo ${run}`, `notify-b-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [author.id, reader.id],
    ]);
    const org = await seeder.createOrganization(`Notify Org ${run}`, author.id);
    const team = await seeder.createOrgTeam(`Notify Team ${run}`, org.id);
    await seeder.addUserToTeam(author.id, team.id);
    await seeder.addUserToTeam(reader.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('NOT', $1, $2) RETURNING id`,
      [`Notify ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(author.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.createButton.click();
    await items.dialog.getByLabel("Title").fill("Sign in page");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await items.openPage("Sign in page");
    // the creator watches it
    await expect(page.getByTestId("item-watch")).toHaveText("Stop watching");

    await page.getByTestId("comment-add").click();
    const editor = page.getByRole("textbox", { name: "Comment" });
    await editor.pressSequentially("Can you check this, @Bo");
    await page.getByRole("option", { name: `Bo ${run}` }).click();
    await page.getByTestId("comment-submit").click();
    await expect(page.getByTestId("comment-content").locator("[data-mention]")).toHaveText(
      `@Bo ${run}`,
    );

    const otherContext = await browser.newContext();
    const other = await otherContext.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(reader.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.getByTestId("user-notifications").click();
    const dialog = other.getByRole("dialog", { name: "Notifications" });
    await expect(dialog).toContainText(`Ann ${run} mentioned you`);
    await dialog.getByRole("link", { name: /NOT-1 Sign in page/ }).click();
    await expect(other.getByTestId("item-title")).toContainText("Sign in page");
    // being mentioned started them watching
    await expect(other.getByTestId("item-watch")).toHaveText("Stop watching");

    const comment = other.getByTestId("comment").first();
    await comment.getByRole("button", { name: "Reply" }).click();
    await other.getByRole("textbox", { name: "Reply" }).pressSequentially("Looks good");
    await other.getByTestId("comment-submit").click();
    await expect(other.getByTestId("comment")).toHaveCount(2);

    await page.reload();
    await page.getByTestId("user-notifications").click();
    await expect(page.getByRole("dialog", { name: "Notifications" })).toContainText(
      `Bo ${run} replied to your comment`,
    );

    // after stopping, a status change says nothing
    await other.getByTestId("item-watch").click();
    await expect(other.getByTestId("item-watch")).toHaveText("Watch");
    await page.goto(`/projects/${projectId}/board`);
    await page.getByRole("combobox", { name: "Status of NOT-1" }).selectOption({ label: "Done" });
    await expect(page.getByTestId("board-column-done").getByTestId("board-card")).toBeVisible();
    // the item is still open over the page it was opened from
    await expect(other.getByTestId("item-modal")).toBeVisible();
    await other.goto("/dashboard");
    await other.getByTestId("user-notifications").click();
    await expect(other.getByRole("dialog", { name: "Notifications" })).not.toContainText(
      "changed the status",
    );
    await otherContext.close();
  });
});
