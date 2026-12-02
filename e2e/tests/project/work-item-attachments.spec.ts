import { expect, test } from "@fixtures/test-setup";
import type { Page } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

// the server only accepts attachments where files are kept in a directory or a bucket, as the app is run in CI
test.describe("Project work item attachments", { tag: ["@project"] }, () => {
  const signIn = async (page: Page, email: string) => {
    const login = new LoginPage(page);
    await login.goto();
    await login.login(email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
  };

  test("a file is attached, downloaded by a teammate and removed", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const first = await seeder.createUser(`AA ${run}`, `attach-a-${run}@thunderdome.dev`);
    const second = await seeder.createUser(`AB ${run}`, `attach-b-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [first.id, second.id],
    ]);
    const team = await seeder.createUserTeam(`Attach Team ${run}`, first.id);
    await seeder.addUserToTeam(second.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('ATT', $1, $2) RETURNING id`,
      [`Attachments ${run}`, team.id],
    );

    await signIn(page, first.email);
    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Needs a file");
    await items.openPage("Needs a file");

    const itemUrl = page.url();
    const section = page.getByTestId("item-attachments");
    await expect(section).toContainText("Drop files here");

    // a type that isn't allowed is refused before it is sent
    await page.getByTestId("item-attachment-input").setInputFiles({
      name: "logo.svg",
      mimeType: "image/svg+xml",
      buffer: Buffer.from("<svg xmlns='http://www.w3.org/2000/svg'/>"),
    });
    await expect(page.getByText("Only PNG, JPG").first()).toBeVisible();
    await expect(section.getByTestId("item-attachment")).toHaveCount(0);

    // so is a file that isn't what its name says, which the server finds out
    await page.getByTestId("item-attachment-input").setInputFiles({
      name: "fake.pdf",
      mimeType: "application/pdf",
      buffer: Buffer.from("this is not a pdf"),
    });
    await expect(section.getByTestId("item-attachment")).toHaveCount(0);

    await page.getByTestId("item-attachment-input").setInputFiles({
      name: "notes.txt",
      mimeType: "text/plain",
      buffer: Buffer.from("Steps to reproduce\n1. Open the page"),
    });
    const row = section.getByTestId("item-attachment");
    await expect(row).toHaveCount(1);
    await expect(row).toContainText("notes.txt");
    await expect(row).toContainText(first.name);
    await expect(section).toContainText("used in this project");

    // it is in the history
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByText("Attached: notes.txt")).toBeVisible();

    // a teammate downloads it, as a file and never to be shown
    const context = await browser.newContext();
    const other = await context.newPage();
    await signIn(other, second.email);
    await other.goto(page.url());
    const theirs = other.getByTestId("item-attachments");
    await expect(theirs.getByTestId("item-attachment")).toContainText("notes.txt");
    const download = await other.request.get(
      await theirs
        .getByRole("link", { name: "notes.txt" })
        .evaluate((link: HTMLAnchorElement) => link.href),
    );
    expect(download.status()).toBe(200);
    expect(download.headers()["content-disposition"]).toContain("attachment");
    expect(download.headers()["x-content-type-options"]).toBe("nosniff");
    expect(await download.text()).toContain("Steps to reproduce");

    // only the one who attached it, or an admin, can remove it
    await expect(theirs.getByRole("button", { name: "Remove notes.txt" })).toHaveCount(0);
    await context.close();

    // clicking it downloads the file, from the dialog too, and leaves the page and the dialog where they are
    const download1 = page.waitForEvent("download");
    await row.getByRole("link", { name: "notes.txt" }).click();
    expect((await download1).suggestedFilename()).toBe("notes.txt");
    expect(page.url()).toBe(itemUrl);

    await items.goto(rows[0].id);
    await items.open("Needs a file");
    const download2 = page.waitForEvent("download");
    await items.modal.getByRole("link", { name: "notes.txt" }).click();
    expect((await download2).suggestedFilename()).toBe("notes.txt");
    await expect(items.modal).toBeVisible();
    await items.modal.getByTestId("item-full-page").click();
    await expect(items.modal).toHaveCount(0);

    await row.getByRole("button", { name: "Remove notes.txt" }).click();
    await expect(section.getByTestId("item-attachment")).toHaveCount(0);
    // the page was opened again since, so the history is behind its tab
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByText("Removed attachment: notes.txt")).toBeVisible();
  });
});
