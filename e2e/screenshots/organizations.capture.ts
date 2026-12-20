import { expect, test } from "@playwright/test";
import { setupDB } from "../fixtures/db/setup";
import { api, capture, people, Person, PersonKey, seedPeople, signIn } from "./demo";

/**
 * The pictures of the organizations landing page: who is in an organization, what they know and how they grow. It
 * seeds its own organization of the demo people, so it runs on its own, see screenshots/README.md.
 */
const orgName = "Nimbus Labs";
const crew: Record<string, Person> = {};
let orgId = "";
let teamId = "";
const p = (key: PersonKey) => crew[key];
const roleIds: Record<string, string> = {};

test.describe.configure({ mode: "serial" });

test.beforeAll(async ({ browser, baseURL }) => {
  const pool = setupDB();
  await pool.query(`DELETE FROM thunderdome.organization WHERE name = $1`, [orgName]);
  const { seeded, team } = await seedPeople(pool);
  teamId = team.id;
  for (const person of people) {
    crew[person.key] = await signIn(browser, baseURL!, seeded[person.key], person.key);
  }

  const avery = p("avery");
  const org = await api(avery, "POST", `/api/users/${avery.id}/organizations`, { name: orgName });
  orgId = org.id;
  for (const person of people.slice(1)) {
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
      [orgId, p(person.key).id],
    );
  }
  // the demo team belongs to the organization, so that nobody is on no team
  await pool.query(`UPDATE thunderdome.team SET organization_id = $1 WHERE id = $2`, [
    orgId,
    teamId,
  ]);
  await pool.end();

  const roles = await api(avery, "GET", `/api/organizations/${orgId}/roles`);
  const assignments: [PersonKey, string][] = [
    ["avery", "VP of Engineering"],
    ["jordan", "Engineering Manager"],
    ["morgan", "Product Manager"],
    ["sam", "Staff Engineer"],
    ["taylor", "Tech Lead"],
    ["riley", "Scrum Master"],
  ];
  for (const [key, name] of assignments) {
    roleIds[key] = roles.find((role: { name: string }) => role.name === name).id;
    await api(avery, "PUT", `/api/organizations/${orgId}/users/${p(key).id}/roles`, {
      roleIds: [roleIds[key]],
    });
  }
  const reports: [PersonKey, PersonKey[]][] = [
    ["avery", ["jordan", "morgan"]],
    ["jordan", ["sam", "taylor", "riley"]],
  ];
  for (const [lead, userKeys] of reports) {
    await api(avery, "POST", `/api/organizations/${orgId}/reporting-links`, {
      userIds: userKeys.map((key) => p(key).id),
      leadId: p(lead).id,
      roleId: roleIds[lead],
    });
  }
});

test.afterAll(async () => {
  for (const person of Object.values(crew)) {
    await person.context.close();
  }
});

async function open(person: PersonKey, path: string, text: string | RegExp) {
  const page = p(person).page;
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto(path);
  await expect(page.getByText(text).first()).toBeVisible();
  await page.waitForTimeout(800);
  return page;
}

test("org chart", async () => {
  const page = await open("avery", `/organization/${orgId}/directory`, "Org Chart");
  await page.getByRole("button", { name: "Org Chart" }).click();
  await expect(page.getByTestId("org-chart-person").first()).toBeVisible();
  // shows the whole line above and below, a branch loads as it is opened
  await page.getByTestId("org-chart-show-me").click();
  for (const name of ["Avery Chen", "Jordan"]) {
    await page
      .getByRole("button", { name: new RegExp(`: ${name}`) })
      .first()
      .click();
  }
  await expect(page.getByTestId("org-chart-person").nth(5)).toBeVisible();
  await page.waitForTimeout(500);
  await capture(page, "org_chart", { height: 760 });
});

test("skills matrix", async () => {
  type Level = "beginner" | "intermediate" | "advanced" | "expert";
  const skills: Record<PersonKey, [string, Level, boolean?][]> = {
    avery: [
      ["Payments", "expert", true],
      ["Go", "advanced"],
    ],
    jordan: [
      ["Go", "expert", true],
      ["PostgreSQL", "advanced"],
    ],
    sam: [
      ["Kubernetes", "expert", true],
      ["Go", "advanced"],
      ["Observability", "advanced"],
    ],
    taylor: [
      ["Playwright", "advanced", true],
      ["Go", "intermediate"],
    ],
    morgan: [["User research", "expert", true]],
    riley: [
      ["Payments", "intermediate"],
      ["PostgreSQL", "beginner"],
    ],
  };
  for (const [key, list] of Object.entries(skills)) {
    const person = p(key as PersonKey);
    for (const [name, level, mentor] of list) {
      await api(person, "POST", `/api/organizations/${orgId}/users/${person.id}/profile/skills`, {
        name,
        level,
        learning: false,
        mentor: Boolean(mentor),
      });
    }
  }
  const page = await open("avery", `/organization/${orgId}/directory`, "Skills matrix");
  await page.getByRole("button", { name: "Skills matrix" }).click();
  await expect(page.getByTestId("skill-matrix-person").first()).toBeVisible();
  await page.waitForTimeout(500);
  await capture(page, "org_skills", { height: 760 });
});

