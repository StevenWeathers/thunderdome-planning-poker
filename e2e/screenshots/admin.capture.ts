import { expect, test } from "@playwright/test";
import { setupDB } from "../fixtures/db/setup";
import { api, capture, people, Person, PersonKey, seedPeople, signIn } from "./demo";

/**
 * The pictures of the admin panel on the self-hosting page. It seeds its own demo people and makes the first of them
 * an admin, so it runs on its own, see screenshots/README.md.
 */
const crew: Record<string, Person> = {};
const p = (key: PersonKey) => crew[key];

test.describe.configure({ mode: "serial" });

test.beforeAll(async ({ browser, baseURL }) => {
  const pool = setupDB();
  const { seeded, team } = await seedPeople(pool);
  await pool.query(`UPDATE thunderdome.users SET type = 'ADMIN' WHERE id = $1`, [seeded.avery.id]);
  await pool.end();
  for (const person of people) {
    crew[person.key] = await signIn(browser, baseURL!, seeded[person.key], person.key);
  }

  // something for the dashboard to count and to ask for attention
  for (const name of ["Checkout retro", "Release 4.2 retro"]) {
    await api(p("avery"), "POST", `/api/teams/${team.id}/users/${p("avery").id}/retros`, {
      retroName: name,
      brainstormVisibility: "visible",
      maxVotes: 3,
      phaseAutoAdvance: true,
    });
  }
  const tickets: [PersonKey, string][] = [
    ["sam", "Can we rename our team after a reorganization?"],
    ["riley", "Invite emails to our contractors are bouncing."],
  ];
  for (const [key, inquiry] of tickets) {
    await api(p(key), "POST", `/api/users/${p(key).id}/support-ticket`, {
      fullName: p(key).name,
      email: p(key).email,
      inquiry,
    });
  }
});

test.afterAll(async () => {
  for (const person of Object.values(crew)) {
    await person.context.close();
  }
});

async function open(path: string, text: string | RegExp) {
  const page = p("avery").page;
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto(path);
  await expect(page.getByText(text).first()).toBeVisible();
  await page.waitForTimeout(1500);
  return page;
}

test("admin dashboard", async () => {
  const page = await open("/admin", /support ticket/i);
  await capture(page, "selfhost_admin_dashboard", { height: 900 });
});

test("system status", async () => {
  const page = await open("/admin/system", "Jobs");
  await capture(page, "selfhost_system_status", { height: 900 });
});

test("configuration", async () => {
  const page = await open("/admin/system", "Configuration");
  // the card on its own, as it starts below where the sidebar ends
  const card = page.getByText(/^Read only\./).locator("..");
  await capture(page, "selfhost_configuration", { target: card, height: 900 });
});
