import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project automation", { tag: ["@project"] }, () => {
  test("a parent is closed when its last child is done, and new work goes to the default assignee", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `a${uniqueSuffix()}`;
    const user = await seeder.createUser(`AU ${run}`, `automation-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Automation Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('AUT', $1, $2) RETURNING id`,
      [`Automation ${run}`, team.id],
    );
    const projectId: string = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Big goal", { type: "Epic" });
    await items.create("Small step", { type: "Story", parent: "Big goal" });
    await items.create("Last step", { type: "Story", parent: "Big goal" });

    // nothing is done for anyone until it is turned on
    await page.goto(`/projects/${projectId}/settings?settings=work-items`);
    await expect(page.getByTestId("project-automation")).toBeVisible();
    await page.getByTestId("automation-close-parent").check();
    await page.getByTestId("automation-assignee").selectOption({ label: user.name });
    await page.getByTestId("automation-save").click();
    await expect(page.getByText("The automation was saved")).toBeVisible();

    // it is kept
    await page.reload();
    await expect(page.getByTestId("automation-close-parent")).toBeChecked();
    await expect(page.getByTestId("automation-assignee")).not.toHaveValue("");

    // the parent waits for the last child
    await items.gotoBoard(projectId);
    await page.getByRole("combobox", { name: "Status of AUT-2" }).selectOption({ label: "Done" });
    await expect(items.cards("done")).toContainText(["Small step"]);
    await expect(items.cards("done")).not.toContainText(["Big goal"]);
    await page.getByRole("combobox", { name: "Status of AUT-3" }).selectOption({ label: "Done" });
    await expect(items.cards("done")).toContainText(["Big goal"]);

    // the history says who closed it
    await items.goto(projectId);
    await items.openPage("Big goal");
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("history-change").first()).toContainText("Automation");

    // new work goes to the default assignee, through the list the page reads from
    await items.goto(projectId);
    await items.create("Fresh work", { type: "Story" });
    const mine = await page.request.get(
      `/api/projects/${projectId}/items?assigneeId=${user.id}&limit=20`,
    );
    const titles = ((await mine.json()).data as { title: string }[]).map((item) => item.title);
    expect(titles).toContain("Fresh work");
    expect(titles).not.toContain("Small step");
  });
});
