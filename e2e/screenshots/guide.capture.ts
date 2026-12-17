import { expect, test, Page } from "@playwright/test";
import * as path from "path";
import { setupDB } from "../fixtures/db/setup";
import {
  api,
  people,
  Person,
  PersonKey,
  playStories,
  seedPeople,
  sendEvents,
  signIn,
} from "./demo";

/**
 * The pictures of the user guide in docs/img, at the 1280 by 800 of the older ones, in the light theme and with the app
 * header. See screenshots/README.md.
 */
const guideDir = path.resolve(__dirname, "../../docs/img");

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

// no toasts or hover states left from setting the scene, and no animation caught halfway
async function shot(page: Page, name: string, tall?: { height: number }) {
  await page.addStyleTag({
    content: `*, *::before, *::after { transition: none !important; animation: none !important; caret-color: transparent !important; } [role="status"], .toast { display: none !important; }`,
  });
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
  await page.mouse.move(0, 0);
  await page.waitForTimeout(400);
  await page.screenshot({
    path: path.join(guideDir, `${name}.png`),
    ...(tall ? { fullPage: true, clip: { x: 0, y: 0, width: 1280, height: tall.height } } : {}),
  });
}

async function signedOut(browser, baseURL: string) {
  const context = await browser.newContext({
    baseURL,
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 1,
    colorScheme: "light",
  });
  await context.addInitScript(() => localStorage.setItem("theme", "light"));
  return { context, page: await context.newPage() };
}

test("register", async ({ browser, baseURL }) => {
  const { context, page } = await signedOut(browser, baseURL!);
  await page.goto("/register");
  await expect(page.locator('[name="yourName"]')).toBeVisible();
  await shot(page, "register");

  await page.locator('[name="yourName"]').fill("Avery Chen");
  await page.locator('[for="createFullAccount"]').click();
  await page.locator('[name="yourEmail"]').fill("avery@example.com");
  await page.locator('[name="yourPassword1"]').fill("a-long-passphrase-1");
  await page.locator('[name="yourPassword2"]').fill("a-long-passphrase-1");
  await shot(page, "register-details");
  await context.close();
});

test("login", async ({ browser, baseURL }) => {
  const { context, page } = await signedOut(browser, baseURL!);
  await page.goto("/login");
  await expect(page.getByRole("button", { name: "Login" }).first()).toBeVisible();
  await shot(page, "login");

  await page.getByText("Forgot Your Password?").first().click();
  await expect(page.getByText("Don't fret!")).toBeVisible();
  await shot(page, "password-retrieval");
  await context.close();
});

test("profile and account", async () => {
  const page = p("avery").page;
  await page.goto("/profile");
  await expect(page.getByTestId("profile-details")).toBeVisible();
  await shot(page, "profile-details");

  await page.getByRole("button", { name: "Delete Account" }).first().click();
  await shot(page, "delete-account");
  await page.keyboard.press("Escape");
});

test("api key", async () => {
  const page = p("avery").page;
  await page.goto("/profile?tab=connections");
  await page.getByTestId("apikey-create").click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.getByRole("dialog").getByRole("textbox").first().fill("Claude Code");
  await shot(page, "api-key");
});

const stories = [
  {
    name: "Checkout: save card for faster repeat purchases",
    type: "Story",
    referenceId: "PAY-142",
  },
  { name: "Show delivery estimate on the product page", type: "Story", referenceId: "PAY-139" },
  { name: "Order history export to CSV", type: "Story", referenceId: "PAY-151" },
  { name: "Payment fails silently when the session expires", type: "Bug", referenceId: "PAY-148" },
  { name: "Upgrade the payment provider SDK", type: "Task", referenceId: "PAY-150" },
];

