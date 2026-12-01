import { readFile } from "node:fs/promises";
import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item export", { tag: "@project" }, () => {
  test("downloads chosen work items and prints one alone", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `x${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const member = await seeder.createUser(`XM ${run}`, `export-items-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Export Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Export Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('EXP', $1, $2) RETURNING id`,
      [`Export ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    for (const title of ["Checkout", "Search"]) {
      await items.create(title);
    }

    await page.getByRole("checkbox", { name: "Select all on this page" }).check();
    await page.getByLabel("Export format").selectOption("json");
    const downloading = page.waitForEvent("download");
    await page.getByTestId("items-export").click();
    const download = await downloading;

    expect(download.suggestedFilename()).toMatch(/^work-items-\d{4}-\d{2}-\d{2}\.json$/);
    const exported = JSON.parse(await readFile(await download.path(), "utf8"));
    expect(exported.map((item: { key: string }) => item.key)).toEqual(["EXP-1", "EXP-2"]);

    await page.getByRole("link", { name: "EXP-1 Checkout" }).click();
    await expect(page.getByTestId("item-modal").getByTestId("item-title")).toContainText(
      "Checkout",
    );
    // what the browser does around its own print command
    await page.evaluate(() => window.dispatchEvent(new Event("beforeprint")));
    await page.emulateMedia({ media: "print" });

    const copy = page.getByTestId("item-print-copy");
    await expect(copy).toBeVisible();
    await expect(copy).toContainText("EXP-1 Checkout");
    // the dialog and the page behind it stay off the paper
    await expect(page.getByTestId("item-modal")).toBeHidden();
    await expect(page.getByTestId("item-list")).toBeHidden();
  });
});
