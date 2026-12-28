import { Browser, expect, Locator, Page } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";
import { TestDatabase } from "@fixtures/test-setup";

// users seeded by createUser have this password
const password = "kentRules!";

/** a person with their own team, signed in on the page */
export async function teamMember(page: Page, testDatabase: TestDatabase, name = "Ann") {
  const { seeder } = testDatabase;
  const run = `sb${uniqueSuffix()}`;
  const user = await seeder.createUser(
    `${name} ${run}`,
    `${name.toLowerCase()}-${run}@thunderdome.dev`,
  );
  const team = await seeder.createUserTeam(`Sketch Team ${run}`, user.id);
  await signIn(page, user.email);

  return {
    user,
    team,
    run,
    api: `/api/teams/${team.id}/sketchboards`,
    route: `/team/${team.id}/sketchboards`,
  };
}

export async function signIn(page: Page, email: string) {
  const login = new LoginPage(page);
  await login.goto();
  await login.login(email, password);
  await expect(page.locator("h1")).toContainText("Welcome back");
}

/** another member of the team, signed in on a page of their own */
export async function teammate(
  browser: Browser,
  testDatabase: TestDatabase,
  teamId: string,
  name = "Bob",
) {
  const { seeder } = testDatabase;
  const run = `sb${uniqueSuffix()}`;
  const user = await seeder.createUser(
    `${name} ${run}`,
    `${name.toLowerCase()}-${run}@thunderdome.dev`,
  );
  await seeder.addUserToTeam(user.id, teamId);
  const page = await (await browser.newContext()).newPage();
  await signIn(page, user.email);

  return { user, page };
}

export async function createBoard(page: Page, api: string, name = "Board") {
  const made = await page.request.post(api, { data: { name, description: "" } });
  expect(made.ok()).toBeTruthy();

  return (await made.json()).data.id as string;
}

export class SketchboardPage {
  readonly canvas: Locator;

  constructor(
    readonly page: Page,
    /** the API path of the board */
    readonly api: string,
  ) {
    this.canvas = page.getByTestId("sketchboard-canvas");
  }

  async goto(route: string) {
    await this.page.goto(route);
    await expect(this.canvas).toBeVisible();
    await expect(this.status()).toHaveText(/All changes saved|View only/);
    // all of the board on screen, so it doesn't move while being drawn on
    await this.canvas.evaluate((canvas) => canvas.scrollIntoView({ block: "end" }));
  }

  status() {
    return this.page.getByTestId("sketchboard-state");
  }

  button(name: string) {
    return this.page.getByRole("button", { name, exact: true });
  }

  /** a choice in the properties panel */
  choose(group: string, name: string) {
    return this.page
      .getByRole("group", { name: group })
      .getByRole("button", { name, exact: true })
      .click();
  }

  async tool(name: string) {
    await this.button(name).click();
  }

  /** where a point of the board is on the screen. Points under x 300 may be behind the properties panel */
  async at(x: number, y: number) {
    const box = (await this.canvas.boundingBox())!;

    return { x: box.x + x, y: box.y + y };
  }

  async click(x: number, y: number) {
    const to = await this.at(x, y);
    await this.page.mouse.click(to.x, to.y);
  }

  async drag(...points: [number, number][]) {
    const [first, ...rest] = points;
    const start = await this.at(...first);
    await this.page.mouse.move(start.x, start.y);
    await this.page.mouse.down();
    for (const point of rest) {
      const to = await this.at(...point);
      await this.page.mouse.move(to.x, to.y, { steps: 8 });
    }
    await this.page.mouse.up();
  }

  async draw(tool: string, from: [number, number], to: [number, number]) {
    await this.tool(tool);
    await this.drag(from, to);
  }

  async write(tool: string, at: [number, number], text: string) {
    await this.tool(tool);
    await this.click(...at);
    await expect(this.page.getByRole("textbox", { name: "Text", exact: true })).toBeFocused();
    await this.page.keyboard.type(text);
    await this.page.keyboard.press("Escape");
  }

  async stored() {
    const res = await this.page.request.get(this.api);

    return (await res.json()).data;
  }

  /** what is saved of the board's elements, waited for until it matches */
  async expectElements(expected: object[]) {
    await expect.poll(async () => (await this.stored()).elements ?? []).toMatchObject(expected);
  }
}