async function newGame(name: string) {
  const facilitator = p("avery");
  const game = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/battles`,
    {
      name,
      pointValuesAllowed: ["1", "2", "3", "5", "8", "13", "?"],
      pointAverageRounding: "ceil",
      autoFinishVoting: false,
      plans: stories,
    },
  );
  for (const person of Object.values(crew)) {
    await person.page.goto(`/game/${game.id}`);
  }
  return game;
}

test("create a game", async () => {
  const page = p("avery").page;
  await page.goto("/games");
  const form = page.locator('form[name="createBattle"]');
  await expect(form).toBeVisible();
  await form.getByRole("textbox").first().fill("Sprint 24 Refinement");
  await shot(page, "create-game");
});

test("poker game", async () => {
  const game = await newGame("Sprint 24 Refinement");
  const fp = p("avery").page;
  await fp.getByTestId("plan-activate").first().click();
  const vote = (key: PersonKey, value: string) =>
    p(key).page.getByRole("radio", { name: value, exact: true }).first().click();
  const because = async (key: PersonKey, reason: string) => {
    const input = p(key).page.getByTestId("vote-reason-input");
    await input.fill(reason);
    await input.press("Enter");
  };

  for (const [key, value] of [
    ["avery", "5"],
    ["jordan", "5"],
    ["sam", "8"],
    ["taylor", "3"],
  ] as const) {
    await vote(key, value);
  }
  await because("avery", "Similar to the saved card form we built last quarter");
  await fp.waitForTimeout(800);
  await shot(fp, "game-session");

  await vote("morgan", "3");
  await vote("riley", "5");
  await because("sam", "The provider's tokenization API is new to us");
  await because("taylor", "The form is mostly there, we only need the vault call");
  await fp.getByTestId("voting-finish").click();
  await fp.getByTestId("story-needsinfo-toggle").check();
  await fp.getByTestId("story-needsinfo-note").fill("Which payment providers must it support?");
  await fp.getByTestId("story-discussion-save").click();
  await fp.waitForTimeout(800);
  await shot(fp, "game-results", { height: 1500 });
  expect(game.id).toBeTruthy();
});

test("game summary and clone", async () => {
  const game = await newGame("Sprint 24 Refinement");
  const facilitator = p("avery");
  const { plans } = await api(facilitator, "GET", `/api/battles/${game.id}`);
  const planId = (referenceId: string) => plans.find((s) => s.referenceId === referenceId).id;
  const everyone = (...values: string[]) =>
    (["avery", "jordan", "sam", "taylor", "morgan", "riley"] as const).map(
      (key, i) => [key, values[i]] as [PersonKey, string],
    );
  await playStories(crew, game.id, facilitator, [
    { planId: planId("PAY-142"), votes: everyone("5", "5", "5", "5", "5", "5"), points: "5" },
    { planId: planId("PAY-139"), votes: everyone("3", "3", "3", "3", "5", "2"), points: "3" },
    { planId: planId("PAY-151"), votes: everyone("2", "2", "2", "3", "2", "2"), points: "2" },
    {
      planId: planId("PAY-148"),
      votes: everyone("8", "13", "5", "8", "13", "3"),
      points: "8",
      rationale:
        "Needs a spike first, and the team will revisit it once the payment providers are known",
      needsInfo: "Which payment providers must it support?",
    },
  ]);
  await sendEvents(facilitator, `/api/arena/${game.id}`, [
    { type: "skip_plan", value: planId("PAY-150") },
    { type: "end_game", value: { endReason: "Completed" } },
  ]);

  const fp = facilitator.page;
  await fp.goto(`/game/${game.id}`);
  await expect(fp.getByTestId("game-summary")).toBeVisible();
  await shot(fp, "game-summary", { height: 900 });

  await fp.getByRole("button", { name: "Game Settings" }).click();
  await fp.getByRole("button", { name: "Clone Game" }).click();
  await expect(fp.getByRole("dialog")).toBeVisible();
  await shot(fp, "game-clone");
});

test("color legend", async () => {
  const facilitator = p("avery");
  const board = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/storyboards`,
    {
      storyboardName: "Checkout Experience",
      colorLegend: [
        { color: "green", legend: "Must have" },
        { color: "blue", legend: "Should have" },
        { color: "yellow", legend: "Could have" },
        { color: "red", legend: "Bug" },
        { color: "purple", legend: "Research" },
      ],
    },
  );
  const fp = facilitator.page;
  await fp.goto(`/storyboard/${board.id}`);
  await fp.getByRole("button", { name: "Storyboard Settings" }).click();
  await fp.getByTestId("colorlegend").click();
  await expect(fp.getByRole("dialog")).toBeVisible();
  await shot(fp, "color-legend");
});

