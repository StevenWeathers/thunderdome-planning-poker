import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";

const password = "kentRules!";

test.describe("Project hill charts", { tag: ["@project"] }, () => {
  test("a dot on a sprint's hill is moved with a note, which is kept", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `h${Date.now()}${Math.floor(Math.random() * 1000)}`;
    const member = await seeder.createUser(`HC ${run}`, `hill-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
    const team = await seeder.createUserTeam(`Hill Team ${run}`, member.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('HILL', $1, $2) RETURNING id`,
      [`Hills ${run}`, team.id],
    );
    const projectId = rows[0].id;
    const sprint = await pool.query(
      `INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'First') RETURNING id`,
      [projectId],
    );
    const sprintId = sprint.rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const api = `/api/projects/${projectId}`;
    const options = (await (await page.request.get(`${api}/item-options`)).json()).data;
    const typeId = options.types.find((type: any) => type.key === "story").id;
    const made = await page.request.post(`${api}/items`, {
      data: { title: "Offline sync", typeId, sprintId },
    });
    expect(made.ok()).toBeTruthy();

    await page.goto(`/projects/${projectId}/sprints/${sprintId}`);
    const dot = page.getByTestId("hill-dot");
    await expect(dot).toHaveAttribute("data-position", "0");
    await dot.focus();
    await dot.press("ArrowRight");
    await dot.press("ArrowRight");
    await page.getByTestId("hill-selected").getByRole("textbox").fill("Spiked");
    await page.getByTestId("hill-save").click();
    await expect(page.getByTestId("hill-moves")).toContainText("Spiked");

    await page.reload();
    await expect(dot).toHaveAttribute("data-position", "10");
  });
});
