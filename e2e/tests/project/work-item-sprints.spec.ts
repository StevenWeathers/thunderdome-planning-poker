import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import type { Locator, Page } from "@playwright/test";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

// the drag and drop library goes by the middle of what is dragged, so it is held there, and it has to travel
async function drag(page: Page, from: Locator, to: Locator) {
  const start = await from.boundingBox();
  const end = await to.boundingBox();
  if (!start || !end) {
    throw new Error("nothing to drag");
  }
  await page.mouse.move(start.x + start.width / 2, start.y + start.height / 2);
  await page.mouse.down();
  await page.mouse.move(start.x + start.width / 2 + 10, start.y + start.height / 2 - 10, {
    steps: 5,
  });
  await page.mouse.move(end.x + end.width / 2, end.y + end.height / 2, { steps: 20 });
  // the list opens a space for the item before it can be dropped
  await page.waitForTimeout(300);
  await page.mouse.up();
}

test.describe("Project sprints", { tag: ["@project"] }, () => {
  test("plans, starts and completes a sprint", async ({ page, testDatabase }) => {
    // tall enough that nothing scrolls while dragging
    await page.setViewportSize({ width: 1280, height: 1100 });
    const { seeder, pool } = testDatabase;
    const run = `s${uniqueSuffix()}`;
    const member = await seeder.createUser(`SM ${run}`, `sprint-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const org = await seeder.createOrganization(`Sprint Org ${run}`, member.id);
    const team = await seeder.createOrgTeam(`Sprint Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SPR', $1, $2) RETURNING id`,
      [`Sprint ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await seeder.turnOffOptInFeatures(projectId);

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    for (const [title, points] of [
      ["Checkout", "5"],
      ["Search", "3"],
      ["Profile", "2"],
    ]) {
      await items.createButton.click();
      await items.dialog.getByLabel("Title").fill(title);
      await items.dialog.getByLabel("Story points").fill(points);
      await items.dialog.getByTestId("item-save").click();
      await items.dialog.waitFor({ state: "detached" });
    }

    const backlogPage = `/projects/${projectId}/backlog`;
    await page.goto(backlogPage);
    for (const name of ["Sprint 1", "Sprint 2"]) {
      await page.getByTestId("sprint-create").click();
      await expect(page.getByRole("dialog").getByLabel("Name")).toHaveValue(name);
      await page.getByTestId("sprint-save").click();
      await expect(page.getByRole("heading", { name })).toBeVisible();
    }

    const backlog = page.getByTestId("backlog");
    const first = page.getByRole("list", { name: "Sprint 1" });
    await expect(backlog.getByTestId("plan-row")).toHaveCount(3);

    // one by dragging, one with the keyboard control
    await drag(page, backlog.getByTestId("plan-row").filter({ hasText: "Checkout" }), first);
    await expect(first.getByTestId("plan-row")).toHaveText([/Checkout/]);
    await page.getByRole("combobox", { name: "Move SPR-2 to" }).selectOption({ label: "Sprint 1" });
    await expect(first.getByTestId("plan-row")).toHaveCount(2);
    await expect(backlog.getByTestId("plan-row")).toHaveCount(1);
    await page.reload();
    await expect(first.getByTestId("plan-row")).toHaveCount(2);

    await page.getByTestId("sprint-start").first().click();
    await page.getByTestId("sprint-start-confirm").click();
    const active = page.getByTestId("sprint-active");
    await expect(active).toContainText("0 of 2 done");
    await expect(active).toContainText("0 of 8 points");
    await expect(page.getByTestId("sprint-start")).toHaveCount(0);

    // the board opens on the running sprint, with the rest a choice away
    await page.goto(`/projects/${projectId}/board`);
    const view = page.getByRole("combobox", { name: "Sprint shown on the board" });
    await expect(page.getByTestId("board-sprint")).toContainText("Sprint 1");
    await expect(page.getByTestId("board-card")).toHaveCount(2);
    await view.selectOption({ label: "All items" });
    await expect(page.getByTestId("board-card")).toHaveCount(3);
    await view.selectOption({ label: "Sprint 1 (Active)" });
    await expect(page.getByTestId("board-card")).toHaveCount(2);
    await page.getByRole("combobox", { name: "Status of SPR-1" }).selectOption({ label: "Done" });
    await expect(page.getByTestId("board-sprint")).toContainText("1 of 2 done");
    await expect(page.getByTestId("board-column-done").getByTestId("board-card")).toHaveCount(1);

    await page.goto(backlogPage);
    await expect(active).toContainText("5 of 8 points");
    await page.getByTestId("sprint-complete").click();
    await expect(page.getByText("1 item isn't done.")).toBeVisible();
    await page.getByTestId("sprint-complete-confirm").click();
    const offer = page.getByTestId("sprint-retro-offer");
    await expect(offer).toContainText("Sprint 1 is complete");
    await offer.getByRole("button", { name: "Not now" }).click();
    await expect(offer).toHaveCount(0);

    await expect(page.getByRole("list", { name: "Sprint 2" }).getByTestId("plan-row")).toHaveText([
      /Search/,
    ]);
    await page.getByText("Completed sprints (1)").click();
    await expect(page.getByTestId("sprints-completed")).toContainText("1 of 2 done");

    // the completed sprint's page reports what happened in it
    await page.getByRole("link", { name: "Sprint 1" }).click();
    await expect(page.getByTestId("sprint-title")).toHaveText("Sprint 1");
    await expect(page.getByTestId("report-committed")).toContainText("2 items");
    await expect(page.getByTestId("report-completed")).toContainText("1 item");
    await expect(page.getByTestId("report-completed")).toContainText("5 points");
    await expect(page.getByTestId("report-list-done")).toContainText("Checkout");
    await expect(page.getByTestId("report-list-notDone")).toContainText("Search");

    await expect(page.getByRole("img", { name: "Burndown of Sprint 1" })).toBeVisible();

    // the reports follow from what was just done
    await page.goto(`/projects/${projectId}/reports`);
    await expect(page.getByRole("img", { name: "Burndown of Sprint 1" })).toBeVisible();
    await expect(page.getByTestId("velocity-average")).toContainText("1 sprint: 5");
    await expect(page.getByTestId("report-cycle")).toContainText("No items were finished");
    await page.getByRole("radio", { name: "Lead time" }).check();
    await expect(page.getByTestId("cycle-count")).toContainText("1");

    // reopening brings back what completing moved on
    await page.goto(backlogPage);
    await page.getByText("Completed sprints (1)").click();
    await page.getByTestId("sprint-reopen").click();
    await expect(active.getByRole("heading", { name: "Sprint 1" })).toBeVisible();
    await expect(first.getByTestId("plan-row")).toHaveCount(2);
    await page.getByTestId("sprint-complete").click();
    await page.getByTestId("sprint-complete-confirm").click();
    await expect(page.getByTestId("sprint-active")).toHaveCount(0);

    await items.goto(projectId);
    await items.openPage("Search");
    await expect(page.getByTestId("item-title")).toContainText("Search");
    await expect(
      page.getByRole("combobox", { name: "Sprint", exact: true }).locator("option:checked"),
    ).toHaveText("Sprint 2");
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("history-change").first()).toContainText("Sprint:");
  });
});
