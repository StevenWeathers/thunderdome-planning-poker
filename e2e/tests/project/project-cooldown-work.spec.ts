import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectPage } from "@fixtures/pages/project-page";
import { uniqueSuffix } from "@fixtures/random";

test.describe("Work in a cooldown", { tag: ["@project"] }, () => {
  test("a bug is picked up in the cooldown after a cycle", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const password = "kentRules!";
    const member = await seeder.createUser(`Cooler ${run}`, `cooler-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const team = await seeder.createUserTeam(`Cool Team ${run}`, member.id);

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/team/${team.id}/projects`);
    const projects = new ProjectPage(page);
    await projects.createButton.click();
    await projects.keyField.fill("CD");
    await projects.nameField.fill(`Cooled ${run}`);
    await page.getByRole("radio", { name: "Shape Up" }).check();
    const created = page.waitForResponse(
      (response) => response.request().method() === "POST" && response.url().endsWith("/projects"),
    );
    await projects.submitProjectButton.click();
    const projectId = (await (await created).json()).data.id;

    const cycle = await page.request.post(`/api/projects/${projectId}/sprints`, {
      data: { name: "Cycle 1", endDate: new Date().toISOString().slice(0, 10) },
    });
    const cycleId = (await cycle.json()).data.id;
    const options = await page.request.get(`/api/projects/${projectId}/item-options`);
    const types = (await options.json()).data.types;
    await page.request.post(`/api/projects/${projectId}/items`, {
      data: {
        title: "Broken basket",
        typeId: types.find((type: { key: string }) => type.key === "bug").id,
        sprintId: cycleId,
      },
    });

    await page.goto(`/projects/${projectId}/sprints`);
    await expect(page.getByTestId("sprint-planned")).toContainText("Broken basket");
    await page
      .getByTestId("sprint-planned")
      .getByRole("combobox")
      .first()
      .selectOption({ label: "Cooldown after Cycle 1" });
    await expect(page.getByTestId("cooldown")).toContainText("Broken basket");
    await expect(page.getByTestId("sprint-planned")).not.toContainText("Broken basket");

    await page.goto(`/projects/${projectId}/sprints/${cycleId}`);
    await expect(page.getByTestId("sprint-cooldown-work")).toContainText("0 of 1 done");
  });
});