const checkins: [PersonKey, string, string, string, boolean][] = [
  ["jordan", "Finished the saved cards form", "Wire the form to the payment provider", "", true],
  [
    "sam",
    "Reviewed the checkout pull requests",
    "Pair with Taylor on delivery estimates",
    "Waiting on staging access",
    false,
  ],
  ["taylor", "Delivery estimate designs", "Hand the designs over to Sam", "", true],
  ["morgan", "Fixed the flaky payment tests", "Look into the session expiry bug", "", true],
];

test("check-ins", async () => {
  const today = new Date().toLocaleDateString("en-CA");
  const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  for (const [key, yesterday, todayText, blockers, goalsMet] of checkins) {
    await api(p(key), "POST", `/api/teams/${teamId}/checkins`, {
      checkinDate: today,
      timeZone,
      yesterday: `<p>${yesterday}</p>`,
      today: `<p>${todayText}</p>`,
      blockers: blockers ? `<p>${blockers}</p>` : "",
      discuss: "",
      goalsMet,
    });
  }
  const fp = p("avery").page;
  await fp.goto(`/team/${teamId}/checkin`);
  await expect(fp.getByText(checkins[0][2])).toBeVisible();
  await shot(fp, "checkins");

  // the timezone is chosen with the picker above the list
  await fp.getByRole("button", { name: /Change timezone/ }).click();
  await expect(fp.locator(".tz-dropdown")).toBeVisible();
  await shot(fp, "timezone");
  await fp.goto(`/team/${teamId}/checkin`);

  await fp.getByRole("button", { name: "Check In", exact: true }).click();
  await expect(fp.getByRole("dialog")).toBeVisible();
  await shot(fp, "checkin-report");
});

