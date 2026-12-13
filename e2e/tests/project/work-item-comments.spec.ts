import { expect, test } from "@fixtures/test-setup";
import type { Page } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";
// an 8 by 8 pixel PNG
const redSquare = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAEklEQVR4nGP4z8CAFWEXHbQSACj/P8Fu7N9hAAAAAElFTkSuQmCC",
  "base64",
);

test.describe("Project work item comments", { tag: ["@project"] }, () => {
  const signIn = async (page: Page, email: string) => {
    const login = new LoginPage(page);
    await login.goto();
    await login.login(email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
  };

  // write in the editor that just opened, which takes the cursor once loaded
  const write = async (page: Page, name: string, text: string) => {
    const box = page.getByRole("textbox", { name, exact: true });
    await expect(box).toBeFocused();
    await page.keyboard.type(text);
  };

  test("two people discuss an item", async ({ page, browser, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const first = await seeder.createUser(`CA ${run}`, `comment-a-${run}@thunderdome.dev`);
    const second = await seeder.createUser(`CB ${run}`, `comment-b-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [first.id, second.id],
    ]);
    const team = await seeder.createUserTeam(`Comment Team ${run}`, first.id);
    await seeder.addUserToTeam(second.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('COM', $1, $2) RETURNING id`,
      [`Comments ${run}`, team.id],
    );

    await signIn(page, first.email);
    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("Discuss me");
    await items.openPage("Discuss me");

    await page.getByTestId("comment-add").click();
    await write(page, "Comment", "Here is a screenshot");
    await page.getByRole("button", { name: "Insert image" }).click();
    await page.getByLabel("Image description").fill("A red square");
    await page.getByLabel("Image file").setInputFiles({
      name: "square.png",
      mimeType: "image/png",
      buffer: redSquare,
    });
    await expect(page.getByRole("img", { name: "A red square" })).toBeVisible();
    await page.getByTestId("comment-submit").click();
    await expect(page.getByTestId("comment-editor")).toHaveCount(0);
    const itemUrl = page.url();

    const context = await browser.newContext();
    const other = await context.newPage();
    await signIn(other, second.email);
    await other.goto(itemUrl);
    const theirs = other.getByRole("article", { name: `Comment by ${first.name}` });
    await expect(theirs).toContainText("Here is a screenshot");
    const image = theirs.getByRole("img", { name: "A red square" });
    await expect.poll(() => image.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBe(8);
    await expect(theirs.getByRole("button", { name: "Edit" })).toHaveCount(0);
    await expect(theirs.getByRole("button", { name: "Delete" })).toHaveCount(0);

    await theirs.getByRole("button", { name: "Reply" }).click();
    await write(other, "Reply", "I can reproduce it");
    await other.getByRole("button", { name: "Post reply" }).click();
    const reply = other.getByRole("article", { name: `Comment by ${second.name}` });
    await expect(reply).toContainText("I can reproduce it");
    await expect(reply.getByRole("button", { name: "Reply" })).toHaveCount(0);

    // a reply sits in from the comment it answers, so that the thread reads as one
    const parentBox = await theirs.boundingBox();
    const replyBox = await reply.boundingBox();
    expect(replyBox!.x - parentBox!.x).toBeGreaterThanOrEqual(24);
    await expect(other.getByTestId("comment-replies")).toHaveCount(1);

    await reply.getByRole("button", { name: "Edit" }).click();
    await write(other, "Comment", " too");
    await other.getByRole("button", { name: "Update Comment" }).click();
    await expect(reply).toContainText("edited");
    await context.close();

    // deleting the comment keeps the reply to it
    await page.reload();
    await page
      .getByRole("article", { name: `Comment by ${first.name}` })
      .getByRole("button", { name: "Delete" })
      .click();
    await page.getByTestId("confirm-confirm").click();
    await expect(page.getByRole("article", { name: "This comment was deleted." })).toBeVisible();
    await expect(page.getByRole("article", { name: `Comment by ${second.name}` })).toContainText(
      "I can reproduce it",
    );
  });
});

test.describe("Project work item comment reactions", { tag: ["@project"] }, () => {
  test("a teammate reacts to a comment and takes it back, and an archived item's stay as they were", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${uniqueSuffix()}`;
    const first = await seeder.createUser(`RA ${run}`, `react-a-${run}@thunderdome.dev`);
    const second = await seeder.createUser(`RB ${run}`, `react-b-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [first.id, second.id],
    ]);
    const team = await seeder.createUserTeam(`React Team ${run}`, first.id);
    await seeder.addUserToTeam(second.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('REA', $1, $2) RETURNING id`,
      [`Reactions ${run}`, team.id],
    );

    const signIn = async (target: Page, email: string) => {
      const login = new LoginPage(target);
      await login.goto();
      await login.login(email, password);
      await expect(target.locator("h1")).toContainText("Welcome back");
    };

    await signIn(page, first.email);
    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.create("React to me");
    await items.openPage("React to me");
    await page.getByTestId("comment-add").click();
    const box = page.getByRole("textbox", { name: "Comment", exact: true });
    await expect(box).toBeFocused();
    await page.keyboard.type("Ship it?");
    await page.getByTestId("comment-submit").click();
    await expect(page.getByTestId("comment-editor")).toHaveCount(0);
    const itemUrl = page.url();

    const context = await browser.newContext();
    const other = await context.newPage();
    await signIn(other, second.email);
    await other.goto(itemUrl);
    const theirs = other.getByRole("article", { name: `Comment by ${first.name}` });
    await expect(theirs).toContainText("Ship it?");

    await theirs.getByTestId("comment-reaction-picker-toggle").click();
    await theirs.getByTestId("reaction-picker-option-thumbsup").click();
    const thumbs = theirs.getByTestId("reaction-thumbsup");
    await expect(thumbs).toContainText("1");
    await expect(thumbs).toHaveAttribute("title", second.name);

    // the author sees it, with who it is from, and reacts too
    await page.reload();
    const mine = page.getByRole("article", { name: `Comment by ${first.name}` });
    await expect(mine.getByTestId("reaction-thumbsup")).toContainText("1");
    await expect(mine.getByTestId("reaction-thumbsup")).toHaveAttribute("title", second.name);
    await mine.getByTestId("reaction-thumbsup").click();
    await expect(mine.getByTestId("reaction-thumbsup")).toContainText("2");

    // choosing one's own again takes it back
    await other.reload();
    await theirs.getByTestId("reaction-thumbsup").click();
    await expect(theirs.getByTestId("reaction-thumbsup")).toContainText("1");
    await page.reload();
    await expect(mine.getByTestId("reaction-thumbsup")).toContainText("1");

    // an archived item's comments show their reactions and take no more
    await pool.query(
      `UPDATE thunderdome.project_item SET archived_at = now() WHERE project_id = $1`,
      [rows[0].id],
    );
    await page.reload();
    await expect(mine.getByTestId("reaction-thumbsup")).toBeDisabled();
    await expect(mine.getByTestId("comment-reaction-picker-toggle")).toBeDisabled();
    await context.close();
  });
});
