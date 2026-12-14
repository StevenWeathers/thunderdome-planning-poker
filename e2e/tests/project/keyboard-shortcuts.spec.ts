import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project keyboard shortcuts", { tag: ["@project"] }, () => {
  test("moves about a project and works on an item without the mouse", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `k${uniqueSuffix()}`;
    const member = await seeder.createUser(`KB ${run}`, `keys-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Keys Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Keys Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('KEY', $1, $2) RETURNING id`,
      [`Keys ${run}`, team.id],
    );
    const projectId: string = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    for (const title of ["First thing", "Second thing"]) {
      await expect(items.createButton).toBeVisible();
      await page.keyboard.press("c");
      await items.dialog.getByLabel("Title").fill(title);
      await items.dialog.getByTestId("item-save").click();
      await items.dialog.waitFor({ state: "detached" });
    }
    await expect(items.rows).toHaveCount(2);

    // the list: J moves, X ticks, Escape clears, Enter opens
    await page.keyboard.press("j");
    await expect(page.getByRole("link", { name: /First thing/ })).toBeFocused();
    await page.keyboard.press("x");
    await expect(page.getByRole("status").filter({ hasText: "1 selected" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("status").filter({ hasText: "1 selected" })).toHaveCount(0);
    await page.keyboard.press("Enter");
    const title = page.getByTestId("item-title");
    await expect(title).toContainText("First thing");

    // J and K step through the list behind the dialog
    await expect(page.getByTestId("item-watch")).toBeVisible();
    await page.keyboard.press("j");
    await expect(title).toContainText("Second thing");
    await expect(page.getByTestId("item-watch")).toBeVisible();
    await page.keyboard.press("k");
    await expect(title).toContainText("First thing");

    // I assigns it to me, P goes to the priority, E to the title
    await expect(page.getByTestId("item-watch")).toBeVisible();
    await page.keyboard.press("i");
    await expect(page.getByTestId("item-assignees")).toContainText(`KB ${run}`);
    await page.keyboard.press("p");
    await expect(page.locator("#fieldPriority")).toBeFocused();
    await page.locator("#fieldPriority").blur();

    // ? lists the item's keys over its dialog
    await page.keyboard.press("?");
    const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
    await expect(help).toContainText("On an open item");
    // and is the one on top: a click on something covered fails
    await help.getByRole("button", { name: "Close modal" }).click({ trial: true });
    await page.keyboard.press("Escape");
    await expect(help).toHaveCount(0);

    // the palette acts on the open item
    await page.keyboard.press("Control+k");
    const search = page.getByRole("combobox", { name: /^Search/ });
    await search.fill("edit the title");
    await search.press("Enter");
    await expect(page.getByRole("textbox", { name: "Title" })).toBeFocused();
    await page.keyboard.press("Escape");
    await items.closeModal();

    // the board's arrows move between the cards
    await page.keyboard.press("g");
    await page.keyboard.press("b");
    await expect(page).toHaveURL(new RegExp(`/projects/${projectId}/board$`));
    await expect(page.getByTestId("board-card")).toHaveCount(2);
    await page.keyboard.press("j");
    await expect(page.getByRole("link", { name: /First thing/ })).toBeFocused();
    await page.keyboard.press("ArrowDown");
    await expect(page.getByRole("link", { name: /Second thing/ })).toBeFocused();

    await page.keyboard.press("g");
    await page.keyboard.press("l");
    await expect(page).toHaveURL(new RegExp(`/projects/${projectId}/backlog$`));
    await expect(page.getByTestId("plan-row")).toHaveCount(2);

    // a project is found by its name
    await page.keyboard.press("g");
    await page.keyboard.press("m");
    await expect(page).toHaveURL(/\/my-work$/);
    await page.keyboard.press("Control+k");
    await expect(page.getByTestId("recent-item").first()).toContainText("First thing");
    await search.fill(run);
    await page.getByTestId(`command-project-${projectId}`).click();
    await expect(page).toHaveURL(new RegExp(`/projects/${projectId}$`));

    // turned off on the profile, the single keys do nothing
    await page.goto("/profile");
    await page.getByRole("button", { name: "Edit" }).first().click();
    await page.getByText("Single key shortcuts", { exact: true }).click();
    await page.locator('form[name="updateProfile"] button[type="submit"]').click();
    await expect(page.getByText("Profile updated", { exact: true })).toBeVisible();
    await items.goto(projectId);
    await expect(items.rows).toHaveCount(2);
    await page.keyboard.press("c");
    await page.keyboard.press("j");
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page.getByRole("link", { name: /First thing/ })).not.toBeFocused();
    await page.keyboard.press("Control+k");
    await expect(search).toBeFocused();
  });
});
