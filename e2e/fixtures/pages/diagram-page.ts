import { expect, Page } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";
import { TestDatabase } from "@fixtures/test-setup";

// users seeded by createUser have this password
const password = "kentRules!";

/** a team project with its admin and a member, neither signed in yet */
export async function diagramProject(testDatabase: TestDatabase) {
  const { seeder, pool } = testDatabase;
  const run = `dg${uniqueSuffix()}`;
  const person = async (name: string) => {
    const user = await seeder.createUser(
      `${name} ${run}`,
      `${name.toLowerCase()}-${run}@thunderdome.dev`,
    );
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    return user;
  };
  const ann = await person("Ann");
  const bob = await person("Bob");
  const team = await seeder.createUserTeam(`Diagram Team ${run}`, ann.id);
  await seeder.addUserToTeam(bob.id, team.id);
  const { rows } = await pool.query(
    `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('DGM', $1, $2) RETURNING id`,
    [`Diagrams ${run}`, team.id],
  );

  return { ann, bob, projectId: rows[0].id as string };
}

export async function signIn(page: Page, email: string) {
  const login = new LoginPage(page);
  await login.goto();
  await login.login(email, password);
  await expect(page.locator("h1")).toContainText("Welcome back");
}

/** makes a diagram of one rectangle, and gives the address of its page */
export async function createDiagram(page: Page, projectId: string) {
  const made = await page.request.post(`/api/projects/${projectId}/diagrams`, {
    data: {
      name: "Request flow",
      data: {
        nodes: [
          {
            id: "a",
            type: "rectangle",
            x: 0,
            y: 0,
            w: 160,
            h: 80,
            text: "Gateway",
            color: "default",
          },
        ],
        edges: [],
      },
    },
  });
  expect(made.ok()).toBeTruthy();
  const id = (await made.json()).data.id as string;

  return { id, path: `/projects/${projectId}/diagrams/${id}` };
}
