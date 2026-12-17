import { expect, test } from "@playwright/test";
import { setupDB } from "../fixtures/db/setup";
import { api, capture, people, Person, PersonKey, seedPeople, signIn } from "./demo";

/**
 * The pictures of the teams and organizations landing page: the work a team does beyond its ceremonies. Run it after
 * landing.capture.ts, or on its own, see screenshots/README.md. Every scene is on the team's own pages, which are the
 * same pages a department or an organization has.
 */
const crew: Record<string, Person> = {};
let teamId = "";
const p = (key: PersonKey) => crew[key];

test.describe.configure({ mode: "serial" });

test.beforeAll(async ({ browser, baseURL }) => {
  const pool = setupDB();
  const { seeded, team } = await seedPeople(pool);
  await pool.end();
  teamId = team.id;
  for (const person of people) {
    crew[person.key] = await signIn(browser, baseURL!, seeded[person.key], person.key);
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
  await page.waitForTimeout(800);
  return page;
}

test("objectives", async () => {
  const base = `/api/teams/${teamId}/objectives`;
  const objective = await api(p("avery"), "POST", base, {
    title: "Make checkout the fastest part of the shop",
    description: "Customers pay in fewer steps, and fewer payments fail.",
    ownerId: p("avery").id,
    periodKind: "quarter",
    periodStart: "2026-10-01",
    periodEnd: "2026-12-31",
  });
  const keyResults = [
    {
      title: "Checkout completion rate",
      unit: "%",
      startValue: 62,
      targetValue: 75,
      currentValue: 71,
    },
    {
      title: "Payment failures per 1,000 orders",
      unit: "",
      startValue: 18,
      targetValue: 6,
      currentValue: 9,
    },
    { title: "Median time to pay", unit: "s", startValue: 95, targetValue: 45, currentValue: 58 },
  ];
  const ids: string[] = [];
  for (const kr of keyResults) {
    const created = await api(p("avery"), "POST", `${base}/${objective.id}/key-results`, {
      source: "manual",
      ...kr,
    });
    ids.push(created?.id);
  }
  await api(p("avery"), "POST", `${base}/${objective.id}/updates`, {
    status: "on_track",
    note: "Saved cards shipped this sprint, and failures are falling.",
    keyResults: ids.map((keyResultId, i) => ({ keyResultId, value: keyResults[i].currentValue })),
  });
  await api(p("avery"), "POST", base, {
    title: "Keep the platform quiet for on-call",
    description: "Fewer pages, and the ones that remain are actionable.",
    ownerId: p("taylor").id,
    periodKind: "quarter",
    periodStart: "2026-10-01",
    periodEnd: "2026-12-31",
  });

  const page = await open(`/team/${teamId}/objectives/${objective.id}`, "Checkout completion rate");
  await capture(page, "team_objectives", { height: 760 });
});

test("initiatives", async () => {
  const base = `/api/teams/${teamId}/initiatives`;
  const initiatives = [
    ["Saved cards and wallets", "on_track", "2026-10-05", "2026-12-18", "avery"],
    ["Payment provider migration", "at_risk", "2026-11-02", "2027-02-26", "jordan"],
    ["Order history and exports", "planned", "2027-01-11", "2027-03-26", "sam"],
    ["On-call and alerting cleanup", "done", "2026-09-07", "2026-11-13", "taylor"],
  ] as const;
  // the work an initiative groups is what its progress counts: an epic with stories, some of them done
  const project = await api(p("avery"), "POST", `/api/teams/${teamId}/projects`, {
    projectKey: "PAY",
    name: "Payments",
    description: "Payments and checkout.",
  });
  const items = `/api/projects/${project.id}`;
  const options = await api(p("avery"), "GET", `${items}/item-options`);
  const statusId = (category: string) =>
    options.statuses.find((s: { category: string }) => s.category === category).id;
  const typeId = (key: string) =>
    (options.types.find((t: { key: string }) => t.key === key) ?? options.types[0]).id;
  const done = [4, 1, 0, 5];
  for (const [i, [title, status, startDate, endDate, owner]] of initiatives.entries()) {
    const initiative = await api(p("avery"), "POST", base, {
      title,
      description: "",
      status,
      startDate,
      endDate,
      ownerId: p(owner).id,
    });
    const epic = await api(p("avery"), "POST", `${items}/items`, {
      title,
      typeId: typeId("epic"),
      statusId: statusId(status === "done" ? "done" : "in_progress"),
      assigneeIds: [],
      labels: [],
    });
    for (let n = 0; n < 5; n++) {
      await api(p("avery"), "POST", `${items}/items`, {
        title: `${title}: step ${n + 1}`,
        typeId: typeId("story"),
        statusId: statusId(n < done[i] ? "done" : "todo"),
        parentId: epic.id,
        assigneeIds: [],
        labels: [],
      });
    }
    await api(p("avery"), "POST", `${base}/${initiative.id}/items`, { id: epic.id });
  }
  const page = await open(`/team/${teamId}/initiatives`, "Saved cards and wallets");
  await capture(page, "team_initiatives", { height: 640 });
});

test("services", async () => {
  const base = `/api/teams/${teamId}/services`;
  const make = (body: Record<string, unknown>) =>
    api(p("avery"), "POST", base, {
      ownerTeamId: teamId,
      labels: [],
      links: [],
      dependsOn: [],
      ...body,
    });
  const ledger = await make({
    name: "Ledger",
    description: "Records every payment and refund.",
    lifecycle: "production",
    tier: 1,
    labels: ["payments", "go"],
    links: [{ kind: "repository", name: "ledger", url: "https://example.com/ledger" }],
  });
  const gateway = await make({
    name: "Payment gateway",
    description: "Talks to the payment provider.",
    lifecycle: "production",
    tier: 1,
    labels: ["payments"],
    dependsOn: [ledger.id],
    links: [{ kind: "on_call", name: "On-call rota", url: "https://example.com/oncall" }],
  });
  await make({
    name: "Checkout API",
    description: "The API behind the checkout page.",
    lifecycle: "production",
    tier: 2,
    labels: ["checkout", "node"],
    dependsOn: [gateway.id],
    links: [{ kind: "dashboard", name: "Latency", url: "https://example.com/dash" }],
  });
  await make({
    name: "Promo codes",
    description: "Discounts for orders and subscriptions.",
    lifecycle: "experimental",
    tier: 3,
    labels: ["checkout"],
  });
  await make({
    name: "Legacy receipts",
    description: "Replaced by the new receipts service.",
    lifecycle: "deprecated",
    tier: 4,
  });
  const page = await open(`/team/${teamId}/services`, "Payment gateway");
  await capture(page, "team_services", { height: 640 });
});

test("working agreement", async () => {
  const avery = p("avery");
  const base = `/api/teams/${teamId}/agreement`;
  await api(avery, "PUT", base, {
    version: 0,
    note: "First draft after the Sprint 24 retro",
    items: [
      {
        title: "Meetings start on time",
        text: "We start on time and end early when we can.",
        category: "meetings",
      },
      {
        title: "Async first",
        text: "We write it down before we ask for a meeting.",
        category: "communication",
      },
      {
        title: "Own your action items",
        text: "Every retro action item has one owner and a date.",
        category: "work",
      },
      {
        title: "Review within a day",
        text: "A pull request gets a first review within one working day.",
        category: "quality",
      },
      {
        title: "Decide in the open",
        text: "Decisions go in the wiki with the date and who was there.",
        category: "decisions",
      },
    ],
  });
  const current = await api(avery, "GET", base);
  const version = current?.version ?? 1;
  for (const key of ["avery", "jordan", "sam"] as PersonKey[]) {
    await api(p(key), "POST", `${base}/acknowledge`, { version });
  }
  const page = await open(`/team/${teamId}/agreement`, "Async first");
  await capture(page, "team_agreement", { height: 760 });
});

test("directory", async () => {
  const profiles: Record<string, { skills: string[]; timezone: string; askMeAbout: string }> = {
    avery: {
      skills: ["Go", "PostgreSQL", "Payments"],
      timezone: "America/New_York",
      askMeAbout: "Ledger and refunds",
    },
    jordan: {
      skills: ["Svelte", "Accessibility", "Design systems"],
      timezone: "Europe/London",
      askMeAbout: "The checkout UI",
    },
    sam: {
      skills: ["Go", "Kubernetes", "Observability"],
      timezone: "America/Los_Angeles",
      askMeAbout: "Deploys and alerts",
    },
    taylor: {
      skills: ["Testing", "Playwright", "Go"],
      timezone: "Africa/Lagos",
      askMeAbout: "Flaky tests",
    },
    morgan: {
      skills: ["Product", "Research"],
      timezone: "Europe/Stockholm",
      askMeAbout: "What customers ask for",
    },
    riley: {
      skills: ["Payments", "Fraud", "PostgreSQL"],
      timezone: "Asia/Manila",
      askMeAbout: "Chargebacks",
    },
  };
  for (const [key, profile] of Object.entries(profiles)) {
    await api(
      p(key as PersonKey),
      "PUT",
      `/api/users/${p(key as PersonKey).id}/directory-profile`,
      {
        ...profile,
        showTitle: true,
        showSkills: true,
        showTimezone: true,
        showAskMeAbout: true,
      },
    );
  }
  const page = await open(`/team/${teamId}/directory`, "Ask me about");
  await capture(page, "team_directory", { height: 760 });
});

test("onboarding", async () => {
  const base = `/api/teams/${teamId}/onboarding`;
  const template = await api(p("avery"), "POST", `${base}/templates`, {
    name: "Welcome to Phoenix Squad",
    description: "Everything a new teammate does in their first two weeks.",
    autoStart: true,
    steps: [
      { text: "Read the working agreement", link: "", dueOffsetDays: 1 },
      { text: "Set up your laptop and the dev environment", link: "", dueOffsetDays: 2 },
      { text: "Fill in your directory profile", link: "", dueOffsetDays: 3 },
      { text: "Pair with your buddy on a small fix", link: "", dueOffsetDays: 7 },
      { text: "Join the next retro and share one idea", link: "", dueOffsetDays: 14 },
    ],
  });
  await api(p("avery"), "POST", base, {
    templateId: template.id,
    userId: p("riley").id,
    buddyId: p("sam").id,
  });
  const started = await api(p("avery"), "GET", base);
  const onboarding = (Array.isArray(started) ? started : started?.onboardings)?.[0];
  for (const step of (onboarding?.steps ?? []).slice(0, 2)) {
    await api(p("riley"), "PUT", `${base}/${onboarding.id}/steps/${step.id}`, { done: true });
  }
  const page = await open(`/team/${teamId}/onboarding`, "Pair with your buddy on a small fix");
  await capture(page, "team_onboarding", { height: 760 });
});

test("availability", async () => {
  const days: Record<string, [number[], number]> = {
    avery: [[1, 2, 3, 4, 5], 80],
    jordan: [[1, 2, 3, 4], 70],
    sam: [[1, 2, 3, 4, 5], 60],
    taylor: [[2, 3, 4, 5], 75],
    morgan: [[1, 2, 3, 4, 5], 50],
    riley: [[1, 2, 3, 4, 5], 90],
  };
  for (const [key, [workingDays, focusPercent]] of Object.entries(days)) {
    await api(
      p("avery"),
      "PUT",
      `/api/teams/${teamId}/users/${p(key as PersonKey).id}/availability`,
      {
        workingDays,
        focusPercent,
      },
    );
  }
  const page = await open(`/team/${teamId}/availability`, "Focus %");
  await capture(page, "team_availability", { height: 640 });
});

test("check-in parking lot", async () => {
  const topics = [
    [
      "Do we still need the nightly payment reconciliation job?",
      "high",
      "avery",
      "Spotted in Jordan's check-in, worth ten minutes with Sam.",
    ],
    ["Flaky checkout tests block merges twice a week", "medium", "taylor", ""],
    ["Agree who answers support questions during the release", "low", "morgan", ""],
    [
      "Retire the legacy receipts service before the audit",
      "critical",
      "sam",
      "Needs a date and an owner.",
    ],
  ] as const;
  for (const [title, severity, owner, description] of topics) {
    await api(p("avery"), "POST", `/api/teams/${teamId}/parking-lot`, {
      title,
      severity,
      description,
      ownerId: p(owner).id,
    });
  }
  const page = p("avery").page;
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto(`/team/${teamId}/checkin`);
  const lot = page.getByTestId("parking-lot");
  await expect(lot).toBeVisible();
  if ((await page.getByTestId("parking-lot-item").count()) === 0) {
    await page.getByTestId("parking-lot-toggle").click();
  }
  await expect(page.getByTestId("parking-lot-item").first()).toBeVisible();
  await page.waitForTimeout(500);
  await capture(page, "team_parking_lot", { target: lot });
});
