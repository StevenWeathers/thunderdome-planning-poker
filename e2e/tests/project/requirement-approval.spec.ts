import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Requirement sign-off", { tag: ["@project"] }, () => {
  test("a reviewer approves a requirement, and an edit takes the approval back", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${uniqueSuffix()}`;
    const signUp = async (name: string) => {
      const user = await seeder.createUser(`${name} ${run}`, `${name}-${run}@thunderdome.dev`);
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      return user;
    };
    const author = await signUp("reqauthor");
    const alice = await signUp("reqreviewer");
    const team = await seeder.createUserTeam(`Requirement Approval Team ${run}`, author.id);
    await seeder.addUserToTeam(alice.id, team.id, "MEMBER");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id, requirement_approval)
		VALUES ('RAP', $1, $2, true) RETURNING id`,
      [`Requirement Approval ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    const signIn = async (email: string) => {
      await page.context().clearCookies();
      await page.goto("/");
      await page.evaluate(() => localStorage.clear());
      await login.goto();
      await login.login(email, password);
      await expect(page.locator("h1")).toContainText("Welcome back");
    };
    const status = page.getByTestId("wiki-approval").getByTestId("wiki-approval-status");

    // the author asks alice to sign a requirement off
    await signIn(author.email);
    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Sign in with a passkey", { type: "Requirement" });
    await items.create("Plain task", { type: "Task" });
    await items.openPage("Sign in with a passkey");
    const itemUrl = page.url();
    await page.getByTestId("wiki-approval-manage").click();
    await page.getByRole("checkbox", { name: alice.name }).click();
    await page.getByTestId("wiki-approval-save").click();
    await expect(status).toContainText("Draft");
    await page.getByTestId("wiki-approval-request").click();
    await expect(status).toContainText("In review");

    // other work has no sign-off
    await items.goto(projectId);
    await items.openPage("Plain task");
    await expect(page.getByTestId("wiki-approval")).toHaveCount(0);

    // alice asks for changes, with a reason
    await signIn(alice.email);
    await page.goto(itemUrl);
    await expect(status).toContainText("In review");
    await page.getByTestId("wiki-approval-changes").click();
    await page.getByTestId("wiki-approval-comment").fill("Say what happens without a device");
    await page.getByTestId("wiki-approval-submit").click();
    await expect(status).toContainText("Changes requested");

    // the author changes the requirement, which asks alice again
    await signIn(author.email);
    await page.goto(itemUrl);
    await expect(status).toContainText("Changes requested");
    await page.getByTestId("item-title-edit").click();
    await page.getByRole("textbox", { name: "Title" }).fill("Sign in with a passkey or a code");
    await page.getByTestId("item-title-save").click();
    await expect(status).toContainText("In review");

    await signIn(alice.email);
    await page.goto(itemUrl);
    await page.getByTestId("wiki-approval-approve").click();
    await page.getByTestId("wiki-approval-submit").click();
    await expect(status).toContainText("Approved");
    await page.getByTestId("wiki-approval-history").locator("summary").click();
    await expect(page.getByTestId("wiki-approval-history-entry")).toHaveCount(2);

    // the list narrows to a state of sign-off
    await items.goto(projectId);
    await page.getByTestId("item-filter-approval").selectOption("approved");
    await expect(items.row("Sign in with a passkey or a code")).toBeVisible();
    await expect(items.row("Plain task")).toHaveCount(0);
    await page.getByTestId("item-filter-approval").selectOption("draft");
    await expect(items.row("Sign in with a passkey or a code")).toHaveCount(0);
  });
});
