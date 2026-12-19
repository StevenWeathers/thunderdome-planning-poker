import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item skills", { tag: ["@project"] }, () => {
  test("say what an item needs and see who has it when assigning", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `k${uniqueSuffix()}`;
    const member = await seeder.createUser(`KM ${run}`, `skills-${run}@thunderdome.dev`);
    const expert = await seeder.createUser(`KE ${run}`, `skills-expert-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = ANY($1)", [
      [member.id, expert.id],
    ]);
    const org = await seeder.createOrganization(`Skills Org ${run}`, member.id);
    await seeder.addUserToOrg(expert.id, org.id);
    const team = await seeder.createOrgTeam(`Skills Team ${run}`, org.id);
    await seeder.addUserToTeam(member.id, team.id);
    await seeder.addUserToTeam(expert.id, team.id);
    const { rows: skills } = await pool.query(
      `INSERT INTO thunderdome.organization_skill (organization_id, name) VALUES ($1, 'Glassblowing') RETURNING id`,
      [org.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id, level)
      VALUES ($1, $2, $3, 4)`,
      [org.id, expert.id, skills[0].id],
    );
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SKL', $1, $2) RETURNING id`,
      [`Skills ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(member.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(rows[0].id);
    await items.createButton.click();
    await items.dialog.getByLabel("Title").fill("Vase");
    await items.dialog.getByTestId("item-save").click();
    await items.dialog.waitFor({ state: "detached" });
    await items.openPage("Vase");

    const needed = page.getByTestId("item-skills");
    await page.getByRole("combobox", { name: "Skills needed" }).selectOption(skills[0].id);
    await expect(needed.getByRole("listitem")).toHaveText("Glassblowing");

    await page.getByTestId("item-assignees").click();
    const choice = page.getByRole("checkbox", { name: expert.name });
    await expect(choice).toHaveAccessibleDescription("Glassblowing: Expert");
    await choice.check();
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("item-assignees")).toContainText(expert.name);

    await page.reload();
    await expect(needed.getByRole("listitem")).toHaveText("Glassblowing");
    await needed.getByRole("button", { name: "Remove Glassblowing" }).click();
    await expect(needed.getByRole("listitem")).toHaveCount(0);
  });
});
