import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Objectives and key results", { tag: ["@project"] }, () => {
  test("an organization sets an objective that a team's rolls up to, and its owner checks in", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `o${uniqueSuffix()}`;
    const admin = await seeder.createUser(`OKA ${run}`, `okr-a-${run}@thunderdome.dev`);
    const member = await seeder.createUser(`OKM ${run}`, `okr-m-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [admin.id, member.id],
    ]);
    const org = await seeder.createOrganization(`Okr Org ${run}`, admin.id);
    const team = await seeder.createOrgTeam(`Payments ${run}`, org.id);
    await seeder.addUserToTeam(admin.id, team.id, "ADMIN");
    await seeder.addUserToTeam(member.id, team.id, "MEMBER");
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')
        ON CONFLICT DO NOTHING`,
      [org.id, member.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(admin.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const company = `Grow the company ${run}`;
    const squad = `Grow payments ${run}`;
    const orgObjectives = `/organization/${org.id}/objectives`;
    await page.goto(orgObjectives);
    await expect(page.getByTestId("objectives-none")).toBeVisible();

    // the organization's objective, with a key result updated by hand
    await page.getByTestId("objective-create").click();
    await page.getByRole("dialog").getByLabel("Objective", { exact: true }).fill(company);
    await page.getByTestId("objective-save").click();
    await page.getByRole("link", { name: company }).click();
    await expect(page.getByTestId("objective-title")).toHaveText(company);

    await page.getByTestId("key-result-add").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Key result", { exact: true }).fill("Signups");
    await dialog.getByLabel("Unit").fill("users");
    await dialog.getByLabel("Target").fill("10");
    await page.getByTestId("key-result-save").click();
    await expect(page.getByTestId("key-result-title")).toHaveText("Signups");
    await expect(page.getByTestId("key-result-value")).toContainText("0 / 10 users");

    // the team's objective rolls up to it
    const teamObjectives = `/organization/${org.id}/team/${team.id}/objectives`;
    await page.goto(teamObjectives);
    await page.getByTestId("objective-create").click();
    await page.getByRole("dialog").getByLabel("Objective", { exact: true }).fill(squad);
    await page
      .getByRole("dialog")
      .getByLabel("Rolls up to")
      .selectOption({ label: `Okr Org ${run}: ${company}` });
    await page.getByTestId("objective-save").click();

    // the tree puts the team's under the organization's, shown for context
    const rows = page.getByTestId("objective-row");
    await expect(rows).toHaveCount(2);
    await expect(rows.nth(0)).toContainText(company);
    await expect(rows.nth(0)).toContainText("Shown for context");
    await expect(rows.nth(1)).toContainText(squad);
    await page.getByTestId("objectives-filter-status").selectOption("off_track");
    await expect(page.getByTestId("objectives-none")).toBeVisible();
    await page.getByTestId("objectives-filter-status").selectOption("");
    await expect(rows).toHaveCount(2);

    // a member of the team reads, and can't change, the objectives
    const otherContext = await browser.newContext();
    const other = await otherContext.newPage();
    const otherLogin = new LoginPage(other);
    await otherLogin.goto();
    await otherLogin.login(member.email, password);
    await expect(other.locator("h1")).toContainText("Welcome back");
    await other.goto(teamObjectives);
    await expect(other.getByTestId("objective-row")).toHaveCount(2);
    await expect(other.getByTestId("objective-create")).toHaveCount(0);
    await expect(other.getByTestId("objective-delete")).toHaveCount(0);
    await other.getByRole("link", { name: company }).click();
    await expect(other.getByTestId("key-result-title")).toHaveText("Signups");
    await expect(other.getByTestId("key-result-add")).toHaveCount(0);
    await expect(other.getByTestId("objective-check-in")).toHaveCount(0);
    await otherContext.close();

    // an admin checks in, which moves the key result and the status
    await page.goto(orgObjectives);
    await page.getByRole("link", { name: company }).click();
    await page.getByTestId("objective-check-in").click();
    const checkIn = page.getByRole("dialog");
    await checkIn.getByLabel("Status").selectOption("at_risk");
    await checkIn.getByLabel(/Signups/).fill("4");
    await checkIn.getByLabel("What changed since the last check-in?").fill("Slow start");
    await page.getByTestId("objective-check-in-save").click();
    await expect(page.getByTestId("key-result-value")).toContainText("4 / 10 users");
    await expect(page.getByTestId("key-result-percent")).toHaveText("40%");
    await expect(page.getByTestId("objective-status-note")).toContainText("Slow start");
    await expect(page.getByTestId("objective-update")).toContainText("Slow start");

    // the team's objective is listed under the one it rolls up to
    await expect(page.getByTestId("objective-child")).toContainText(squad);

    // the admin deletes the team's objective
    await page.goto(teamObjectives);
    await page.getByRole("button", { name: `Delete ${squad}` }).click();
    await page.getByRole("button", { name: "Delete", exact: true }).last().click();
    await expect(page.getByTestId("objectives-none")).toBeVisible();
  });
});
