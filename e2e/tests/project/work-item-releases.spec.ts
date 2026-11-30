import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project releases", { tag: ["@project"] }, () => {
  test("plans a release, fills it and releases it", async ({ page, browser, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const admin = await seeder.createUser(`RA ${run}`, `release-a-${run}@thunderdome.dev`);
    const member = await seeder.createUser(`RM ${run}`, `release-m-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Release Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Release Team ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('REL', $1, $2) RETURNING id`,
      [`Release ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [projectId, admin.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const releases = `/projects/${projectId}/releases`;
    for (const [name, target] of [
      ["Version 1", "2030-01-01"],
      ["Version 2", "2030-06-01"],
    ]) {
      await page.goto(releases);
      await page.getByTestId("release-create").click();
      await page.getByRole("dialog").getByLabel("Name").fill(name);
      await page.getByRole("dialog").getByLabel("Target date").fill(target);
      await page.getByTestId("release-save").click();
      await expect(page.getByRole("link", { name })).toBeVisible();
    }

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.createButton.click();
    await items.dialog.getByLabel("Title").fill("Checkout");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await items.open("Checkout");
    const subItems = page.getByTestId("sub-items");
    const quickAdd = subItems.getByRole("textbox", { name: "New child item title" });
    await quickAdd.fill("Card form");
    await quickAdd.press("Enter");
    await expect(subItems.getByTestId("item-row")).toHaveCount(1);

    // putting the parent in offers to bring what is under it
    await page.getByTestId("item-edit").click();
    await items.dialog.getByLabel("Release").selectOption({ label: "Version 1" });
    await items.dialog.getByTestId("item-save").click();
    await page.getByTestId("release-include").click();
    await expect(subItems.getByTestId("item-release")).toHaveText("Version 1");

    // a new sub-item starts in its parent's release
    await quickAdd.fill("Receipt email");
    await quickAdd.press("Enter");
    await expect(subItems.getByTestId("item-release")).toHaveCount(2);
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("history-change").first()).toContainText("Release:");

    await page.goto(releases);
    await expect(page.getByTestId("release-row").first()).toContainText("0 of 3 done");
    await page.goto(`/projects/${projectId}/board`);
    await page.getByRole("combobox", { name: "Status of REL-2" }).selectOption({ label: "Done" });
    await expect(page.getByTestId("board-column-done").getByTestId("item-release")).toHaveText(
      "Version 1",
    );

    await page.goto(releases);
    await page.getByRole("link", { name: "Version 1" }).click();
    await expect(page.getByTestId("release-title")).toHaveText("Version 1");
    await expect(page.getByTestId("release-progress")).toContainText("1 of 3 done");
    await page.getByTestId("release-ship").click();
    await expect(page.getByText("2 items aren't done.")).toBeVisible();
    await page.getByTestId("release-ship-confirm").click();
    await expect(page.getByTestId("release-reopen")).toBeVisible();
    await expect(page.getByTestId("release-progress")).toContainText("1 of 1 done");

    await page.goto(releases);
    await expect(page.getByTestId("releases-upcoming")).toContainText("0 of 2 done");
    await expect(page.getByTestId("releases-released")).toContainText("Version 1");

    // a member fills releases but doesn't manage them
    const otherContext = await browser.newContext();
    const other = await otherContext.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(member.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.goto(releases);
    await expect(other.getByRole("link", { name: "Version 2" })).toBeVisible();
    await expect(other.getByTestId("release-create")).toHaveCount(0);
    await other.getByRole("link", { name: "Version 2" }).click();
    await expect(other.getByTestId("release-title")).toHaveText("Version 2");
    await expect(other.getByTestId("release-ship")).toHaveCount(0);
    await other.getByRole("button", { name: "Remove REL-1 from the release" }).click();
    await other.getByTestId("release-include").click();
    await expect(other.getByText("No work items in this release yet.")).toBeVisible();
    await other.getByTestId("release-add").click();
    await other.getByRole("checkbox", { name: /REL-1/ }).check();
    await other.getByTestId("release-add-selected").click();
    await expect(other.getByTestId("release-progress")).toContainText("0 of 2 done");
    await otherContext.close();

    await items.goto(projectId);
    await page.getByRole("combobox", { name: "Filter by release" }).selectOption({
      label: "No release",
    });
    await expect(page.getByText("No work items match")).toBeVisible();
  });
});
