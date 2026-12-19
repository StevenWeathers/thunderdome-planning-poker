import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { pathToFileURL } from "node:url";
import { crc32, inflateRawSync } from "node:zlib";
import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// a single black pixel, a real image as the browser reads it before sending it
const pixel = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==",
  "base64",
);

// writes the files of a zip into a folder, read from its central directory, which has the sizes a streamed zip lacks
// beside each file
function unzip(zip: Buffer, dir: string) {
  const end = zip.lastIndexOf(Buffer.from([0x50, 0x4b, 0x05, 0x06]));
  let at = zip.readUInt32LE(end + 16);
  for (let left = zip.readUInt16LE(end + 10); left > 0; left--) {
    const method = zip.readUInt16LE(at + 10);
    const size = zip.readUInt32LE(at + 20);
    const nameLength = zip.readUInt16LE(at + 28);
    const name = zip.toString("utf8", at + 46, at + 46 + nameLength);
    const local = zip.readUInt32LE(at + 42);
    const start = local + 30 + zip.readUInt16LE(local + 26) + zip.readUInt16LE(local + 28);
    const data = zip.subarray(start, start + size);
    const path = join(dir, name);
    mkdirSync(dirname(path), { recursive: true });
    writeFileSync(path, method === 0 ? data : inflateRawSync(data));
    at += 46 + nameLength + zip.readUInt16LE(at + 30) + zip.readUInt16LE(at + 32);
  }
}

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project wiki", { tag: ["@project"] }, () => {
  test("pages are cloned beside themselves and moved to any place in the tree", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const user = await seeder.createUser(`WC ${run}`, `wiki-clone-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Clone Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WCL', $1, $2) RETURNING id`,
      [`Wiki Clone ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");
    await wiki.addSubpageButton.click();
    await wiki.write("Onboarding", "Your first day");
    await wiki.addPageButton.click();
    await wiki.write("Decisions", "What we decided");
    await expect(wiki.treeLinks).toHaveText(["Handbook", "Onboarding", "Decisions"]);

    // the copy follows the page, with those below it
    await wiki.link("Handbook").click();
    await wiki.clone("Copy of Handbook", true);
    await expect(wiki.body).toContainText("How we work");
    await expect(wiki.treeLinks).toHaveText([
      "Handbook",
      "Onboarding",
      "Copy of Handbook",
      "Onboarding",
      "Decisions",
    ]);

    // a page goes under a page far from it, last among the pages there
    await wiki.link("Decisions").click();
    await wiki.moveTo("Handbook");
    await expect(wiki.treeLinks).toHaveText([
      "Handbook",
      "Onboarding",
      "Decisions",
      "Copy of Handbook",
      "Onboarding",
    ]);
    await page.reload();
    await expect(wiki.treeLinks).toHaveText([
      "Handbook",
      "Onboarding",
      "Decisions",
      "Copy of Handbook",
      "Onboarding",
    ]);

    // and back to the top
    await wiki.moveTo();
    await expect(wiki.treeLinks).toHaveText([
      "Handbook",
      "Onboarding",
      "Copy of Handbook",
      "Onboarding",
      "Decisions",
    ]);
  });

  test("the wiki, or a page with its subpages, is exported as a zip of Markdown", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `e${uniqueSuffix()}`;
    const user = await seeder.createUser(`WE ${run}`, `wiki-export-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Export Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WEX', $1, $2) RETURNING id`,
      [`Wiki Export ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");
    await wiki.addSubpageButton.click();
    await wiki.write("Onboarding", "Your first day");
    await wiki.addPageButton.click();
    await wiki.write("Decisions", "What we decided");

    // the names of the files are in the zip as they are, whatever is done to what is in them
    const names = (zip: Buffer) =>
      Array.from(zip.toString("latin1").matchAll(/[\w ]+(?:\/[\w ]+)?\.md/g)).map(
        (found) => found[0],
      );

    const whole = await page.request.get(`/api/projects/${projectId}/wiki/export`);
    expect(whole.status()).toBe(200);
    expect(whole.headers()["content-type"]).toBe("application/zip");
    expect(whole.headers()["content-disposition"]).toContain("wiki.zip");
    const wholeNames = names(await whole.body());
    expect(wholeNames).toContain("Handbook.md");
    expect(wholeNames).toContain("Handbook/Onboarding.md");
    expect(wholeNames).toContain("Decisions.md");

    await wiki.link("Handbook").click();
    await wiki.moreMenu.click();
    const download = page.waitForEvent("download");
    await wiki.exportPageLink.click();
    const saved = await download;
    expect(saved.suggestedFilename()).toBe("Handbook.zip");
    const savedNames = names(readFileSync((await saved.path()) as string));
    expect(savedNames).toContain("Handbook/Onboarding.md");
    expect(savedNames).not.toContain("Decisions.md");
  });

  test("the wiki is exported as a zip for Notion or Confluence, with a summary of what is left out", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `n${uniqueSuffix()}`;
    const user = await seeder.createUser(`WN ${run}`, `wiki-notion-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Notion Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WNC', $1, $2) RETURNING id`,
      [`Wiki Notion ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");
    await wiki.addSubpageButton.click();
    await wiki.write("Onboarding", "Your first day");

    // the names of the files are in the zip as they are, whatever is done to what is in them
    const names = (zip: Buffer, ext: string) =>
      Array.from(
        zip.toString("latin1").matchAll(new RegExp(`[\\w -]+(?:/[\\w ]+)?\\.${ext}`, "g")),
      ).map((found) => found[0]);

    const notion = await page.request.get(`/api/projects/${projectId}/wiki/export?format=notion`);
    expect(notion.status()).toBe(200);
    expect(notion.headers()["content-disposition"]).toContain("wiki-notion.zip");
    const notionNames = names(await notion.body(), "md");
    expect(notionNames).toContain("Handbook.md");
    expect(notionNames).toContain("Handbook/Onboarding.md");
    expect(notionNames).toContain("_export-summary.md");

    const confluence = await page.request.get(
      `/api/projects/${projectId}/wiki/export?format=confluence`,
    );
    expect(confluence.status()).toBe(200);
    const confluenceNames = names(await confluence.body(), "html");
    // one folder of pages, as Confluence's importer reads a space, without the tree
    expect(confluenceNames).toContain("wiki/Handbook.html");
    expect(confluenceNames).toContain("wiki/Onboarding.html");
    expect(confluenceNames).toContain("wiki/Export summary.html");

    const unknown = await page.request.get(`/api/projects/${projectId}/wiki/export?format=onenote`);
    expect(unknown.status()).toBe(400);

    await wiki.link("Handbook").click();
    await wiki.moreMenu.click();
    const download = page.waitForEvent("download");
    await wiki.exportPageConfluenceLink.click();
    expect((await download).suggestedFilename()).toBe("Handbook-confluence.zip");
  });
  test("a page tree is exported as a static HTML site that works without the app", async ({
    page,
    testDatabase,
  }, testInfo) => {
    const { seeder, pool } = testDatabase;
    const run = `h${uniqueSuffix()}`;
    const user = await seeder.createUser(`WH ${run}`, `wiki-site-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Site Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WHT', $1, $2) RETURNING id`,
      [`Wiki Site ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");
    await wiki.editButton.click();
    await page.getByRole("button", { name: "Insert image" }).click();
    await page
      .getByLabel("Image file")
      .setInputFiles({ name: "pixel.png", mimeType: "image/png", buffer: pixel });
    await expect(page.getByRole("img", { name: "pixel" })).toHaveAttribute(
      "src",
      /\/wiki\/files\//,
    );
    await wiki.saveButton.click();
    await expect(wiki.body.getByRole("img", { name: "pixel" })).toBeVisible();
    await wiki.addSubpageButton.click();
    await wiki.write("Onboarding", "Your first day");

    const whole = await page.request.get(`/api/projects/${projectId}/wiki/export?format=html`);
    expect(whole.status()).toBe(200);
    expect(whole.headers()["content-disposition"]).toContain("wiki-html.zip");

    await wiki.link("Handbook").click();
    await wiki.moreMenu.click();
    const download = page.waitForEvent("download");
    await wiki.exportPageSiteLink.click();
    const saved = await download;
    expect(saved.suggestedFilename()).toBe("Handbook-html.zip");

    // the site is read from disk, as someone without the app would, and asks nothing of any server
    const site = testInfo.outputPath("site");
    unzip(readFileSync((await saved.path()) as string), site);
    const requests: string[] = [];
    page.on("request", (request) => requests.push(request.url()));
    await page.goto(pathToFileURL(join(site, "index.html")).href);
    await expect(page.locator("body")).toHaveCSS("display", "flex");
    await page.getByRole("link", { name: "Handbook" }).click();
    await expect(page.getByRole("img", { name: "pixel" })).toHaveJSProperty("naturalWidth", 1);
    await page.getByRole("link", { name: "Onboarding" }).click();
    await expect(page.getByRole("heading", { name: "Onboarding" })).toBeVisible();
    await expect(page.getByText("Your first day")).toBeVisible();
    await page
      .getByRole("navigation", { name: "Breadcrumbs" })
      .getByRole("link", { name: "Handbook" })
      .click();
    await expect(page.getByText("How we work")).toBeVisible();
    expect(requests.filter((url) => !url.startsWith("file:"))).toEqual([]);
  });

  test("a page is cloned to the wiki of its team, then moved there", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `x${uniqueSuffix()}`;
    const user = await seeder.createUser(`WX ${run}`, `wiki-transfer-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Transfer Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WXF', $1, $2) RETURNING id`,
      [`Wiki Transfer ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");

    // a clone leaves the page where it is, and is told who else can read it
    await wiki.organizeMenu.click();
    await wiki.transferButton.click();
    await page.getByTestId("wiki-transfer-target").filter({ hasText: team.name }).click();
    await expect(page.getByTestId("wiki-transfer-wider")).toBeVisible();
    await page.getByTestId("wiki-transfer-submit").click();
    await expect(page).toHaveURL(new RegExp(`/team/${team.id}/wiki/`));
    await expect(wiki.title).toHaveText("Handbook");
    await expect(wiki.body).toContainText("How we work");
    await wiki.goto(projectId);
    await expect(wiki.treeLinks).toHaveText(["Handbook"]);

    // a move takes it from there
    await wiki.link("Handbook").click();
    await wiki.transferTo(team.name, true);
    await expect(page).toHaveURL(new RegExp(`/team/${team.id}/wiki/`));
    await expect(wiki.treeLinks).toHaveText(["Handbook", "Handbook"]);
    await wiki.goto(projectId);
    await expect(wiki.treeLinks).toHaveCount(0);
  });

  test("pages are written, nested, saved over and deleted", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `w${uniqueSuffix()}`;
    const user = await seeder.createUser(`WK ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WIKI', $1, $2) RETURNING id`,
      [`Wiki ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await expect(wiki.pages).toContainText("No pages yet.");

    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");
    await expect(wiki.body).toContainText("How we work");

    // an image, which the wiki keeps and serves
    await wiki.editButton.click();
    await page.getByRole("button", { name: "Insert image" }).click();
    await page
      .getByLabel("Image file")
      .setInputFiles({ name: "pixel.png", mimeType: "image/png", buffer: pixel });
    const picture = page.getByRole("img", { name: "pixel" });
    await expect(picture).toHaveAttribute(
      "src",
      new RegExp(`/api/projects/${projectId}/wiki/files/`),
    );
    await wiki.saveButton.click();
    await expect(wiki.body.getByRole("img", { name: "pixel" })).toHaveJSProperty("naturalWidth", 1);

    await wiki.addSubpageButton.click();
    await wiki.write("Onboarding", "Your first day");
    await expect(wiki.pages.locator("li li")).toHaveText("Onboarding");

    // out to the top level, and ahead of the page it was under
    await wiki.organizeMenu.click();
    await page.getByRole("button", { name: "Move out a level" }).click();
    await expect(wiki.pages.locator("li li")).toHaveCount(0);
    await wiki.organizeMenu.click();
    await page.getByRole("button", { name: "Move up" }).click();
    await expect(wiki.treeLinks).toHaveText(["Onboarding", "Handbook"]);
    await page.reload();
    await expect(wiki.treeLinks).toHaveText(["Onboarding", "Handbook"]);

    // leaving with something typed asks first
    await wiki.editButton.click();
    await wiki.titleField.fill("Starting");
    await wiki.link("Handbook").click();
    await page.getByTestId("confirm-cancel").click();
    await expect(wiki.titleField).toHaveValue("Starting");

    // someone else saves first, keeping that version as a save does
    await pool.query(
      `WITH saved AS (
         UPDATE thunderdome.wiki_page SET version = version + 1, body_html = '<p>Their first day</p>'
         WHERE title = 'Onboarding' AND wiki_id = (SELECT id FROM thunderdome.wiki WHERE project_id = $1)
         RETURNING id, version, title, body_html
       )
       INSERT INTO thunderdome.wiki_page_version (page_id, version, title, body_html)
       SELECT id, version, title, body_html FROM saved`,
      [projectId],
    );
    await wiki.saveButton.click();
    await expect(page.getByTestId("wiki-their-version")).toContainText("Their first day");
    await page.getByTestId("wiki-save-over").click();
    await expect(wiki.title).toHaveText("Starting");
    await expect(wiki.body).toContainText("Your first day");

    await wiki.moreMenu.click();
    await wiki.deleteButton.click();
    await page.getByTestId("confirm-confirm").click();
    await expect(wiki.treeLinks).toHaveText(["Handbook"]);

    // the deleted page comes back from the trash, with its history
    await wiki.pages.getByRole("link", { name: "Trash" }).click();
    await expect(page.getByTestId("wiki-trashed")).toContainText("Starting");
    await page.getByTestId("wiki-restore").click();
    await expect(wiki.title).toHaveText("Starting");
    await expect(wiki.treeLinks).toHaveText(["Starting", "Handbook"]);

    await page.getByTestId("wiki-history-open").click();
    await expect(page.getByTestId("wiki-version")).toHaveCount(3);
    await expect(page.getByTestId("wiki-diff")).toContainText("Your first day");
    await page.getByTestId("wiki-version").filter({ hasText: "Version 1 " }).click();
    await page.getByTestId("wiki-restore-version").click();
    await expect(wiki.title).toHaveText("Onboarding");
    await expect(wiki.body).toContainText("Your first day");

    // deleted for good
    await wiki.moreMenu.click();
    await wiki.deleteButton.click();
    await page.getByTestId("confirm-confirm").click();
    await wiki.pages.getByRole("link", { name: "Trash" }).click();
    await page.getByTestId("wiki-purge").click();
    await page.getByTestId("confirm-confirm").click();
    await expect(page.getByTestId("wiki-trash")).toContainText("The trash is empty.");

    // someone who can only view the project reads it
    await pool.query("UPDATE thunderdome.team_user SET role = 'VIEWER' WHERE user_id = $1", [
      user.id,
    ]);
    await wiki.goto(projectId);
    await wiki.link("Handbook").click();
    await expect(wiki.body).toContainText("How we work");
    await expect(wiki.body.getByRole("img", { name: "pixel" })).toHaveJSProperty("naturalWidth", 1);
    await expect(wiki.addPageButton).toHaveCount(0);
    await expect(wiki.editButton).toHaveCount(0);
  });
});

test.describe("Markdown wiki pages", { tag: ["@project"] }, () => {
  test("are written, previewed, switched to rich text, imported and downloaded", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `wm${uniqueSuffix()}`;
    const user = await seeder.createUser(`WM ${run}`, `wiki-md-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Markdown Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WMD', $1, $2) RETURNING id`,
      [`Markdown ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Release plan");
    await page.getByTestId("wiki-mode-markdown").click();
    const source =
      "## Steps\n\n- [x] tag\n- [ ] announce\n\n| Who | What |\n|---|---|\n| Sam | build |\n";
    await page.getByTestId("wiki-markdown").fill(source);

    const preview = page.getByTestId("wiki-preview");
    await page.getByTestId("wiki-view-split").click();
    await expect(preview.getByRole("heading", { name: "Steps" })).toBeVisible();
    await expect(preview.getByRole("cell", { name: "Sam" })).toBeVisible();

    await wiki.saveButton.click();
    await expect(wiki.title).toHaveText("Release plan");
    await expect(wiki.body.getByRole("heading", { name: "Steps" })).toBeVisible();
    await expect(wiki.body.locator('li[aria-checked="true"]')).toHaveText("tag");

    // the file is the source as it was written
    const [, ownerId, sourceId] = new URL(page.url()).pathname.match(
      /projects\/([^/]+)\/wiki\/([^/]+)/,
    )!;
    const download = await page.request.get(
      `/api/projects/${ownerId}/wiki/pages/${sourceId}/markdown`,
    );
    expect(await download.text()).toBe(source);
    expect(download.headers()["content-disposition"]).toContain("Release plan.md");

    // into rich text and back without a change, the source is as it was
    await wiki.editButton.click();
    await expect(page.getByTestId("wiki-markdown")).toHaveValue(source);
    await page.getByTestId("wiki-mode-rich").click();
    await expect(wiki.bodyField.getByRole("cell", { name: "Sam" })).toBeVisible();
    await page.getByTestId("wiki-mode-markdown").click();
    await expect(page.getByTestId("wiki-markdown")).toHaveValue(source);

    // written as rich text, it is saved as rich text, keeping the list and table
    await page.getByTestId("wiki-mode-rich").click();
    await wiki.bodyField.getByRole("heading", { name: "Steps" }).click();
    await page.keyboard.press("End");
    await page.keyboard.type(" to release");
    await wiki.saveButton.click();
    await expect(wiki.body.getByRole("heading", { name: "Steps to release" })).toBeVisible();
    await expect(wiki.body.locator('li[aria-checked="true"]')).toHaveText("tag");
    await expect(wiki.body.getByRole("cell", { name: "build" })).toBeVisible();
    const saved = await pool.query(
      "SELECT format, markdown FROM thunderdome.wiki_page WHERE title = 'Release plan' AND wiki_id IN (SELECT id FROM thunderdome.wiki WHERE project_id = $1)",
      [projectId],
    );
    expect(saved.rows[0]).toEqual({ format: "rich", markdown: "" });

    await page.getByLabel("Markdown file").setInputFiles({
      name: "Meeting notes.md",
      mimeType: "text/markdown",
      buffer: Buffer.from("# Monday\n\n**Decided:** ship it.\n"),
    });
    await expect(wiki.title).toHaveText("Meeting notes");
    await expect(wiki.body.getByRole("heading", { name: "Monday" })).toBeVisible();
  });
});

// files need the server to keep them in a directory or a bucket, as the app is run in CI
test.describe("Wiki files", { tag: ["@project"] }, () => {
  test("are added to pages in either mode and downloaded", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `wf${uniqueSuffix()}`;
    const user = await seeder.createUser(`WF ${run}`, `wiki-files-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Files Team ${run}`, user.id);

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await page.goto(`/team/${team.id}/wiki`);
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Runbook");
    await wiki.bodyField.click();
    await page.keyboard.type("Steps: ");
    await page.getByLabel("File", { exact: true }).setInputFiles({
      name: "steps.txt",
      mimeType: "text/plain",
      buffer: Buffer.from("one, two\n"),
    });
    const chip = wiki.bodyField.getByRole("link", { name: "steps.txt" });
    await expect(chip).toBeVisible();
    // following a link while writing would leave the page
    await chip.click();
    await expect(wiki.titleField).toHaveValue("Runbook");
    await wiki.saveButton.click();
    await expect(wiki.title).toHaveText("Runbook");

    const downloaded = page.waitForEvent("download");
    await wiki.body.getByRole("link", { name: "steps.txt" }).click();
    expect((await downloaded).suggestedFilename()).toBe("steps.txt");
    await expect(wiki.title).toHaveText("Runbook");

    await wiki.editButton.click();
    await page.getByTestId("wiki-mode-markdown").click();
    await expect(page.getByTestId("wiki-markdown")).toHaveValue(
      /\[steps\.txt\]\(\S+\/wiki\/attachments\/\S+\)/,
    );
    await page.getByLabel("File", { exact: true }).setInputFiles({
      name: "notes.md",
      mimeType: "text/markdown",
      buffer: Buffer.from("# Notes\n"),
    });
    await expect(page.getByTestId("wiki-markdown")).toHaveValue(/\[notes\.md\]/);
    await wiki.saveButton.click();
    await expect(wiki.body.getByRole("link", { name: "notes.md" })).toBeVisible();
    await expect(wiki.body.getByRole("link", { name: "steps.txt" })).toBeVisible();
  });
});

test.describe("Wiki drafts", { tag: ["@project"] }, () => {
  test("keep what was typed over a reload, and go at logout", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${uniqueSuffix()}`;
    const user = await seeder.createUser(`WD ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Draft Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WIKI', $1, $2) RETURNING id`,
      [`Drafts ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const drafts = () =>
      page.evaluate(() => Object.keys(localStorage).filter((key) => key.startsWith("wiki-draft:")));

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Notes", "Saved words");
    await expect(wiki.body).toContainText("Saved words");

    // opening the editor changes nothing, so keeps nothing
    await wiki.editButton.click();
    await expect(page.getByRole("textbox", { name: "Page content" })).toContainText("Saved words");
    await page.waitForTimeout(1000);
    expect(await drafts()).toEqual([]);

    await page.getByRole("textbox", { name: "Page content" }).click();
    await page.keyboard.press("Control+End");
    await page.keyboard.type(" and unsaved ones");
    await expect.poll(drafts).toHaveLength(1);

    // the browser asks before reloading with changes, which is accepted
    page.once("dialog", (dialog) => dialog.accept());
    await page.reload();
    await expect(page.getByTestId("wiki-draft")).toBeVisible();
    await expect(wiki.body).not.toContainText("unsaved ones");

    await page.getByTestId("wiki-draft-continue").click();
    await expect(page.getByRole("textbox", { name: "Page content" })).toContainText(
      "Saved words and unsaved ones",
    );
    await wiki.saveButton.click();
    await expect(wiki.body).toContainText("Saved words and unsaved ones");
    expect(await drafts()).toEqual([]);

    await wiki.editButton.click();
    await wiki.titleField.fill("Left behind");
    await expect.poll(drafts).toHaveLength(1);

    await page.getByRole("button", { name: "Account" }).click();
    page.once("dialog", (dialog) => dialog.accept());
    await page.getByTestId("logout-link").click();
    await expect.poll(drafts).toEqual([]);
  });
});

test.describe("Wiki mentions", { tag: ["@project", "@notifications"] }, () => {
  test("notify the person named, who opens the page from the notification", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `m${uniqueSuffix()}`;
    const author = await seeder.createUser(`WA ${run}`, `wiki-a-${run}@thunderdome.dev`);
    const reader = await seeder.createUser(`WR ${run}`, `wiki-r-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1::uuid[])", [
      [author.id, reader.id],
    ]);
    const team = await seeder.createUserTeam(`Mention Team ${run}`, author.id);
    await seeder.addUserToTeam(reader.id, team.id, "MEMBER");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WIKI', $1, $2) RETURNING id`,
      [`Mentions ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(author.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Onboarding");
    await wiki.bodyField.click();
    await page.keyboard.type(`Ask @WR ${run}`);
    await page.getByRole("option", { name: `WR ${run}` }).click();
    await wiki.saveButton.click();
    await expect(wiki.body).toContainText(`Ask @WR ${run}`);

    await page.context().clearCookies();
    await page.evaluate(() => localStorage.clear());
    await login.goto();
    await login.login(reader.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.getByTestId("user-notifications").click();
    const notice = page.getByRole("dialog", { name: "Notifications" });
    await expect(notice).toContainText(`WA ${run} mentioned you`);
    await notice.getByRole("link", { name: /Onboarding/ }).click();

    await expect(wiki.title).toHaveText("Onboarding");
  });
});

test.describe("Wiki page watching", { tag: ["@project"] }, () => {
  test("a watcher is notified when the page is saved, and is not told of their own saves", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `w${uniqueSuffix()}`;
    const author = await seeder.createUser(`WA ${run}`, `wiki-wa-${run}@thunderdome.dev`);
    const watcher = await seeder.createUser(`WW ${run}`, `wiki-ww-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1::uuid[])", [
      [author.id, watcher.id],
    ]);
    const team = await seeder.createUserTeam(`Watch Team ${run}`, author.id);
    await seeder.addUserToTeam(watcher.id, team.id, "MEMBER");
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WWT', $1, $2) RETURNING id`,
      [`Watching ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(author.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
    const made = await page.request.post(`/api/projects/${projectId}/wiki/pages`, {
      data: { title: "Runbook", bodyHtml: "<p>Restart it</p>" },
    });
    const pageId = (await made.json()).data.id;

    await page.context().clearCookies();
    await page.evaluate(() => localStorage.clear());
    await login.goto();
    await login.login(watcher.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId, pageId);
    await page.getByTestId("wiki-more").click();
    await page.getByTestId("wiki-watch").click();
    await page.getByTestId("wiki-more").click();
    await expect(page.getByTestId("wiki-unwatch")).toBeVisible();

    await page.context().clearCookies();
    await page.evaluate(() => localStorage.clear());
    await login.goto();
    await login.login(author.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
    const saved = await page.request.put(`/api/projects/${projectId}/wiki/pages/${pageId}`, {
      data: { title: "Runbook", bodyHtml: "<p>Restart it twice</p>", version: 1 },
    });
    expect(saved.ok()).toBeTruthy();
    // the one who saved wasn't told, though they watch the page they wrote
    await page.getByTestId("user-notifications").click();
    await expect(page.getByRole("dialog", { name: "Notifications" })).not.toContainText("Runbook");

    await page.context().clearCookies();
    await page.evaluate(() => localStorage.clear());
    await login.goto();
    await login.login(watcher.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.getByTestId("user-notifications").click();
    const notice = page.getByRole("dialog", { name: "Notifications" });
    await expect(notice).toContainText(`WA ${run} saved changes to a wiki page you watch`);
    await notice.getByRole("link", { name: /Runbook/ }).click();

    await expect(wiki.title).toHaveText("Runbook");
  });
});

test.describe("Wiki page links", { tag: ["@project"] }, () => {
  test("are made by typing [[, followed, and listed on the page linked to", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `l${uniqueSuffix()}`;
    const user = await seeder.createUser(`WL ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Link Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WIKI', $1, $2) RETURNING id`,
      [`Links ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Release checklist", "Tag, then build.");
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Onboarding");
    await wiki.bodyField.click();
    await page.keyboard.type("Read [[rel");
    await page.getByRole("option", { name: "Release checklist" }).click();
    await wiki.saveButton.click();

    await wiki.body.getByRole("link", { name: "Release checklist" }).click();
    await expect(wiki.title).toHaveText("Release checklist");

    await page.getByTestId("wiki-backlinks").getByRole("link", { name: "Onboarding" }).click();
    await expect(wiki.title).toHaveText("Onboarding");
  });
});

test.describe("Work items in wiki pages", { tag: ["@project"] }, () => {
  test("are linked from their keys, and list the pages that name them", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `i${uniqueSuffix()}`;
    const user = await seeder.createUser(`WI ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Item Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKI', $1, $2) RETURNING id`,
      [`Items ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Ship it");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Plans", "Waiting on WKI-1 before we start.");

    await wiki.body.getByRole("link", { name: "WKI-1" }).click();
    await page.getByTestId("item-wiki-pages").getByRole("link", { name: "Plans" }).click();
    await expect(wiki.title).toHaveText("Plans");
  });
});

test.describe("Wiki search", { tag: ["@project"] }, () => {
  test("finds a page by its words from anywhere, and opens it", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `q${uniqueSuffix()}`;
    const user = await seeder.createUser(`WQ ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Search Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKQ', $1, $2) RETURNING id`,
      [`Search ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id);
    await wiki.addPageButton.click();
    await wiki.write("Handbook", `Feed the ${run} first.`);
    await page.goto("/my-work");

    await page.getByTestId("item-search-open").click();
    await page.getByRole("combobox", { name: "Search work items" }).fill(run);
    await page.getByTestId("search-wiki-page").click();

    await expect(wiki.title).toHaveText("Handbook");
  });
});

test.describe("Wiki selection toolbar", { tag: ["@project"] }, () => {
  test("formats selected text where it is", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `b${uniqueSuffix()}`;
    const user = await seeder.createUser(`WB ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Toolbar Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKB', $1, $2) RETURNING id`,
      [`Toolbar ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id);
    await wiki.addPageButton.click();
    await page.getByTestId("wiki-title").fill("Rules");
    const editor = wiki.bodyField;
    await editor.click();
    await page.keyboard.type("Never deploy on Friday");
    await page.keyboard.press("Shift+Home");

    const bar = page.getByRole("toolbar", { name: "Selected text" });
    await bar.getByRole("button", { name: "Bold" }).click();
    await wiki.saveButton.click();

    await expect(wiki.body.locator("strong")).toHaveText("Never deploy on Friday");
  });
});

test.describe("Wiki page contents", { tag: ["@project"] }, () => {
  test("lists a page's headings and goes to one", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const user = await seeder.createUser(`WC ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Contents Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKC', $1, $2) RETURNING id`,
      [`Contents ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id);
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Handbook");
    await wiki.bodyField.click();
    const filler = "line\n".repeat(30);
    for (const heading of ["Setup", "Release", "Support"]) {
      await page.keyboard.type(`## ${heading}`);
      await page.keyboard.press("Enter");
      await page.keyboard.insertText(filler);
      await page.keyboard.press("Enter");
    }
    await wiki.saveButton.click();

    const contents = page.getByRole("navigation", { name: "On this page" });
    await contents.getByRole("button", { name: "Support" }).click();

    await expect(wiki.body.getByRole("heading", { name: "Support" })).toBeInViewport();
    await expect(page).toHaveURL(new RegExp(`/projects/${rows[0].id}/wiki/[0-9a-f-]+$`));
  });
});

test.describe("Wiki callouts", { tag: ["@project"] }, () => {
  test("are written in Markdown and kept through rich text", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `o${uniqueSuffix()}`;
    const user = await seeder.createUser(`WO ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Callout Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKO', $1, $2) RETURNING id`,
      [`Callouts ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Rules", format: "markdown", markdown: "> [!WARNING]\n> Freeze on Fridays" },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);
    const warning = wiki.body.locator('blockquote[data-callout="warning"]');
    await expect(warning).toHaveText("Freeze on Fridays");

    await wiki.editButton.click();
    await page.getByRole("button", { name: "Rich text", exact: true }).click();
    await wiki.bodyField.getByText("Freeze on Fridays").click();
    await page.getByRole("combobox", { name: "Paragraph style" }).selectOption("callout-tip");
    await wiki.saveButton.click();

    await expect(wiki.body.locator('blockquote[data-callout="tip"]')).toHaveText(
      "Freeze on Fridays",
    );
  });
});

test.describe("Wiki toggles", { tag: ["@project"] }, () => {
  test("are written in the editor and opened by readers", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `g${uniqueSuffix()}`;
    const user = await seeder.createUser(`WG ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Toggle Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKG', $1, $2) RETURNING id`,
      [`Toggles ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id);
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Runbook");
    await wiki.bodyField.click();
    await page.getByRole("button", { name: "Insert toggle section" }).click();
    await page.keyboard.type("If the deploy fails");
    await page.keyboard.press("Enter");
    await page.keyboard.type("Roll back first");
    await wiki.saveButton.click();

    const hidden = wiki.body.getByText("Roll back first");
    await expect(hidden).toBeHidden();
    await wiki.body.getByText("If the deploy fails").click();
    await expect(hidden).toBeVisible();
  });
});

test.describe("Wiki images", { tag: ["@project"] }, () => {
  test("are given a width and a caption in the editor", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `i${uniqueSuffix()}`;
    const user = await seeder.createUser(`WI ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Image Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKI', $1, $2) RETURNING id`,
      [`Images ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: {
        title: "Diagram",
        bodyHtml: '<p><img src="/img/thunderdome-email-logo.png" alt="Our logo" width="200"></p>',
      },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);
    await wiki.editButton.click();
    await wiki.bodyField.getByAltText("Our logo").click();
    await page.getByRole("combobox", { name: "Image width" }).selectOption("50%");
    await page.getByRole("textbox", { name: "Caption" }).fill("The current logo");
    await wiki.saveButton.click();

    const image = wiki.body.getByAltText("Our logo");
    await expect(image).toHaveAttribute("title", "The current logo");
    await expect(wiki.body.getByText("The current logo")).toBeVisible();
    const [shown, line] = [await image.boundingBox(), await wiki.body.boundingBox()];
    expect(shown!.width).toBeCloseTo(line!.width / 2, -1);
  });
});

test.describe("Wiki blocks", { tag: ["@project"] }, () => {
  test("are dragged into another order", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `v${uniqueSuffix()}`;
    const user = await seeder.createUser(`WV ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Block Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKV', $1, $2) RETURNING id`,
      [`Blocks ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Steps", bodyHtml: "<h2>Build</h2><ul><li>compile</li></ul><p>Ship it</p>" },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);
    await wiki.editButton.click();

    await wiki.bodyField.getByText("Ship it").hover();
    await page
      .getByRole("button", { name: "Move block" })
      .dragTo(wiki.bodyField.getByText("Build"), { targetPosition: { x: 5, y: 2 } });
    await wiki.saveButton.click();

    await expect(wiki.body.locator(":scope > *").first()).toHaveText("Ship it");
  });
});

test.describe("Wiki page looks", { tag: ["@project"] }, () => {
  test("are an icon and a cover chosen for a page", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `k${uniqueSuffix()}`;
    const user = await seeder.createUser(`WK ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Look Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKK', $1, $2) RETURNING id`,
      [`Looks ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Launch", bodyHtml: "<p>Soon</p>" },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);
    await wiki.moreMenu.click();
    await page.getByRole("button", { name: "Icon and cover" }).click();
    await page.getByRole("button", { name: "🚀" }).click();
    await page.getByRole("button", { name: "Purple" }).click();
    await page.getByTestId("wiki-look-save").click();
    await expect(page.getByTestId("wiki-cover")).toBeVisible();

    await page.reload();

    await expect(wiki.title).toContainText("🚀");
    await expect(page.getByTestId("wiki-cover")).toBeVisible();
    await expect(wiki.treeLinks.first()).toContainText("🚀");
  });
});

test.describe("Wiki favorites", { tag: ["@project"] }, () => {
  test("keep a marked page listed", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `f${uniqueSuffix()}`;
    const user = await seeder.createUser(`WF ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Favorite Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKF', $1, $2) RETURNING id`,
      [`Favorites ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "On call", bodyHtml: "<p>Who to ring</p>" },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);
    const star = page.getByRole("button", { name: "Favorite", exact: true });
    await star.click();
    await expect(star).toHaveAttribute("aria-pressed", "true");

    await wiki.goto(rows[0].id);

    await expect(
      page.getByTestId("wiki-favorites").getByRole("link", { name: "On call" }),
    ).toBeVisible();
  });
});

test.describe("Wiki templates", { tag: ["@project"] }, () => {
  test("start a new page from a saved one", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `m${uniqueSuffix()}`;
    const user = await seeder.createUser(`WM ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Template Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKM', $1, $2) RETURNING id`,
      [`Templates ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Standup", bodyHtml: "<p>What is in the way</p>" },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);
    await page.getByTestId("wiki-templates").getByText("Templates", { exact: true }).click();
    await page.getByRole("button", { name: "Save this page as a template" }).click();

    await page
      .getByRole("combobox", { name: "New page from template" })
      .selectOption({ label: "Standup" });
    await wiki.titleField.fill("Monday");
    await wiki.saveButton.click();

    await expect(wiki.title).toHaveText("Monday");
    await expect(wiki.body).toContainText("What is in the way");
  });

  test("a saved template is renamed and rewritten, and new pages start from the new one", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `n${uniqueSuffix()}`;
    const user = await seeder.createUser(`WN ${run}`, `wiki-template-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Template Edit Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKN', $1, $2) RETURNING id`,
      [`Template Edit ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Standup", format: "markdown", markdown: "What is in the way" },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);
    await page.getByTestId("wiki-templates").getByText("Templates", { exact: true }).click();
    await page.getByRole("button", { name: "Save this page as a template" }).click();
    await page.getByRole("button", { name: "Edit template Standup" }).click();

    await page
      .getByRole("dialog")
      .getByRole("textbox", { name: "Template name" })
      .fill("Weekly standup");
    await page.getByTestId("wiki-markdown").fill("What did you ship?");
    await page.getByTestId("wiki-template-edit-save").click();
    await expect(page.getByTestId("wiki-template-edit-save")).toHaveCount(0);

    await expect(page.getByRole("button", { name: "Edit template Weekly standup" })).toBeVisible();
    await page
      .getByRole("combobox", { name: "New page from template" })
      .selectOption({ label: "Weekly standup" });
    await wiki.titleField.fill("Monday");
    await wiki.saveButton.click();

    await expect(wiki.title).toHaveText("Monday");
    await expect(wiki.body).toContainText("What did you ship?");
    await expect(wiki.body).not.toContainText("What is in the way");
  });
});

test.describe("Wiki comments", { tag: ["@project"] }, () => {
  test("discuss a page, with a reply", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const user = await seeder.createUser(`WC ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Comment Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKQ', $1, $2) RETURNING id`,
      [`Comments ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Release plan", bodyHtml: "<p>Friday</p>" },
    });
    const pageId = (await made.json()).data.id;
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, pageId);
    const comments = page.getByTestId("wiki-comments");
    await comments.getByTestId("comment-add").click();
    await comments
      .getByRole("textbox", { name: "Comment", exact: true })
      .fill("Can it be Thursday?");
    await comments.getByRole("button", { name: "Post comment" }).click();
    await expect(comments.getByTestId("comment-content")).toContainText("Can it be Thursday?");
    await comments.getByTestId("comment-reply").click();
    await comments.getByRole("textbox", { name: "Reply", exact: true }).fill("Yes");
    await comments.getByRole("button", { name: "Post reply" }).click();

    await wiki.goto(rows[0].id, pageId);

    await expect(comments.getByTestId("comment-reply-item")).toContainText("Yes");
  });

  test("comment on selected text, resolve the thread and filter", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${uniqueSuffix()}`;
    const user = await seeder.createUser(`WR ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Resolve Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKR', $1, $2) RETURNING id`,
      [`Resolve ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Launch plan", bodyHtml: "<p>Friday</p>" },
    });
    const pageId = (await made.json()).data.id;
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, pageId);

    await wiki.body.getByText("Friday").click({ clickCount: 3 });
    await page.getByTestId("wiki-comment-on-selection").click();
    const comments = page.getByTestId("wiki-comments");
    await comments
      .getByTestId("wiki-comment-anchored-form")
      .getByRole("textbox")
      .fill("Is Friday final?");
    await comments.getByRole("button", { name: "Post comment" }).click();
    await expect(comments.getByTestId("comment-anchor")).toContainText("Friday");

    await comments.getByTestId("comment-resolve").click();
    await expect(comments.getByTestId("comment-resolved")).toContainText("Resolved by");
    await comments.getByTestId("wiki-comment-filter-open").click();
    await expect(comments.getByTestId("comment-thread")).toHaveCount(0);
    await comments.getByTestId("wiki-comment-filter-resolved").click();
    await expect(comments.getByTestId("comment-thread")).toHaveCount(1);

    await comments.getByTestId("comment-resolve").click();
    await comments.getByTestId("wiki-comment-filter-open").click();
    await expect(comments.getByTestId("comment-thread")).toHaveCount(1);
    await expect(comments.getByTestId("comment-resolved")).toHaveCount(0);
  });
});

test.describe("Wiki public links", { tag: ["@project"] }, () => {
  test("are read without signing in, until taken away", async ({ page, browser, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `p${uniqueSuffix()}`;
    const user = await seeder.createUser(`WP ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Public Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKP', $1, $2) RETURNING id`,
      [`Public ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Release notes", bodyHtml: "<p>Now with public links</p>" },
    });
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, (await made.json()).data.id);
    await wiki.moreMenu.click();
    await page.getByRole("button", { name: "Public link", exact: true }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("button", { name: "Create link" }).click();
    const link = await dialog.getByRole("textbox", { name: "Link" }).inputValue();
    await expect(page.getByTestId("wiki-public")).toBeVisible();

    const stranger = await browser.newContext();
    const reading = await stranger.newPage();
    await reading.goto(link);
    await expect(reading.getByTestId("shared-wiki-body")).toContainText("Now with public links");

    await dialog.getByRole("button", { name: "Stop sharing" }).click();
    await expect(dialog.getByRole("button", { name: "Create link" })).toBeVisible();
    await reading.reload();
    await expect(reading.getByTestId("shared-wiki-missing")).toBeVisible();
    await stranger.close();
  });

  test("one link reads a page and its sub pages, and nothing outside them", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `s${uniqueSuffix()}`;
    const user = await seeder.createUser(`WS ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Tree Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKS', $1, $2) RETURNING id`,
      [`Tree ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const create = async (title: string, parentId?: string) => {
      const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
        data: { title, bodyHtml: `<p>${title} body</p>`, parentId },
      });
      return (await made.json()).data.id as string;
    };
    const home = await create("Handbook home");
    await create("Handbook guide", home);
    await create("Private notes");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, home);
    await wiki.moreMenu.click();
    await page.getByRole("button", { name: "Public link", exact: true }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("radio", { name: "This page and its sub pages" }).click();
    await dialog.getByRole("button", { name: "Create link" }).click();
    const link = await dialog.getByRole("textbox", { name: "Link" }).inputValue();

    const stranger = await browser.newContext();
    const reading = await stranger.newPage();
    await reading.goto(link);
    const tree = reading.getByRole("navigation", { name: "Pages in this link" });
    await expect(tree.getByRole("link")).toHaveText(["Handbook home", "Handbook guide"]);
    await expect(reading.getByText("Private notes")).toHaveCount(0);

    await tree.getByRole("link", { name: "Handbook guide" }).click();
    await expect(reading.getByTestId("shared-wiki-body")).toContainText("Handbook guide body");
    await expect(tree.getByRole("link", { name: "Handbook guide" })).toHaveAttribute(
      "aria-current",
      "page",
    );

    // a page added later is in it, with no new link
    await create("Handbook later", home);
    await reading.reload();
    await expect(tree.getByRole("link")).toHaveText([
      "Handbook home",
      "Handbook guide",
      "Handbook later",
    ]);

    await dialog.getByRole("button", { name: "Stop sharing" }).click();
    await reading.reload();
    await expect(reading.getByTestId("shared-wiki-missing")).toBeVisible();
    await stranger.close();
  });
});

test.describe("Wiki labels, owner and review date", { tag: ["@project"] }, () => {
  test("a page gets labels, an owner and an overdue review date, and is found by its label", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `l${uniqueSuffix()}`;
    const user = await seeder.createUser(`WL ${run}`, `wiki-label-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Label Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WLB', $1, $2) RETURNING id`,
      [`Labels ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const create = async (title: string) => {
      const made = await page.request.post(`/api/projects/${projectId}/wiki/pages`, {
        data: { title, bodyHtml: `<p>${title}</p>` },
      });
      return (await made.json()).data.id as string;
    };
    const first = await create("Runbook");
    await create("Unlabeled page");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId, first);
    await expect(page.getByTestId("wiki-page-owner")).toContainText(user.name);

    await page.getByTestId("wiki-details-open").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByTestId("wiki-label-new").fill("ops");
    await dialog.getByTestId("wiki-label-add").click();
    await expect(dialog.getByRole("checkbox", { name: "ops" })).toBeChecked();
    await dialog.getByTestId("wiki-review-by").fill("2020-01-01");
    await dialog.getByTestId("wiki-details-save").click();

    const details = page.getByTestId("wiki-page-details");
    await expect(details).toContainText("ops");
    await expect(page.getByTestId("wiki-page-review")).toContainText("Review overdue");

    await page.getByTestId("wiki-label-filter").selectOption({ label: "ops" });
    await expect(page.getByTestId("wiki-labeled").getByRole("link")).toHaveText(["Runbook"]);
  });
});

test.describe("Wiki page verification", { tag: ["@project"] }, () => {
  test("an unverified page is verified and shows it in the tree, and an expired one is in the stale content report", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `v${uniqueSuffix()}`;
    const user = await seeder.createUser(`WV ${run}`, `wiki-verify-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Verify Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WVF', $1, $2) RETURNING id`,
      [`Verify ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const create = async (title: string) => {
      const made = await page.request.post(`/api/projects/${projectId}/wiki/pages`, {
        data: { title, bodyHtml: `<p>${title}</p>` },
      });
      return (await made.json()).data.id as string;
    };
    const runbook = await create("Runbook");
    const policy = await create("Policy");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId, runbook);
    await expect(page.getByTestId("wiki-verify-banner")).toContainText("has not been verified");

    await page.getByTestId("wiki-verify-open").click();
    await page.getByTestId("wiki-verify-submit").click();
    await expect(page.getByTestId("wiki-verify-banner")).toHaveCount(0);
    await expect(page.getByTestId("wiki-verified-by")).toContainText(`Verified by ${user.name}`);
    await expect(
      page
        .getByTestId("wiki-tree-page")
        .filter({ hasText: "Runbook" })
        .getByTestId("wiki-verify-badge"),
    ).toHaveAttribute("data-status", "verified");

    // the verification of the other page ended some days ago
    await pool.query(
      `UPDATE thunderdome.wiki_page SET verified_by = $2, verified_at = NOW() - INTERVAL '40 days',
        verified_until = CURRENT_DATE - 2 WHERE id = $1`,
      [policy, user.id],
    );
    await page.getByTestId("wiki-verify-report-link").click();
    const listed = page.getByTestId("wiki-verify-row");
    await expect(listed).toHaveCount(1);
    await expect(listed.first()).toContainText("Policy");
    await expect(listed.first()).toHaveAttribute("data-status", "expired");

    await listed.first().getByRole("link", { name: "Policy" }).click();
    await expect(page.getByTestId("wiki-verify-banner")).toContainText("ended on");
  });
});

test.describe("Wiki co-editing", { tag: ["@project"] }, () => {
  test("two people write a page together and either can save it", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `l${uniqueSuffix()}`;
    const users = [];
    for (const name of ["Ada", "Grace"]) {
      const user = await seeder.createUser(
        `${name} ${run}`,
        `${name.toLowerCase()}-${run}@thunderdome.dev`,
      );
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
      users.push(user);
    }
    const team = await seeder.createUserTeam(`Live Team ${run}`, users[0].id);
    await seeder.addUserToTeam(users[1].id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKL', $1, $2) RETURNING id`,
      [`Live ${run}`, team.id],
    );

    const other = await browser.newContext();
    const pages = [page, await other.newPage()];
    for (const [index, each] of pages.entries()) {
      const login = new LoginPage(each);
      await login.goto();
      await login.login(users[index].email, password);
      await expect(each.locator("h1")).toContainText("Welcome back");
    }
    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Runbook", bodyHtml: "<p>Saved text</p>" },
    });
    const pageId = (await made.json()).data.id;

    const [ada, grace] = pages.map((each) => new ProjectWikiPage(each));
    await ada.goto(rows[0].id, pageId);
    await ada.editButton.click();
    await expect(ada.bodyField).toContainText("Saved text");
    // nothing typed is nothing to lose
    await page.getByRole("button", { name: "Cancel" }).click();
    await expect(ada.editButton).toBeVisible();
    await ada.editButton.click();
    await expect(ada.bodyField).toContainText("Saved text");
    await ada.bodyField.click();
    await page.keyboard.press("ControlOrMeta+End");
    await page.keyboard.type(" from Ada");

    // Grace starts from what Ada has typed, and each sees the other
    await grace.goto(rows[0].id, pageId);
    await grace.editButton.click();
    await expect(grace.bodyField).toHaveText("Saved text from Ada");
    await expect(page.getByTestId("wiki-live")).toContainText(users[1].name);
    await expect(pages[1].getByTestId("wiki-live")).toContainText(users[0].name);

    await grace.bodyField.click();
    await pages[1].keyboard.press("ControlOrMeta+End");
    await pages[1].keyboard.type(" and Grace");
    await expect(ada.bodyField).toHaveText("Saved text from Ada and Grace");

    // undoing takes back only one's own
    await ada.bodyField.click();
    await page.keyboard.press("ControlOrMeta+z");
    await expect(ada.bodyField).toHaveText("Saved text and Grace");
    await page.keyboard.press("ControlOrMeta+Shift+z");
    await expect(grace.bodyField).toHaveText("Saved text from Ada and Grace");

    await ada.saveButton.click();
    await expect(ada.body).toHaveText("Saved text from Ada and Grace");
    await expect(pages[1].getByText(`${users[0].name} saved this page.`)).toBeVisible();

    // Grace carries on and saves over it without a conflict
    await grace.bodyField.click();
    await pages[1].keyboard.press("ControlOrMeta+End");
    await pages[1].keyboard.type(", again");
    await grace.saveButton.click();
    await expect(grace.body).toHaveText("Saved text from Ada and Grace, again");
    await other.close();
  });
});

/** a zip of files stored as they are, which is all the import needs */
function storedZip(files: Record<string, string>): Buffer {
  const locals: Buffer[] = [];
  const entries: Buffer[] = [];
  let offset = 0;
  for (const [name, content] of Object.entries(files)) {
    const path = Buffer.from(name);
    const data = Buffer.from(content);
    const local = Buffer.alloc(30);
    local.writeUInt32LE(0x04034b50, 0);
    local.writeUInt16LE(20, 4);
    local.writeUInt32LE(crc32(data), 14);
    local.writeUInt32LE(data.length, 18);
    local.writeUInt32LE(data.length, 22);
    local.writeUInt16LE(path.length, 26);
    const entry = Buffer.alloc(46);
    entry.writeUInt32LE(0x02014b50, 0);
    entry.writeUInt16LE(20, 4);
    entry.writeUInt16LE(20, 6);
    local.copy(entry, 16, 14, 26);
    entry.writeUInt16LE(path.length, 28);
    entry.writeUInt32LE(offset, 42);
    locals.push(local, path, data);
    entries.push(entry, path);
    offset += local.length + path.length + data.length;
  }
  const directory = Buffer.concat(entries);
  const end = Buffer.alloc(22);
  end.writeUInt32LE(0x06054b50, 0);
  end.writeUInt16LE(entries.length / 2, 8);
  end.writeUInt16LE(entries.length / 2, 10);
  end.writeUInt32LE(directory.length, 12);
  end.writeUInt32LE(offset, 16);
  return Buffer.concat([...locals, directory, end]);
}

test.describe("Wiki Confluence import", { tag: ["@project"] }, () => {
  test("brings an exported space in as pages that link to each other", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const user = await seeder.createUser(`WC ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Import Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WKX', $1, $2) RETURNING id`,
      [`Import ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id);
    await wiki.importExportMenu.click();
    await page.getByRole("button", { name: "Import from Confluence" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Export zip").setInputFiles({
      name: "TD.zip",
      mimeType: "application/zip",
      buffer: storedZip({
        "TD/index.html":
          '<ul><li><a href="Home_1.html">Space home</a><ul><li><a href="2.html">On call</a></li></ul></li></ul>',
        "TD/Home_1.html":
          '<div id="main-content"><p>Read the <a href="2.html">rota</a></p><div class="confluence-information-macro confluence-information-macro-warning"><div class="confluence-information-macro-body"><p>Pager on</p></div></div></div>',
        "TD/2.html":
          '<div id="main-content"><ul class="inline-task-list"><li class="checked">Swap</li></ul></div>',
      }),
    });
    await dialog.getByRole("button", { name: "Import", exact: true }).click();
    await expect(dialog.getByRole("status")).toContainText("Imported pages: 2");
    await dialog.getByRole("button", { name: "Close", exact: true }).first().click();

    await page.getByRole("link", { name: "Space home" }).click();
    await expect(page.locator('blockquote[data-callout="caution"]')).toContainText("Pager on");
    await page.getByRole("link", { name: "rota" }).click();
    await expect(wiki.title).toContainText("On call");
  });
});

test.describe("Wiki Notion import", { tag: ["@project"] }, () => {
  test("brings an export in under a page, with its links, and says what was left out", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `nt${uniqueSuffix()}`;
    const user = await seeder.createUser(`WN ${run}`, `wiki-notion-import-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Notion Import Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WNI', $1, $2) RETURNING id`,
      [`Notion Import ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id);
    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");

    await wiki.importExportMenu.click();
    await page.getByRole("button", { name: "Import from Notion" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Import under").selectOption({ label: "Handbook" });
    const id = "0123456789abcdef0123456789abcdef";
    await dialog.getByLabel("Export zip").setInputFiles({
      name: "Export.zip",
      mimeType: "application/zip",
      buffer: storedZip({
        [`Roadmap ${id}.md`]: `# Roadmap\n\nSee [the plan](Roadmap%20${id}/Plan%20${id}.md)\n\n- [x] Ship\n`,
        [`Roadmap ${id}/Plan ${id}.md`]: "# Plan\n\nBack to the start\n",
        [`Tasks ${id}.csv`]: "Name\nOne\n",
      }),
    });
    await dialog.getByRole("button", { name: "Import", exact: true }).click();
    await expect(dialog.getByRole("status")).toContainText("Imported pages: 2");
    await expect(dialog.getByRole("status")).toContainText("Databases left out: Tasks.");
    await dialog.getByRole("button", { name: "Close", exact: true }).first().click();

    // under the page chosen, which is left as it was
    await expect(wiki.treeLinks).toHaveText(["Handbook", "Roadmap", "Plan"]);
    await wiki.link("Roadmap").click();
    await expect(wiki.body).toContainText("Ship");
    await page.getByRole("link", { name: "the plan" }).click();
    await expect(wiki.title).toContainText("Plan");
    await wiki.link("Handbook").click();
    await expect(wiki.body).toContainText("How we work");
  });
});

test.describe("Project wiki recent changes", { tag: ["@project"] }, () => {
  test("lists what changed, links to the difference and can be the landing view", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `rc${uniqueSuffix()}`;
    const user = await seeder.createUser(`WR ${run}`, `wiki-recent-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Recent Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WRC', $1, $2) RETURNING id`,
      [`Wiki Recent ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await wiki.addPageButton.click();
    await wiki.write("Handbook", "How we work");
    await wiki.addPageButton.click();
    await wiki.write("Old notes", "To be thrown away");
    await wiki.moreMenu.click();
    await wiki.deleteButton.click();
    await page.getByTestId("confirm-confirm").click();
    await expect(wiki.treeLinks).toHaveText(["Handbook"]);
    await wiki.link("Handbook").click();
    await wiki.editButton.click();
    await wiki.bodyField.click();
    await page.keyboard.press("End");
    await page.keyboard.type(" together");
    await wiki.saveButton.click();
    await expect(wiki.body).toContainText("together");

    await wiki.link("Recent changes").click();
    await expect(wiki.changes).toHaveCount(2);
    await expect(wiki.changes.nth(0)).toContainText("Edited");
    await expect(wiki.changes.nth(0)).toContainText(`WR ${run}`);
    await expect(wiki.changes.nth(1)).toContainText("Deleted");
    await page.getByLabel("Changed by").selectOption({ label: `WR ${run}` });
    await expect(wiki.changes).toHaveCount(2);
    await page.getByLabel("To", { exact: true }).fill("2000-01-01");
    await expect(page.getByText("No changes match these filters.")).toBeVisible();
    await page.getByTestId("wiki-changes-clear").click();
    await expect(wiki.changes).toHaveCount(2);

    await page.getByText("Show this when the wiki opens").click();
    await wiki.goto(projectId);
    await expect(wiki.changes).toHaveCount(2);

    await page.getByRole("link", { name: "View changes to Handbook" }).click();
    await expect(page.getByTestId("wiki-history")).toBeVisible();
    await expect(page.getByTestId("wiki-diff")).toContainText("How we work together");
  });
});

test.describe("Wiki page tree", { tag: ["@project"] }, () => {
  test("pages are dragged to a new place, or moved with the keyboard, and stay there", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${uniqueSuffix()}`;
    const user = await seeder.createUser(`WD ${run}`, `wiki-drag-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Drag Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WDR', $1, $2) RETURNING id`,
      [`Wiki Drag ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    for (const title of ["Handbook", "Decisions", "Notes"]) {
      await page.request.post(`/api/projects/${projectId}/wiki/pages`, {
        data: { title, bodyHtml: `<p>${title}</p>` },
      });
    }
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await expect(wiki.treeLinks).toHaveText(["Handbook", "Decisions", "Notes"]);

    // onto the middle of a page puts it under that page
    await wiki.link("Notes").dragTo(wiki.link("Handbook"));
    await expect(wiki.treeLinks).toHaveText(["Handbook", "Notes", "Decisions"]);
    await expect(wiki.link("Notes").locator("xpath=ancestor::li[2]")).toContainText("Handbook");

    // the keyboard moves the page it is on a level back out, after the page it was under
    await wiki.link("Notes").focus();
    await page.keyboard.press("Alt+Shift+ArrowLeft");
    await expect(wiki.treeLinks).toHaveText(["Handbook", "Notes", "Decisions"]);
    await expect(wiki.link("Notes").locator("xpath=ancestor::ul")).toHaveCount(1);
    await expect(page.getByTestId("wiki-tree-announcement")).toContainText(
      "Moved Notes to position 2 of 3",
    );

    // and it is where it was put once the page is loaded again
    await page.reload();
    await expect(wiki.treeLinks).toHaveText(["Handbook", "Notes", "Decisions"]);
  });
});

test.describe("Wiki printing", { tag: ["@project"] }, () => {
  test("a page is laid out for print without the app around it, alone or with its subpages", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `p${uniqueSuffix()}`;
    const user = await seeder.createUser(`WP ${run}`, `wiki-print-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Print Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WPR', $1, $2) RETURNING id`,
      [`Wiki Print ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const made = await page.request.post(`/api/projects/${projectId}/wiki/pages`, {
      data: { title: "Handbook", bodyHtml: "<p>How we work</p>" },
    });
    const parentId = (await made.json()).data.id;
    await page.request.post(`/api/projects/${projectId}/wiki/pages`, {
      data: { title: "Onboarding", parentId, bodyHtml: "<p>Your first day</p>" },
    });

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId, parentId);
    await expect(wiki.body).toContainText("How we work");

    await wiki.moreMenu.click();
    await page.getByTestId("wiki-print-page").click();
    await expect(wiki.printView).toContainText("How we work");
    await expect(wiki.printView).not.toContainText("Your first day");

    // on paper, only the page is left of the app
    await page.emulateMedia({ media: "print" });
    await expect(wiki.pages).toBeHidden();
    await expect(wiki.printView).toBeVisible();
    await expect(page.getByTestId("wiki-print-now")).toBeHidden();
    await page.emulateMedia({ media: "screen" });
    await page.getByTestId("wiki-print-close").click();
    await expect(wiki.printView).toHaveCount(0);
    await expect(wiki.pages).toBeVisible();

    // with its subpages the pages are one document, with contents that lead to them
    await wiki.moreMenu.click();
    await page.getByTestId("wiki-print-subpages").click();
    await expect(wiki.printView).toContainText("Your first day");
    await expect(
      wiki.printView.getByRole("navigation", { name: "Table of contents" }).getByRole("link"),
    ).toHaveText(["Handbook", "Onboarding"]);
    await page.getByTestId("wiki-print-contents-option").uncheck();
    await expect(wiki.printView.getByRole("navigation", { name: "Table of contents" })).toHaveCount(
      0,
    );
  });
});

test.describe("Wiki search, home and navigation", { tag: ["@project"] }, () => {
  test("search finds stemmed words and labels, a home page and pins lead the sidebar, subpages are listed", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `h${uniqueSuffix()}`;
    const user = await seeder.createUser(`WH ${run}`, `wiki-home-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Home Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WHM', $1, $2) RETURNING id`,
      [`Wiki Home ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const create = async (data: Record<string, unknown>) =>
      (await (await page.request.post(`/api/projects/${projectId}/wiki/pages`, { data })).json())
        .data.id;
    const handbook = await create({ title: "Handbook", bodyHtml: "<p>How we work</p>" });
    const deploys = await create({
      title: "Releases",
      parentId: handbook,
      bodyHtml: `<p>We are deploying ${run} on Fridays</p>`,
    });
    await create({ title: "Onboarding", parentId: handbook, bodyHtml: "<p>Your first day</p>" });

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId);
    await expect(wiki.treeLinks.first()).toBeVisible();

    // another form of the word, and just the start of one, find the page, with the words marked
    const search = page.getByTestId("wiki-search");
    await search.fill(`deploy ${run.slice(0, 4)}`);
    const found = page.getByTestId("wiki-search-result");
    await expect(found).toHaveCount(1);
    await expect(found).toContainText("Releases");
    await expect(found.locator("mark").first()).toBeVisible();
    await found.click();
    await expect(wiki.title).toHaveText("Releases");
    await expect(page.getByTestId("wiki-breadcrumbs")).toContainText("Handbook");

    // the home page is where the wiki opens, and a pin is listed above the tree
    await wiki.goto(projectId, handbook);
    await wiki.moreMenu.click();
    await page.getByTestId("wiki-set-home").click();
    await expect(page.getByTestId("wiki-home")).toBeVisible();
    await wiki.moreMenu.click();
    await page.getByTestId("wiki-pin").click();
    await expect(page.getByTestId("wiki-pinned")).toContainText("Handbook");

    await wiki.goto(projectId);
    await expect(wiki.title).toHaveText("Handbook");

    // subpages are listed below a page once asked for, sorted by title
    await wiki.goto(projectId, handbook);
    await expect(page.getByTestId("wiki-subpages")).toHaveCount(0);
    const saved = await page.request.put(
      `/api/projects/${projectId}/wiki/pages/${handbook}/display`,
      {
        data: { childrenSort: "title", showChildren: true },
      },
    );
    expect(saved.ok()).toBeTruthy();
    await page.reload();
    await expect(page.getByTestId("wiki-subpages").getByRole("link")).toHaveText([
      "Onboarding",
      "Releases",
    ]);

    // what was opened lately is listed
    await wiki.goto(projectId, deploys);
    await wiki.goto(projectId, handbook);
    await expect(page.getByTestId("wiki-recent")).toContainText("Releases");
  });
});

test.describe("Live work items in wiki pages", { tag: ["@project"] }, () => {
  test("a key alone is a card and a work-items block a table, shown only to those who can open the items", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `l${uniqueSuffix()}`;
    const user = await seeder.createUser(`WL ${run}`, `wiki-live-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Live Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WLV', $1, $2) RETURNING id`,
      [`Wiki Live ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Ship it");

    // the page is written as rich text, with a card and a table
    const made = await page.request.post(`/api/projects/${projectId}/wiki/pages`, {
      data: {
        title: "Status",
        bodyHtml:
          '<p>WLV-1</p><p>Then WLV-1 and more</p><pre data-language="work-items">project: WLV\nstatus: open\ncolumns: key, title, status</pre>',
      },
    });
    const pageId = (await made.json()).data.id;

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId, pageId);
    const card = wiki.body.getByTestId("wiki-item-card");
    await expect(card).toHaveCount(1);
    await expect(card).toContainText("Ship it");
    const table = wiki.body.getByTestId("wiki-item-table");
    await expect(table.getByTestId("wiki-item-row")).toHaveCount(1);
    await expect(table).toContainText("WLV-1");
    await expect(table).toContainText("Ship it");

    // on paper too, where Print waits for the table
    await wiki.moreMenu.click();
    await page.getByTestId("wiki-print-page").click();
    await expect(
      wiki.printView.getByTestId("wiki-item-table").getByTestId("wiki-item-row"),
    ).toHaveCount(1);
    await expect(wiki.printView.getByTestId("wiki-item-card")).toContainText("Ship it");
    await expect(page.getByTestId("wiki-print-now")).toBeEnabled();
    await page.getByTestId("wiki-print-close").click();

    // a project that isn't there is told no more than that its items can't be shown
    await page.request.put(`/api/projects/${projectId}/wiki/pages/${pageId}`, {
      data: {
        title: "Status",
        version: 1,
        bodyHtml: '<pre data-language="work-items">project: NOPE</pre>',
      },
    });
    await page.reload();
    await expect(wiki.body.getByTestId("wiki-item-table-unavailable")).toBeVisible();

    // a table is built from choices, without writing any of it
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Built");
    await wiki.bodyField.click();
    await page.keyboard.type("Open work:");
    await page.getByTestId("rich-text-insert-work-items").click();
    const dialog = page.getByTestId("wiki-items-dialog");
    await dialog.getByTestId("wiki-items-project").selectOption("WLV");
    await dialog.getByTestId("wiki-items-status").selectOption("open");
    await dialog.getByTestId("wiki-items-column-priority").check();
    await expect(dialog.getByTestId("wiki-item-row")).toHaveCount(1);
    await dialog.getByTestId("wiki-items-apply").click();
    await wiki.saveButton.click();
    await expect(wiki.title).toHaveText("Built");
    await expect(wiki.body.getByTestId("wiki-item-row")).toHaveCount(1);
    await expect(wiki.body.getByTestId("wiki-item-table")).toContainText("Ship it");

    // and changed the same way, from the table where the cursor is
    await wiki.editButton.click();
    await wiki.bodyField.getByText("project: WLV").click();
    await page.getByTestId("rich-text-insert-work-items").click();
    await expect(dialog.getByTestId("wiki-items-status")).toHaveValue("open");
    await dialog.getByTestId("wiki-items-status").selectOption("done");
    await dialog.getByTestId("wiki-items-apply").click();
    await wiki.saveButton.click();
    await expect(wiki.body.getByTestId("wiki-item-table")).toContainText("No work items match.");
  });
});

test.describe("Blocks in wiki pages", { tag: ["@project"] }, () => {
  test("a table of contents, child pages, columns, a date and a status are laid out, and can be added from the slash menu", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `b${uniqueSuffix()}`;
    const user = await seeder.createUser(`WB ${run}`, `wiki-blocks-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Blocks Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WBK', $1, $2) RETURNING id`,
      [`Wiki Blocks ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const create = async (data: Record<string, unknown>) =>
      (await (await page.request.post(`/api/projects/${projectId}/wiki/pages`, { data })).json())
        .data.id;
    const parent = await create({
      title: "Plan",
      bodyHtml:
        "<p>{{toc}}</p><h2>Goals</h2><p>Due {{date:2026-12-15}} is {{status:green:Done}}</p><h2>Pages</h2><p>{{children}}</p>" +
        "<p>{{columns}}</p><p>Left side</p><p>{{column}}</p><p>Right side</p><p>{{/columns}}</p>",
    });
    await create({ title: "Details", parentId: parent, bodyHtml: "<p>More</p>" });

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId, parent);
    await expect(wiki.body.getByTestId("wiki-toc-block")).toContainText("Goals");
    await expect(wiki.body.getByTestId("wiki-toc-block")).toContainText("Pages");
    await expect(wiki.body.getByTestId("wiki-date-chip")).toHaveAttribute("datetime", "2026-12-15");
    await expect(wiki.body.getByTestId("wiki-status-chip")).toHaveText("Done");
    await expect(wiki.body.getByTestId("wiki-children-block")).toContainText("Details");
    await expect(wiki.body.getByTestId("wiki-column")).toHaveCount(2);
    await expect(wiki.body).not.toContainText("{{");

    // added from the slash menu while writing
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Written");
    await wiki.bodyField.click();
    await page.keyboard.type("Ready ");
    await page.getByTestId("rich-text-insert-block").selectOption("status");
    await page.getByTestId("wiki-block-label").fill("Shipped");
    await page.getByTestId("wiki-block-color").selectOption("green");
    await page.getByTestId("wiki-block-apply").click();
    await wiki.bodyField.click();
    await page.keyboard.press("End");
    await page.keyboard.type(" on ");
    await page.getByTestId("rich-text-insert-block").selectOption("date");
    await page.getByTestId("wiki-block-date").fill("2027-01-02");
    await page.getByTestId("wiki-block-apply").click();
    await wiki.saveButton.click();
    await expect(wiki.title).toHaveText("Written");
    await expect(wiki.body.getByTestId("wiki-status-chip")).toHaveText("Shipped");
    await expect(wiki.body.getByTestId("wiki-date-chip")).toHaveAttribute("datetime", "2027-01-02");
  });
});

test.describe("Wiki pages that read the wiki", { tag: ["@project"] }, () => {
  test("a page shows its properties, a report of pages and another page in place", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `q${uniqueSuffix()}`;
    const user = await seeder.createUser(`WQ ${run}`, `wiki-reads-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Wiki Reads Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WRD', $1, $2) RETURNING id`,
      [`Wiki Reads ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const api = `/api/projects/${projectId}/wiki`;
    const create = async (data: Record<string, unknown>) =>
      (await (await page.request.post(`${api}/pages`, { data })).json()).data.id as string;
    const label = (
      await (await page.request.post(`${api}/labels`, { data: { name: "ops" } })).json()
    ).data.id;
    const stale = await create({ title: "Stale runbook", bodyHtml: "<p>Old</p>" });
    await create({ title: "Fresh runbook", bodyHtml: "<p>New</p>" });
    await page.request.put(`${api}/pages/${stale}/labels`, { data: { labelIds: [label] } });
    await page.request.put(`${api}/pages/${stale}/review`, { data: { reviewBy: "2020-01-01" } });
    const terms = await create({ title: "Terms", bodyHtml: "<p>Be kind to each other</p>" });
    const overview = await create({
      title: "Overview",
      bodyHtml:
        `<p>{{properties}}</p><p>{{report:label=ops;review=overdue}}</p><p>{{include:${terms}}}</p>` +
        `<p>{{include:${stale}}}</p>`,
    });

    const wiki = new ProjectWikiPage(page);
    await wiki.goto(projectId, overview);
    await expect(wiki.body.getByTestId("wiki-properties-block")).toContainText(user.name);
    const rowsShown = wiki.body.getByTestId("wiki-report-row");
    await expect(rowsShown).toHaveCount(1);
    await expect(rowsShown).toContainText("Stale runbook");
    await expect(rowsShown).toContainText("Review overdue");
    const included = wiki.body.getByTestId("wiki-include-body");
    await expect(included.first()).toContainText("Be kind to each other");
    await expect(wiki.body).not.toContainText("{{");

    // a page in the wiki that is gone, or is not in it, is the same: not shown
    await page.request.delete(`${api}/pages/${terms}`);
    await wiki.goto(projectId, overview);
    await expect(wiki.body.getByTestId("wiki-include-block").first()).toContainText(
      "can’t be shown",
    );

    // made from choices while writing
    await wiki.addPageButton.click();
    await wiki.titleField.fill("Written");
    await wiki.bodyField.click();
    await page.getByTestId("rich-text-insert-block").selectOption("report");
    await page.getByTestId("wiki-block-report-label").selectOption("ops");
    await page.getByTestId("wiki-block-apply").click();
    await wiki.saveButton.click();
    await expect(wiki.title).toHaveText("Written");
    await expect(wiki.body.getByTestId("wiki-report-row")).toHaveCount(1);
  });
});
