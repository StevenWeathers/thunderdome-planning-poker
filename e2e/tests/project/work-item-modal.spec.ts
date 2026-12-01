import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item dialog", { tag: ["@project"] }, () => {
  test("opens over the page, edits in place and expands to a page", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const member = await seeder.createUser(`DM ${run}`, `dialog-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Dialog Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Dialog Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('DLG', $1, $2) RETURNING id`,
      [`Dialog ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Checkout");
    await items.create("Search");

    const board = `/projects/${projectId}/board`;
    await page.goto(board);
    await page.getByTestId("board-card").getByRole("link", { name: "Checkout" }).click();
    await expect(items.modal.getByTestId("item-title")).toContainText("DLG-1 Checkout");
    await expect(page).toHaveURL(new RegExp(`${board}\\?item=`));

    // changed where they are, and the board behind follows
    await items.modal
      .getByRole("combobox", { name: "Status", exact: true })
      .selectOption({ label: "Done" });
    await expect(page.getByTestId("board-column-done").getByTestId("board-card")).toHaveCount(1);
    const points = items.modal.getByRole("textbox", { name: "Story points" });
    await points.fill("5");
    await points.press("Enter");
    await items.modal.getByTestId("item-description-edit").click();
    await items.modal.getByRole("textbox", { name: "Description" }).pressSequentially("By card");
    await items.modal.getByTestId("item-description-save").click();
    await expect(items.modal.getByTestId("item-description")).toHaveText("By card");

    // the address brings the item back, and Back closes it
    await page.reload();
    await expect(items.modal.getByRole("textbox", { name: "Story points" })).toHaveValue("5");
    await page.goto(board);
    await page.getByTestId("board-card").getByRole("link", { name: "Search" }).click();
    await expect(items.modal.getByTestId("item-title")).toContainText("Search");
    await page.goBack();
    await expect(items.modal).toBeHidden();
    await expect(page).toHaveURL(board);

    // unsaved typing is asked about before Escape throws it away
    await page.getByTestId("board-card").getByRole("link", { name: "Search" }).click();
    await items.modal.getByTestId("item-title-edit").click();
    await items.modal.getByRole("textbox", { name: "Title", exact: true }).fill("Search results");
    await page.getByRole("button", { name: "Close modal" }).click();
    await expect(page.getByText("Discard your unsaved changes?")).toBeVisible();
    await page.getByTestId("confirm-confirm").click();
    await expect(items.modal).toBeHidden();

    await page.getByTestId("board-card").getByRole("link", { name: "Checkout" }).click();
    await items.modal.getByTestId("item-full-page").click();
    await expect(items.modal).toBeHidden();
    await expect(page).toHaveURL(new RegExp(`/projects/${projectId}/items/[0-9a-f-]{36}$`));
    await expect(items.itemTitle).toContainText("DLG-1 Checkout");
    await expect(page.getByTestId("item-description")).toHaveText("By card");

    const question = page.getByText("Discard your unsaved changes?");
    const title = page.getByRole("textbox", { name: "Title", exact: true });
    const typeTitle = async () => {
      await page.getByTestId("item-title-edit").click();
      await title.fill("Checkout flow");
    };

    // the item's page asks before its links or the browser's buttons take the typing away
    const itemPage = page.url();
    await typeTitle();
    await page.getByRole("link", { name: "Work items", exact: true }).first().click();
    await expect(question).toBeVisible();
    await page.getByTestId("confirm-cancel").click();
    await page.goBack();
    await expect(question).toBeVisible();
    await expect(page).toHaveURL(itemPage);
    await expect(title).toHaveValue("Checkout flow");
    await page.getByTestId("confirm-confirm").click();
    await expect(page).toHaveURL(new RegExp(`${board}\\?item=`));

    // and so does the dialog on Back
    await expect(items.modal.getByTestId("item-title")).toContainText("Checkout");
    await typeTitle();
    await page.goBack();
    await expect(question).toBeVisible();
    await expect(title).toHaveValue("Checkout flow");
    await page.getByTestId("confirm-confirm").click();
    await expect(items.modal).toBeHidden();
    await expect(page).toHaveURL(board);

    // reloading is left to the browser to ask about
    await page.getByTestId("board-card").getByRole("link", { name: "Checkout" }).click();
    await typeTitle();
    const asked = page.waitForEvent("dialog");
    // never finishes, as staying is chosen
    page.evaluate(() => window.location.reload()).catch(() => {});
    const dialog = await asked;
    expect(dialog.type()).toBe("beforeunload");
    await dialog.dismiss();
    await expect(title).toHaveValue("Checkout flow");
  });
});