test("retrospective", async () => {
  const facilitator = p("avery");
  const retro = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/retros`,
    {
      retroName: "Sprint 24 Retrospective",
      maxVotes: 3,
      brainstormVisibility: "visible",
      skipPrimeDirective: true,
    },
  );
  const fp = facilitator.page;
  for (const person of Object.values(crew)) {
    await person.page.goto(`/retro/${retro.id}`);
  }
  const firstInput = fp.getByPlaceholder("What worked well...");
  if (!(await firstInput.isVisible())) {
    await fp.getByRole("button", { name: "Next Phase" }).click();
  }
  for (const [key, placeholder, content] of [
    ["jordan", "What worked well...", "Pairing on the checkout flow caught bugs before review"],
    ["sam", "What worked well...", "Release went out with zero rollbacks"],
    ["taylor", "What needs improvement...", "Too many meetings in the middle of the sprint"],
    ["morgan", "What needs improvement...", "Flaky tests slowed every merge"],
    ["riley", "I want to ask...", "Can we agree on a definition of done for bugs?"],
  ] as const) {
    const input = p(key).page.getByPlaceholder(placeholder);
    await input.fill(content);
    await input.press("Enter");
  }
  await expect(fp.getByText("Release went out with zero rollbacks")).toBeVisible();
  await shot(fp, "retrospective");
});

// the Projects, Wiki and Roadmaps sections: a small Storefront project with two finished sprints, the one running, an epic
// on a release and a wiki page, then a roadmap of the team over it
test("projects, wiki and roadmaps", async () => {
  const facilitator = p("avery");
  const project = await api(facilitator, "POST", `/api/teams/${teamId}/projects`, {
    projectKey: "SHOP",
    name: "Storefront",
    description: "The customer facing shop: browsing, checkout and orders.",
  });
  const base = `/api/projects/${project.id}`;
  const options = await api(facilitator, "GET", `${base}/item-options`);
  const statuses = [...options.statuses].sort((a, b) => a.sortOrder - b.sortOrder);
  const statusId = (category: string) =>
    (statuses.find((s) => s.category === category && s.key !== "backlog" && s.name !== "Backlog") ??
      statuses.find((s) => s.category === category))!.id;
  const typeId = (key: string) =>
    (options.types.find((t) => t.key === key || t.name.toLowerCase() === key) ?? options.types[0])
      .id;
  const day = (offset: number) => {
    const d = new Date();
    d.setDate(d.getDate() + offset);
    return d.toISOString().slice(0, 10);
  };
  const sprintSpecs = [
    { name: "Sprint 22", goal: "Guest checkout", startDate: day(-28), endDate: day(-15) },
    { name: "Sprint 23", goal: "Faster product pages", startDate: day(-14), endDate: day(-1) },
    { name: "Sprint 24", goal: "Saved cards", startDate: day(-4), endDate: day(9) },
    { name: "Sprint 25", goal: "Wallets", startDate: day(10), endDate: day(23) },
  ];
  const sprints = [];
  for (const spec of sprintSpecs) {
    sprints.push(await api(facilitator, "POST", `${base}/sprints`, spec));
  }
  const release = await api(facilitator, "POST", `${base}/releases`, {
    name: "Checkout 2.0",
    description: "Saved cards, wallets and a faster checkout.",
    startDate: day(-28),
    targetDate: day(23),
  });
  const make = (data: Record<string, unknown>) =>
    api(facilitator, "POST", `${base}/items`, { assigneeIds: [], labels: [], ...data });

  for (const [sprint, title, points, who] of [
    [0, "Guest checkout without an account", "5", "jordan"],
    [0, "Show order totals with tax", "5", "riley"],
    [0, "Retry failed payment webhooks", "3", "morgan"],
    [1, "Lazy load product images", "3", "taylor"],
    [1, "Search with typo tolerance", "5", "sam"],
    [1, "Edit quantities in the cart", "5", "jordan"],
  ] as const) {
    await make({
      title,
      typeId: typeId("story"),
      statusId: statusId("done"),
      storyPoints: points,
      assigneeIds: [p(who).id],
      sprintId: sprints[sprint].id,
      releaseId: release.id,
    });
  }
  for (const [i, sprint] of [sprints[0], sprints[1]].entries()) {
    const { startDate, endDate } = sprintSpecs[i];
    await api(facilitator, "POST", `${base}/sprints/${sprint.id}/start`, { startDate, endDate });
    await api(facilitator, "POST", `${base}/sprints/${sprint.id}/complete`, {
      unfinished: "backlog",
    });
  }
  const epic = await make({
    title: "Faster, calmer checkout",
    typeId: typeId("epic"),
    statusId: statusId("in_progress"),
    startDate: day(-28),
    endDate: day(23),
    releaseId: release.id,
  });
  const star = await make({
    title: "Save card for repeat purchases",
    typeId: typeId("story"),
    statusId: statusId("in_progress"),
    storyPoints: "5",
    assigneeIds: [p("jordan").id],
    sprintId: sprints[2].id,
    releaseId: release.id,
    parentId: epic.id,
    description:
      "<p>Offer to keep the card on the customer's account after a successful payment, and let them pick it on the next order.</p><ul><li>Store a token from the provider, never the card number</li><li>Show the brand and last four digits at checkout</li></ul>",
  });
  for (const [title, type, status, points, who] of [
    ["Payment fails when the session expires", "bug", "in_progress", "3", "sam"],
    ["Delivery estimate on the product page", "story", "todo", "3", "taylor"],
    ["Upgrade the payment provider SDK", "task", "todo", "2", "morgan"],
    ["Address book at checkout", "story", "done", "3", "riley"],
  ] as const) {
    await make({
      title,
      typeId: typeId(type),
      statusId: statusId(status),
      storyPoints: points,
      assigneeIds: [p(who).id],
      sprintId: sprints[2].id,
      releaseId: release.id,
    });
  }
  for (const [title, points] of [
    ["Apple Pay and Google Pay", "8"],
    ["Reorder from a past order", "5"],
  ] as const) {
    await make({
      title,
      typeId: typeId("story"),
      statusId: statusId("todo"),
      storyPoints: points,
      sprintId: sprints[3].id,
    });
  }
  for (const title of ["Gift cards at checkout", "Show stock levels on the product page"]) {
    await make({ title, typeId: typeId("story"), statusId: statusId("todo"), storyPoints: "5" });
  }
  await api(facilitator, "POST", `${base}/sprints/${sprints[2].id}/start`, {
    startDate: sprintSpecs[2].startDate,
    endDate: sprintSpecs[2].endDate,
  });
  await api(facilitator, "POST", `${base}/items/${star.id}/comments`, {
    content: "Tokens come from the new SDK, so the upgrade has to land first.",
  });

  const specs = await api(facilitator, "POST", `${base}/wiki/pages`, {
    title: "Specs",
    bodyHtml: "<p>What we are building.</p>",
  });
  const decision = await api(facilitator, "POST", `${base}/wiki/pages`, {
    title: "Decision: saved cards",
    parentId: specs.id,
    bodyHtml:
      "<h2>Context</h2><p>Shoppers retype their card on every order, and repeat purchases drop at the payment step.</p>" +
      "<h2>Decision</h2><p>Saved cards will be tokenized by the payment provider, so we never store card numbers. The provider upgrade has to land first.</p>" +
      "<ul><li>Shoppers choose to save a card at checkout</li><li>Tokens are removed when an account is deleted</li></ul>",
  });

  const roadmap = await api(facilitator, "POST", `/api/teams/${teamId}/roadmaps`, {
    name: "Checkout 2.0",
    description: "The work that makes paying quicker.",
  });
  await api(facilitator, "POST", `/api/teams/${teamId}/roadmaps/${roadmap.id}/items`, {
    itemId: epic.id,
  });
  await api(facilitator, "POST", `/api/teams/${teamId}/roadmaps/${roadmap.id}/items`, {
    releaseId: release.id,
  });
  await api(facilitator, "POST", `/api/teams/${teamId}/roadmaps/${roadmap.id}/updates`, {
    health: "on_track",
    body: "Saved cards are in review and the payment provider upgrade lands this sprint.",
  });

  const fp = facilitator.page;
  const visit = async (route: string, ready: string, name: string) => {
    await fp.goto(route);
    await expect(fp.getByText(ready).locator("visible=true").first()).toBeVisible();
    await fp.waitForTimeout(1200);
    await shot(fp, name);
  };
  const projectPath = `/projects/${project.id}`;
  await visit(`${projectPath}/board`, "Save card for repeat purchases", "project-board");
  await visit(`${projectPath}/backlog`, "Gift cards at checkout", "project-backlog");
  await visit(`${projectPath}/items/${star.id}`, "Tokens come from the new SDK", "project-item");
  await visit(`${projectPath}/timeline`, "Faster, calmer checkout", "project-timeline");
  // a burndown of a sprint that began days ago is a short line, so show the velocity of the sprints before it
  await fp.goto(`${projectPath}/reports`);
  const velocity = fp.getByRole("heading", { name: "Velocity" }).first();
  await expect(velocity).toBeVisible();
  await velocity.evaluate((el) => el.scrollIntoView({ block: "start" }));
  await fp.evaluate(() => window.scrollBy(0, -140));
  await fp.waitForTimeout(1200);
  await shot(fp, "project-reports");
  await visit(
    `${projectPath}/wiki/${decision.id}`,
    "Saved cards will be tokenized",
    "project-wiki",
  );
  await visit(`/team/${teamId}/roadmaps/${roadmap.id}`, "Faster, calmer checkout", "roadmap");
});
