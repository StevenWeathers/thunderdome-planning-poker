import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project definition of done", { tag: ["@project"] }, () => {
  test("criteria reach items, and a blocking rule holds a move back until they are ticked", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `k${uniqueSuffix()}`;
    const user = await seeder.createUser(`DD ${run}`, `definition-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Definition Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('DOD', $1, $2) RETURNING id`,
      [`Definition ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const lookups = (
      await (await page.request.get(`/api/projects/${projectId}/item-options`)).json()
    ).data;
    const doneStatus = lookups.statuses.find((s: { category: string }) => s.category === "done");

    // the criterion is added to the project, then reaches the item made after it
    const criterion = await page.request.post(`/api/projects/${projectId}/definition/criteria`, {
      data: { kind: "done", typeId: "", text: "Tests pass" },
    });
    expect(criterion.ok()).toBeTruthy();
    const rule = await page.request.put(`/api/projects/${projectId}/definition/rules`, {
      data: { rules: [{ kind: "done", statusId: doneStatus.id, mode: "block" }] },
    });
    expect(rule.ok()).toBeTruthy();

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Has criteria", { type: "Story" });
    await items.openPage("Has criteria");

    const section = page.getByTestId("item-checklist");
    await expect(section.getByTestId("checklist-definition-entry")).toHaveText("Tests pass");
    await expect(section.getByTestId("checklist-count")).toHaveText("0/1");
    await expect(page.getByRole("button", { name: "Remove Tests pass" })).toHaveCount(0);

    const made = (await (await page.request.get(`/api/projects/${projectId}/items`)).json()).data;
    const item = (made.items ?? made).find((i: { title: string }) => i.title === "Has criteria");

    // unticked, the move is refused, and the answer names how many
    const refused = await page.request.put(`/api/projects/${projectId}/items/${item.id}/move`, {
      data: { statusId: doneStatus.id },
    });
    expect(refused.status()).toBe(409);
    expect((await refused.json()).error).toBe("ITEM_DEFINITION_UNMET:done:block:1");

    // ticked, it goes through
    await page.getByRole("checkbox", { name: "Mark Tests pass as done" }).check();
    await expect(section.getByTestId("checklist-count")).toHaveText("1/1");
    const moved = await page.request.put(`/api/projects/${projectId}/items/${item.id}/move`, {
      data: { statusId: doneStatus.id },
    });
    expect(moved.ok()).toBeTruthy();
  });
});