test("review cycle", async () => {
  await api(p("avery"), "POST", `/api/organizations/${orgId}/review-cycles`, {
    name: "Q4 2026 reviews",
    periodKind: "quarter",
    startDate: "2026-10-01",
    endDate: "2026-12-31",
    dueDates: { self: "2027-01-15", reporting: "2027-01-29" },
    starter: "sbi",
    locale: "en",
  });
  const page = await open("avery", `/organization/${orgId}/review-cycles`, "Q4 2026 reviews");
  await page.getByTestId("review-cycle").first().getByRole("button").first().click();
  await expect(page.getByTestId("review-subject").first()).toBeVisible();
  await page.waitForTimeout(500);
  await capture(page, "org_reviews", { height: 760 });
});

test("growth plan", async () => {
  const pool = setupDB();
  const competencies: string[] = [];
  for (const [name, description] of [
    ["Delivery", "Gets work to people who use it."],
    ["Technical design", "Makes changes that stay easy to change."],
    ["Mentoring", "Helps others grow."],
  ]) {
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.competency (organization_id, name, description, levels)
       VALUES ($1, $2, $3, '["With guidance","On their own","Guides others","Shapes how we work"]')
       RETURNING id`,
      [orgId, name, description],
    );
    competencies.push(rows[0].id);
  }
  await pool.end();

  const sam = p("sam");
  const base = `/api/organizations/${orgId}/growth`;
  for (const [i, level] of [3, 3, 2].entries()) {
    await api(sam, "PUT", `${base}/ratings`, { competencyId: competencies[i], level });
    await api(p("jordan"), "PUT", `${base}/ratings`, {
      userId: sam.id,
      competencyId: competencies[i],
      level: [3, 2, 2][i],
    });
  }
  const actions: [string, number, string][] = [
    ["Lead the design review for the payments migration", 1, "2027-01-29"],
    ["Pair with Riley on the on-call runbook", 2, "2027-02-12"],
    ["Write up how we roll back a release", 0, "2027-02-26"],
  ];
  for (const [title, competency, dueDate] of actions) {
    await api(sam, "POST", `${base}/actions`, {
      title,
      competencyId: competencies[competency],
      dueDate,
    });
  }
  const page = await open("sam", "/growth", "Lead the design review for the payments migration");
  await capture(page, "org_growth", { height: 760 });
});

test("shoutouts", async () => {
  const values: string[] = [];
  for (const name of ["Customers first", "Own it", "Help each other"]) {
    const value = await api(p("avery"), "POST", `/api/organizations/${orgId}/company-values`, {
      name,
    });
    values.push(value.id);
  }
  const shoutouts: [PersonKey, PersonKey[], number, string][] = [
    ["jordan", ["sam"], 1, "Stayed with the payment incident until the root cause was written up."],
    ["morgan", ["taylor", "riley"], 0, "The checkout tests caught a bug before any customer did."],
    ["sam", ["avery"], 2, "Made time to walk me through the ledger, twice."],
  ];
  for (const [from, to, value, message] of shoutouts) {
    await api(p(from), "POST", "/api/shoutouts", {
      audienceType: "organization",
      audienceId: orgId,
      recipientIds: to.map((key) => p(key).id),
      message,
      valueIds: [values[value]],
    });
  }
  const page = await open(
    "avery",
    `/organization/${orgId}/shoutouts`,
    "Made time to walk me through the ledger, twice.",
  );
  await capture(page, "org_shoutouts", { height: 760 });
});

// last, so that the cards of the page have what the other scenes made to show
test("organization page", async () => {
  const avery = p("avery");
  await api(avery, "POST", `/api/organizations/${orgId}/departments`, { name: "Product" });
  await api(avery, "POST", `/api/teams/${teamId}/objectives`, {
    title: "Make checkout the fastest part of the shop",
    description: "",
    ownerId: avery.id,
    periodKind: "quarter",
    periodStart: "2026-10-01",
    periodEnd: "2026-12-31",
  });
  const page = await open("avery", `/organization/${orgId}`, orgName);
  await page.waitForTimeout(1500);
  await capture(page, "org_overview", { height: 900 });
});
