import { test, expect } from "@playwright/test";
import { setupDB } from "../fixtures/db/setup";
import {
  Person,
  PersonKey,
  api,
  capture,
  people,
  seedPeople,
  sendEvents,
  signIn,
  tidy,
} from "./demo";

// the worked example of the Story Mapping guide, with a story, or none, for each release of each step
const activities = [
  {
    name: "Find a product",
    steps: [
      ["Search", "Search by name", "Filter by category", "Suggest products"],
      ["View a product", "See photo and price", "Read reviews", "Compare sizes"],
    ],
  },
  {
    name: "Fill the cart",
    steps: [
      ["Add an item", "Add to cart", "Change quantities", "Save for later"],
      ["Review the cart", "See items and total", "Apply a discount code", ""],
    ],
  },
  {
    name: "Check out",
    steps: [
      [
        "Give delivery details",
        "Type an address",
        "Reuse a saved address",
        "Choose a delivery slot",
      ],
      ["Pay", "Pay by card", "Pay with a digital wallet", "Pay later"],
    ],
  },
  {
    name: "Follow the order",
    steps: [
      ["Get a receipt", "Email a receipt", "See order history", "Text updates"],
      ["Track delivery", "", "Show the delivery status", "Follow the parcel on a map"],
    ],
  },
];

// each release has its own color
const releases = [
  { name: "Release 1: buy one thing", color: "green" },
  { name: "Release 2: come back and buy again", color: "blue" },
  { name: "Later", color: "yellow" },
];

let pool;
let facilitator: Person;
let teamId: string;
const crew = {} as Record<PersonKey, Person>;

test.beforeAll(async ({ browser }, testInfo) => {
  pool = setupDB({
    name: process.env.DB_NAME || "thunderdome",
    user: process.env.DB_USER || "thor",
    pass: process.env.DB_PASS || "odinson",
    port: process.env.DB_PORT || "5432",
    host: process.env.DB_HOST || "localhost",
  });
  const { seeded, team } = await seedPeople(pool);
  teamId = team.id;
  for (const { key } of people) {
    crew[key] = await signIn(browser, testInfo.project.use.baseURL!, seeded[key], key);
  }
  facilitator = crew.avery;
});

test.afterAll(async () => {
  await pool?.end();
});

test("story mapping guide", async () => {
  const board = await api(facilitator, "POST", `/api/users/${facilitator.id}/storyboards`, {
    storyboardName: "Online store checkout",
    colorLegend: releases.map((r) => ({ color: r.color, legend: r.name })),
  });
  const base = `/api/storyboards/${board.id}`;
  const releaseIds: string[] = [];
  for (const { name } of releases) {
    releaseIds.push((await api(facilitator, "POST", `${base}/releases`, { name })).id);
  }

  const { id: goalId } = await api(facilitator, "POST", `${base}/goals`, {
    name: "Sam can buy a product and know it is coming",
  });
  for (const activity of activities) {
    const stepIds: string[] = [];
    for (const [step, ...stories] of activity.steps) {
      const { id: columnId } = await api(facilitator, "POST", `${base}/columns`, {
        goalId,
        name: step,
      });
      stepIds.push(columnId);
      for (const [release, name] of stories.entries()) {
        if (!name) continue;
        const story = await api(facilitator, "POST", `${base}/stories`, {
          goalId,
          columnId,
          color: releases[release].color,
        });
        await api(facilitator, "PUT", `${base}/stories/${story.id}/name`, { name });
        await api(facilitator, "PUT", `${base}/stories/${story.id}/release`, {
          releaseId: releaseIds[release],
        });
      }
    }
    await api(facilitator, "POST", `${base}/activities`, {
      name: activity.name,
      columnIds: stepIds,
    });
  }

  const page = facilitator.page;
  await page.setViewportSize({ width: 1500, height: 900 });
  await page.goto(`/storyboard/${board.id}`);
  await page.getByTestId("swimlanes-toggle").click();
  await page.waitForTimeout(1500);

  // the app header goes before measuring, as hiding it moves everything up
  await tidy(page);
  // the map itself, from the activity headings down to the last release, without the empty unscheduled row
  const top = (await page.getByTestId("activity-heading").first().boundingBox())!.y - 12;
  const bottom = (await page.getByTestId("swimlane").last().boundingBox())!.y - 8;
  await capture(page, "story_mapping_guide", {
    clip: { x: 0, y: top, width: 1424, height: bottom - top },
  });
  // a closer part of it for the guide's tile in the index
  await capture(page, "story_mapping_guide_tile", {
    clip: { x: 0, y: top, width: 720, height: 405 },
  });
});

// the worked example of the Planning Poker guide: the first round, where the team is far apart
const firstRound: [PersonKey, string, string?][] = [
  ["avery", "5"],
  ["jordan", "5"],
  ["sam", "13", "The provider's way of storing cards is new to us"],
  ["taylor", "3", "The form exists, only one call is missing"],
  ["morgan", "5"],
  ["riley", "8"],
];

test("planning poker guide", async () => {
  const game = await api(facilitator, "POST", `/api/users/${facilitator.id}/battles`, {
    name: "Saved cards refinement",
    pointValuesAllowed: ["1", "2", "3", "5", "8", "13", "21", "?"],
    pointAverageRounding: "ceil",
    autoFinishVoting: false,
    plans: [{ name: "Remember a returning customer's card", type: "Story" }],
  });
  for (const person of Object.values(crew)) {
    await person.page.goto(`/game/${game.id}`);
  }
  const page = facilitator.page;
  await page.getByTestId("plan-activate").first().click();

  for (const [key, value, reason] of firstRound) {
    const player = crew[key].page;
    await player.getByRole("radio", { name: value, exact: true }).first().click();
    if (reason) {
      const input = player.getByTestId("vote-reason-input");
      await input.fill(reason);
      await input.press("Enter");
    }
  }
  await page.waitForTimeout(1000);

  // the tile shows the cards being voted on
  await tidy(page);
  const cards = (await page.getByRole("radio", { name: "1", exact: true }).first().boundingBox())!;
  await capture(page, "planning_poker_guide_tile", {
    clip: { x: 0, y: Math.max(cards.y - 128, 0), width: 720, height: 405 },
  });

  await page.getByTestId("voting-finish").click();
  await page.waitForTimeout(1000);
  // the address of the throwaway instance is of no use in the picture
  await page.evaluate(() => {
    for (const input of document.querySelectorAll("input")) {
      if (input.value.includes("/game/")) input.value = "https://thunderdome.dev/game/...";
    }
  });
  await capture(page, "planning_poker_guide", { height: 1044 });
});

// the worked example of the Retrospectives guide: what the team wrote, with the first four cards making one theme
const feedback: [PersonKey, "worked" | "improve", string][] = [
  ["sam", "improve", "Pull requests wait two days for a review"],
  ["taylor", "improve", "I didn't know a review was waiting on me"],
  ["jordan", "improve", "Big changes get put off until tomorrow"],
  ["morgan", "improve", "Finished work sits while we start new work"],
  ["riley", "worked", "Pairing on the checkout flow caught bugs early"],
  ["avery", "worked", "The release went out with no rollbacks"],
  ["sam", "improve", "The staging environment was down twice"],
];

test("retrospective guide", async () => {
  const retro = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/retros`,
    {
      retroName: "Sprint 24 Retrospective",
      maxVotes: 3,
      brainstormVisibility: "visible",
      skipPrimeDirective: true,
      discussionPhase: true,
    },
  );
  const socket = `/api/retro/${retro.id}`;
  for (const person of Object.values(crew)) {
    await person.page.goto(`/retro/${retro.id}`);
  }
  const page = facilitator.page;
  const placeholders = { worked: "What worked well...", improve: "What needs improvement..." };
  if (!(await page.getByPlaceholder(placeholders.worked).isVisible())) {
    await page.getByRole("button", { name: "Next Phase" }).click();
  }
  for (const [key, type, content] of feedback) {
    const input = crew[key].page.getByPlaceholder(placeholders[type]);
    await input.fill(content);
    await input.press("Enter");
  }

  let current;
  await expect
    .poll(async () => {
      current = await api(facilitator, "GET", `/api/retros/${retro.id}`);
      return current.items.length;
    })
    .toBe(feedback.length);
  const item = (n: number) => current.items.find((i) => i.content === feedback[n][2]);
  const theme = item(0).groupId;

  await page.getByRole("button", { name: "Next Phase" }).click();
  await sendEvents(facilitator, socket, [
    ...[1, 2, 3].map((n) => ({
      type: "group_item",
      value: { itemId: item(n).id, groupId: theme },
    })),
    { type: "group_name_change", value: { groupId: theme, name: "Reviews wait too long" } },
  ]);
  await page.waitForTimeout(1000);
  // the tile shows the cards being grouped into themes
  await tidy(page);
  const card = (await page.getByText(feedback[0][2]).first().boundingBox())!;
  await capture(page, "retrospective_guide_tile", {
    clip: { x: 0, y: Math.max(card.y - 130, 0), width: 720, height: 405 },
  });

  await page.getByRole("button", { name: "Next Phase" }).click();
  for (const [key, n] of [
    ["avery", 0],
    ["jordan", 0],
    ["sam", 0],
    ["taylor", 0],
    ["morgan", 0],
    ["riley", 6],
  ] as const) {
    await sendEvents(crew[key], socket, [
      { type: "group_vote", value: { groupId: item(n).groupId } },
    ]);
  }
  await page.waitForTimeout(1000);
  await page.getByRole("button", { name: "Next Phase" }).click();
  await page.waitForTimeout(1000);
  await sendEvents(facilitator, socket, [
    {
      type: "create_action",
      value: {
        content: "Try a fixed review time each morning this sprint, and report back",
        dueDate: new Date(Date.now() + 14 * 864e5).toISOString().slice(0, 10),
        groupId: theme,
        assignees: [crew.jordan.id],
      },
    },
  ]);
  await page.waitForTimeout(1000);
  await capture(page, "retrospective_guide", { height: 860 });
});

// the worked example of the Daily Standup guide: a blocker that is still there the next day
const standup: [PersonKey, string, string, string?][] = [
  [
    "sam",
    "Tried the saved card against the provider's test account",
    "Get the test account to accept a card",
    "The provider's test account still rejects every card",
  ],
  ["jordan", "Finished the saved card picker", "Show the card's brand and last digits"],
  ["taylor", "Built the form for removing a card", "Write its end-to-end test"],
  ["morgan", "Reviewed the card picker", "Add logging around payments"],
];

test("daily standup guide", async () => {
  const day = new Date().toLocaleDateString("en-CA");
  const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  for (const [key, yesterday, today, blockers] of standup) {
    await api(crew[key], "POST", `/api/teams/${teamId}/checkins`, {
      checkinDate: day,
      timeZone,
      yesterday: `<p>${yesterday}</p>`,
      today: `<p>${today}</p>`,
      blockers: blockers ? `<p>${blockers}</p>` : "",
      discuss: "",
      goalsMet: !blockers,
    });
  }
  const page = facilitator.page;
  // Jordan offers to help with it
  const checkins = await api(
    facilitator,
    "GET",
    `/api/teams/${teamId}/checkins?date=${day}&tz=${encodeURIComponent(timeZone)}`,
  );
  const blocked = checkins.find((c) => c.user.id === crew.sam.id);
  await api(crew.jordan, "POST", `/api/teams/${teamId}/checkins/${blocked.id}/help`);
  // the question too big for the standup is parked for the product owner
  await api(facilitator, "POST", `/api/teams/${teamId}/parking-lot`, {
    title: "Release without saved cards if the test account stays broken?",
    severity: "high",
    ownerId: facilitator.id,
  });

  await page.goto(`/team/${teamId}/checkin`);
  const blocker = page.getByText(standup[0][3]!);
  await expect(blocker).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  const card = (await blocker.boundingBox())!;
  await capture(page, "daily_standup_guide_tile", {
    clip: { x: 0, y: Math.max(card.y - 200, 0), width: 720, height: 405 },
  });
  await capture(page, "daily_standup_guide", { height: 1044 });
});

// a team project with a sprint of the saved card work, for the guides about planning and reviewing it
async function cardSprint(projectKey: string, name: string) {
  const project = await api(facilitator, "POST", `/api/teams/${teamId}/projects`, {
    projectKey,
    name,
  });
  const base = `/api/projects/${project.id}`;
  const options = await api(facilitator, "GET", `${base}/item-options`);
  const statusId = (category: string) =>
    options.statuses.find((s) => s.category === category && s.name !== "Backlog").id;
  const typeId = (key: string) => options.types.find((t) => t.key === key).id;
  const day = (offset: number) => new Date(Date.now() + offset * 864e5).toISOString().slice(0, 10);
  const sprint = await api(facilitator, "POST", `${base}/sprints`, {
    name: "Sprint 24",
    goal: "A returning customer can pay with a saved card",
    startDate: day(0),
    endDate: day(13),
  });
  const make = (title: string, points: string, who?: PersonKey, sprintId: string = sprint.id) =>
    api(facilitator, "POST", `${base}/items`, {
      title,
      typeId: typeId("story"),
      statusId: statusId("todo"),
      storyPoints: points,
      assigneeIds: who ? [crew[who].id] : [],
      labels: [],
      sprintId,
    });
  return { project, base, sprint, statusId, typeId, make };
}

test("sprint planning guide", async () => {
  const { project, base, sprint, make } = await cardSprint("PLAN", "Checkout");
  await make("Save a card at checkout", "5", "jordan");
  await make("Pay with a saved card", "5", "sam");
  await make("Show the card's brand and last four digits", "3", "sam");
  await make("Remove a saved card", "3", "taylor");
  await make("Record payment errors", "2", "morgan");
  for (const [key, points, daysOff] of [
    ["jordan", 8, 0],
    ["sam", 6, 2],
    ["taylor", 8, 4],
    ["morgan", 6, 0],
    ["riley", 8, 0],
  ] as const) {
    await api(facilitator, "PUT", `${base}/sprints/${sprint.id}/capacity/${crew[key].id}`, {
      points,
      hours: 0,
      daysOff,
      allocationPercent: 100,
    });
  }

  const page = facilitator.page;
  await page.goto(`/projects/${project.id}/sprints/${sprint.id}`);
  await expect(page.getByTestId("capacity-summary")).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  const title = (await page.getByTestId("sprint-title").boundingBox())!;
  const capacity = (await page.getByTestId("sprint-capacity").boundingBox())!;
  const top = title.y - 40;
  await capture(page, "sprint_planning_guide_tile", {
    clip: { x: capacity.x, y: capacity.y, width: 720, height: 405 },
  });
  await capture(page, "sprint_planning_guide", {
    clip: { x: 0, y: top, width: 1280, height: capacity.y + capacity.height + 16 - top },
  });
});

test("sprint review guide", async () => {
  const { project, base, sprint, statusId, make } = await cardSprint("SHOW", "Saved cards");
  const finished = [
    await make("Save a card at checkout", "5", "jordan"),
    await make("Pay with a saved card", "5", "sam"),
    await make("Record payment errors", "2", "morgan"),
  ];
  await make("Remove a saved card", "3", "taylor");
  await api(facilitator, "POST", `${base}/sprints/${sprint.id}/start`, {
    startDate: sprint.startDate,
    endDate: sprint.endDate,
  });
  finished.push(await make("Show the card's brand and last four digits", "3", "jordan"));
  for (const item of finished) {
    await api(facilitator, "PATCH", `${base}/items/${item.id}`, { statusId: statusId("done") });
  }

  // the running sprint's finished items are copied into the review
  const review = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/sprint-reviews`,
    { name: "Sprint 24 review", sprintId: sprint.id, projectIds: [project.id] },
  );
  const path = `/api/sprint-reviews/${review.id}`;
  const socket = `/api/sprint-review/${review.id}`;
  const send = (person: Person, type: string, value: unknown) =>
    sendEvents(person, socket, [{ type, value }]);
  const current = () => api(facilitator, "GET", path);
  // riley is from customer support, who came to see it
  for (const key of ["avery", "jordan", "sam", "morgan", "riley"] as const) {
    await crew[key].page.goto(`/sprint-review/${review.id}`);
    await expect(crew[key].page.getByRole("heading", { name: "Sprint 24 review" })).toBeVisible();
  }

  const items: { id: string; title: string }[] = (await current()).items;
  const item = (title: string) => items.find((i) => i.title === title)!.id;
  for (const [title, key] of [
    ["Save a card at checkout", "jordan"],
    ["Pay with a saved card", "sam"],
    ["Record payment errors", "morgan"],
    ["Show the card's brand and last four digits", "jordan"],
  ] as const) {
    await send(facilitator, "item_details", {
      itemId: item(title),
      presenterId: crew[key].id,
      presenterName: "",
      timeboxMinutes: 5,
    });
  }
  await send(facilitator, "current_item", { itemId: item("Save a card at checkout") });
  await send(facilitator, "item_status", {
    itemId: item("Save a card at checkout"),
    status: "shown",
  });
  const paying = item("Pay with a saved card");
  await send(facilitator, "current_item", { itemId: paying });
  const say = (person: Person, itemId: string, content: string) =>
    send(person, "feedback_add", { itemId, content: `<p>${content}</p>`, parentId: "" });
  const question = "What does a customer see when their saved card has expired?";
  await say(crew.riley, paying, question);
  await say(crew.morgan, paying, "Paying took two taps on my phone. Much quicker than before.");

  const viewer = crew.jordan.page;
  await expect(viewer.getByText("Much quicker than before")).toBeVisible();
  await viewer.waitForTimeout(1000);
  await tidy(viewer);
  const heading = async () =>
    (await viewer.getByRole("heading", { name: "Sprint 24 review" }).boundingBox())!;
  const bottomOf = async (testId: string) => {
    const box = (await viewer.getByTestId(testId).filter({ visible: true }).boundingBox())!;
    return box.y + box.height;
  };
  const shot = async (name: string) => {
    const top = (await heading()).y - 16;
    const bottom = (await bottomOf("sprint-review-feedback")) + 32;
    await capture(viewer, name, { clip: { x: 0, y: top, width: 1280, height: bottom - top } });
  };
  const panel = (await viewer
    .getByRole("heading", { name: "Pay with a saved card" })
    .boundingBox())!;
  await capture(viewer, "sprint_review_guide_tile", {
    clip: { x: panel.x - 16, y: panel.y - 16, width: 720, height: 405 },
  });
  await shot("sprint_review_guide");

  const asked = (await current()).feedback.find((f) => f.content.includes(question)).id;
  await api(facilitator, "POST", `${path}/feedback/${asked}/actions`, {
    content: "Agree with support what a customer with an expired card sees",
    dueDate: sprint.endDate,
    assigneeIds: [crew.sam.id],
  });
  await api(facilitator, "POST", `${path}/feedback/${asked}/work-item`, { projectId: project.id });
  // asked for over the API, so the page hears of it when the review is next sent
  await send(facilitator, "item_status", { itemId: paying, status: "shown" });
  await send(facilitator, "current_item", { itemId: item("Record payment errors") });
  await viewer.reload();
  await viewer.getByRole("button", { name: /Pay with a saved card/ }).click();
  await expect(viewer.getByTestId("sprint-review-action")).toBeVisible();
  await viewer.waitForTimeout(1000);
  await tidy(viewer);
  await shot("sprint_review_guide_follow_ups");

  for (const title of ["Record payment errors", "Show the card's brand and last four digits"]) {
    await send(facilitator, "current_item", { itemId: item(title) });
    await send(facilitator, "item_status", { itemId: item(title), status: "shown" });
  }
  await send(facilitator, "current_item", { itemId: "" });
  await say(crew.riley, "", "Removing a saved card is what support expects to be asked for next.");
  await say(facilitator, "", "Agreed, it goes into the next sprint.");
  await send(facilitator, "complete_review", "");
  await viewer.reload();
  await expect(viewer.getByTestId("sprint-review-attendees")).toBeVisible();
  await expect(viewer.getByText("it goes into the next sprint")).toBeVisible();
  await viewer.waitForTimeout(1000);
  await tidy(viewer);
  await shot("sprint_review_guide_summary");
});

test("backlog refinement guide", async () => {
  const { project, base, make } = await cardSprint("REF", "Payments");
  const story = await make("Pay with a saved card", "3");
  await api(facilitator, "PATCH", `${base}/items/${story.id}`, {
    description:
      "<p>As a returning customer I want to pay with the card I saved, so that I don't have to type it again.</p>",
  });
  for (const criterion of [
    {
      text: "The saved card is offered first",
      given: "a customer with a saved card",
      when: "they check out",
      then: "the card is selected, with its brand and last four digits",
    },
    {
      text: "An expired card isn't offered",
      given: "a saved card that has expired",
      when: "the customer checks out",
      then: "they are asked for another card",
    },
    { text: "Another card can still be used" },
  ]) {
    await api(facilitator, "POST", `${base}/items/${story.id}/acceptance-criteria`, {
      given: "",
      when: "",
      then: "",
      ...criterion,
    });
  }

  const page = facilitator.page;
  await page.goto(`/projects/${project.id}/items/${story.id}`);
  await expect(page.getByTestId("acceptance-criterion").first()).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  const criteria = (await page.getByTestId("acceptance-criterion").first().boundingBox())!;
  await capture(page, "backlog_refinement_guide_tile", {
    clip: {
      x: Math.max(criteria.x - 24, 0),
      y: Math.max(criteria.y - 120, 0),
      width: 720,
      height: 405,
    },
  });
  await capture(page, "backlog_refinement_guide", { height: 1044 });
});

// cards spread over the board's columns, for the Scrum and Kanban guides
const boardCards: [string, string, PersonKey?][] = [
  ["Remove a saved card", "todo"],
  ["Email a receipt after payment", "todo"],
  ["Pay with a saved card", "in_progress", "sam"],
  ["Show the card's brand and last four digits", "in_progress", "taylor"],
  ["Record payment errors", "in_progress", "morgan"],
  ["Save a card at checkout", "done", "jordan"],
];

// the tile is framed on the text given, so that the Scrum and Kanban ones differ
async function captureBoard(projectId: string, name: string, tileFrom: string) {
  const page = facilitator.page;
  await page.goto(`/projects/${projectId}/board`);
  await expect(page.getByText(boardCards[0][0])).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  const from = (await page.getByText(tileFrom).first().boundingBox())!;
  await capture(page, `${name}_tile`, {
    clip: { x: Math.max(from.x - 40, 0), y: Math.max(from.y - 110, 0), width: 720, height: 405 },
  });
  await capture(page, name, { height: 900 });
}

test("scrum guide", async () => {
  const { project, base, sprint, statusId, make } = await cardSprint("SCR", "Saved card checkout");
  for (const [title, category, who] of boardCards) {
    const item = await make(title, "3", who);
    await api(facilitator, "PATCH", `${base}/items/${item.id}`, { statusId: statusId(category) });
  }
  await api(facilitator, "POST", `${base}/sprints/${sprint.id}/start`, {
    startDate: sprint.startDate,
    endDate: sprint.endDate,
  });
  await captureBoard(project.id, "scrum_guide", "A returning customer can pay with a saved card");
});

test("kanban guide", async () => {
  const project = await api(facilitator, "POST", `/api/teams/${teamId}/projects`, {
    projectKey: "FLOW",
    name: "Payments support",
    disabledFeatures: ["sprints"],
  });
  const base = `/api/projects/${project.id}`;
  const options = await api(facilitator, "GET", `${base}/item-options`);
  const statusId = (category: string) =>
    options.statuses.find((s) => s.category === category && s.name !== "Backlog").id;
  for (const [title, category, who] of boardCards) {
    const item = await api(facilitator, "POST", `${base}/items`, {
      title,
      typeId: options.types.find((t) => t.key === "story").id,
      statusId: statusId("todo"),
      assigneeIds: who ? [crew[who].id] : [],
      labels: [],
    });
    await api(facilitator, "PATCH", `${base}/items/${item.id}`, { statusId: statusId(category) });
  }
  await api(facilitator, "PUT", `${base}/board-limits`, { in_progress: 3 });
  await captureBoard(project.id, "kanban_guide", boardCards[0][0]);
});

test("shape up guide", async () => {
  const project = await api(facilitator, "POST", `/api/teams/${teamId}/projects`, {
    projectKey: "BET",
    name: "Saved card payments",
    disabledFeatures: ["backlog", "roadmaps"],
    enabledFeatures: ["cycles", "cooldown", "pitches", "hillCharts"],
  });
  const base = `/api/projects/${project.id}`;
  const options = await api(facilitator, "GET", `${base}/item-options`);
  const typeId = (key: string) => options.types.find((t) => t.key === key).id;
  const day = (offset: number) => new Date(Date.now() + offset * 864e5).toISOString().slice(0, 10);
  const cycle = await api(facilitator, "POST", `${base}/sprints`, {
    name: "Cycle 4",
    startDate: day(-14),
    endDate: day(27),
  });
  const make = (title: string, key: string, more: Record<string, unknown> = {}) =>
    api(facilitator, "POST", `${base}/items`, {
      title,
      typeId: typeId(key),
      assigneeIds: [],
      labels: [],
      ...more,
    });
  const pitch = await make("Pay with a saved card", "pitch", {
    description: "<p>Returning customers retype their card on every order.</p>",
  });
  await api(facilitator, "PUT", `${base}/items/${pitch.id}/pitch`, {
    appetite: "big",
    state: "ready",
  });
  await api(facilitator, "PUT", `${base}/item-sprint`, {
    itemIds: [pitch.id],
    sprintId: cycle.id,
  });
  const scopes: [string, number][] = [
    ["Save a card", 74],
    ["Pay with it", 28],
    ["Forget a card", 56],
    ["Show the card's brand", 12],
  ];
  for (const [title, position] of scopes) {
    const scope = await make(title, "story", { parentId: pitch.id, sprintId: cycle.id });
    await api(facilitator, "PUT", `${base}/items/${scope.id}/hill-position`, { position });
  }

  const page = facilitator.page;
  await page.setViewportSize({ width: 1280, height: 1400 });
  await page.goto(`/projects/${project.id}/items/${pitch.id}`);
  const chart = page.getByTestId("hill-chart");
  await expect(chart).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  const box = (await chart.boundingBox())!;
  const clip = { x: box.x - 16, y: box.y - 16, width: box.width + 32 };
  await capture(page, "shape_up_guide_tile", {
    clip: { ...clip, height: Math.round((clip.width * 9) / 16) },
  });
  await capture(page, "shape_up_guide", { clip: { ...clip, height: box.height + 32 } });
});

test("ways of working guide", async () => {
  const page = facilitator.page;
  await page.goto(`/team/${teamId}/projects`);
  await page.getByRole("button", { name: "Create Project" }).click();
  const pattern = page.getByTestId("project-pattern");
  await expect(pattern).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  // the dialog itself, in the middle of the picture, without the page behind it
  await pattern.scrollIntoViewIfNeeded();
  const box = (await pattern.boundingBox())!;
  const dialog = { x: box.x - 12, y: box.y - 16, width: box.width + 24 };
  await capture(page, "ways_of_working_guide_tile", {
    clip: { ...dialog, height: Math.round((dialog.width * 9) / 16) },
  });
  await capture(page, "ways_of_working_guide", {
    clip: { ...dialog, height: Math.min(box.height + 32, 800 - dialog.y) },
  });
});

// a project of the demo team for one of the Project Management guides
async function guideProject(projectKey: string, name: string) {
  const project = await api(facilitator, "POST", `/api/teams/${teamId}/projects`, {
    projectKey,
    name,
  });
  const base = `/api/projects/${project.id}`;
  const options = await api(facilitator, "GET", `${base}/item-options`);
  const make = (title: string, more: Record<string, unknown> = {}, typeKey = "story") =>
    api(facilitator, "POST", `${base}/items`, {
      title,
      typeId: options.types.find((t) => t.key === typeKey).id,
      assigneeIds: [],
      labels: [],
      ...more,
    });
  return { project, base, options, make };
}

// the whole width, and a closer part from the element given for the guide's tile
async function captureFrom(testId: string, name: string, height: number, above = 16) {
  const page = facilitator.page;
  await expect(page.getByTestId(testId).first()).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  const from = (await page.getByTestId(testId).first().boundingBox())!;
  const top = Math.max(from.y - above, 0);
  // the page's own links to guides would be noise in a guide's picture
  await page.evaluate(() =>
    document.querySelectorAll('a[href^="/guides/"]').forEach((a) => a.remove()),
  );
  await capture(page, `${name}_tile`, {
    clip: { x: Math.max(from.x - 16, 0), y: top, width: 720, height: 405 },
  });
  const bottom = await page.evaluate(() => document.documentElement.scrollHeight);
  await capture(page, name, {
    clip: { x: 0, y: top, width: 1280, height: Math.min(bottom - top, height) },
  });
}

test("prioritization guide", async () => {
  const { project, base, make } = await guideProject("RANK", "Ideas");
  const model = await api(facilitator, "PUT", `${base}/scoring`, { model: "rice" });
  const field = (role: string) => model.inputs.find((i) => i.role === role).fieldId;
  for (const [title, reach, impact, confidence, effort] of [
    ["Saved cards", 800, 2, 80, 4],
    ["A new home page", 2000, 1, 30, 10],
    ["Gift wrapping", 150, 1, 50, 2],
  ] as const) {
    await make(title, {
      customFields: {
        [field("reach")]: reach,
        [field("impact")]: impact,
        [field("confidence")]: confidence,
        [field("effort")]: effort,
      },
    });
  }
  await api(facilitator, "POST", `${base}/scoring/rank`, {});
  await facilitator.page.goto(`/projects/${project.id}/backlog`);
  await captureFrom("backlog", "prioritization_guide", 420);
  // a project that still scores stops the next run deleting the demo team
  await api(facilitator, "DELETE", `${base}/scoring`);
});

test("tech debt guide", async () => {
  const { project, make } = await guideProject("DEBT", "Storefront upkeep");
  for (const [title, impact, effort] of [
    ["The nightly receipt job fails and is restarted by hand", "high", "low"],
    ["Checkout totals are worked out in two places", "medium", "medium"],
    ["The image library is two major versions behind", "medium", "high"],
  ]) {
    await make(title, { techDebt: true, debtImpact: impact, debtEffort: effort });
  }
  await make("Pay with a saved card");
  await facilitator.page.goto(`/projects/${project.id}/reports`);
  await captureFrom("tech-debt-ages", "tech_debt_guide", 440, 56);
});

test("postmortem guide", async () => {
  const { project, base, options, make } = await guideProject("OPS", "Operations");
  const incidentType = "incident";
  const ago = (days: number, minutes = 0) =>
    new Date(Date.now() - days * 864e5 + minutes * 6e4).toISOString();
  for (const [title, severity, days, detect, resolve] of [
    ["Payments failing at checkout", "sev1", 3, 6, 40],
    ["Receipts arriving late", "sev3", 12, 45, 180],
    ["Search returning no results", "sev2", 40, 10, 75],
  ] as const) {
    const item = await make(title, {}, incidentType);
    await api(facilitator, "PUT", `${base}/items/${item.id}/incident`, {
      severity,
      startedAt: ago(days),
      detectedAt: ago(days, detect),
      resolvedAt: ago(days, resolve),
    });
  }
  await facilitator.page.goto(`/projects/${project.id}/incidents`);
  await captureFrom("incidents-summary", "postmortem_guide", 720);
});

test("feedback loop guide", async () => {
  const { base } = await guideProject("IDEA", "Customer ideas");
  const slug = "checkout-ideas";
  await api(facilitator, "PUT", `${base}/feedback/portal`, {
    enabled: true,
    slug,
    title: "Checkout ideas",
    description: "Tell us what would make buying easier.",
    moderate: false,
    requireLogin: false,
  });
  const portal = await api(facilitator, "GET", `/api/shared/feedback/${slug}`);
  // the portal turns away a form sent as soon as it was opened
  await facilitator.page.waitForTimeout(5000);
  for (const [title, body] of [
    ["Export my orders", "I share figures with my accountant every month."],
    ["Pay with a saved card", "Typing the number each time is a chore."],
    ["Deliver to a pickup point", "I am rarely at home."],
  ]) {
    await api(facilitator, "POST", `/api/shared/feedback/${slug}/posts`, {
      title,
      body,
      token: portal.formToken,
    });
  }
  const page = facilitator.page;
  await page.goto(`/feedback/${slug}`);
  await expect(page.getByText("Export my orders")).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  // the ideas and their votes, without the form above them
  const heading = (await page.getByRole("heading", { name: "Ideas", exact: true }).boundingBox())!;
  const last = (await page.getByText("Export my orders").boundingBox())!;
  const list = { x: heading.x - 16, y: heading.y - 16, width: 928 };
  await capture(page, "feedback_loop_guide_tile", {
    clip: { ...list, width: 720, height: 405 },
  });
  await capture(page, "feedback_loop_guide", {
    clip: { ...list, height: Math.max(last.y - list.y + 90, 405) },
  });
});

// the organization the Feedback and Growth guides need, holding the demo team and its people
let guideOrg = "";
async function guideOrganization() {
  if (guideOrg) return guideOrg;
  const name = "Guide Works";
  await pool.query(`DELETE FROM thunderdome.organization WHERE name = $1`, [name]);
  const org = await api(facilitator, "POST", `/api/users/${facilitator.id}/organizations`, {
    name,
  });
  for (const person of people.slice(1)) {
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
      [org.id, crew[person.key].id],
    );
  }
  guideOrg = org.id;
  return guideOrg;
}

test("soia guide", async () => {
  const orgId = await guideOrganization();
  const page = facilitator.page;
  await page.goto(`/organization/${orgId}/review-templates`);
  await page.getByTestId("review-starter-soia").click();
  await page.getByRole("button", { name: "Preview" }).first().click();
  await expect(page.getByText("What did you see or hear?")).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  await page.evaluate(() =>
    document.querySelectorAll('a[href^="/guides/"]').forEach((a) => a.remove()),
  );
  const first = (await page.getByText("When and where did it happen?").boundingBox())!;
  const last = (await page.getByText("What should happen next?").boundingBox())!;
  const clip = { x: Math.max(first.x - 32, 0), y: Math.max(first.y - 66, 0), width: 720 };
  await capture(page, "soia_guide_tile", { clip: { ...clip, height: 405 } });
  await capture(page, "soia_guide", {
    clip: {
      ...clip,
      // to the right edge of the cards, which the sidebar keeps off center
      width: page.viewportSize()!.width - clip.x - 16,
      height: Math.max(last.y - clip.y + 220, 405),
    },
  });
});

test("receiving feedback guide", async () => {
  for (const [from, message] of [
    ["sam", "In planning you asked what we were unsure of. It got me to speak up."],
    [
      "taylor",
      "Your review comment on the payments change read as a verdict. A question would help.",
    ],
    ["morgan", "The demo notes you sent saved me an hour with the customer."],
  ] as const) {
    await api(crew[from], "POST", "/api/private-feedback", {
      recipientId: facilitator.id,
      message,
    });
  }
  const received = await api(
    facilitator,
    "GET",
    "/api/private-feedback?box=received&limit=20&offset=0",
  );
  for (const entry of Array.isArray(received) ? received : received.items) {
    await api(facilitator, "POST", `/api/private-feedback/${entry.id}/read`, {});
  }
  await facilitator.page.goto("/private-feedback");
  await captureFrom("private-feedback-entry", "receiving_feedback_guide", 420, 10);
});

test("one-on-one guide", async () => {
  const organizationId = await guideOrganization();
  const day = new Date().toISOString().slice(0, 10);
  const created = await api(facilitator, "POST", "/api/one-on-ones", {
    organizationId,
    userId: crew.sam.id,
    frequency: "biweekly",
    date: day,
  });
  await api(crew.sam, "POST", `/api/one-on-ones/${created.id}/accept`, {});
  const detail = await api(facilitator, "GET", `/api/one-on-ones/${created.id}`);
  const items = `/api/one-on-ones/${created.id}/meetings/${detail.meetings[0].id}/items`;
  for (const [who, kind, content] of [
    ["sam", "topic", "Migration work is lonely"],
    ["sam", "topic", "What would a move to tech lead take?"],
    ["avery", "topic", "Your demo went down well"],
    ["avery", "action", "Ask Taylor to pair on the migration twice a week"],
  ] as const) {
    await api(who === "sam" ? crew.sam : facilitator, "POST", items, { kind, content });
  }
  const page = facilitator.page;
  await page.goto(`/one-on-ones/${created.id}`);
  await expect(page.getByText("Migration work is lonely")).toBeVisible();
  await page.waitForTimeout(1000);
  await tidy(page);
  await page.evaluate(() =>
    document.querySelectorAll('a[href^="/guides/"]').forEach((a) => a.remove()),
  );
  const first = (await page.getByText("Migration work is lonely").boundingBox())!;
  await capture(page, "one_on_one_guide_tile", {
    clip: { x: Math.max(first.x - 60, 0), y: Math.max(first.y - 110, 0), width: 720, height: 405 },
  });
  await capture(page, "one_on_one_guide", { height: 900 });
});

test("test management guide", async () => {
  const project = await api(facilitator, "POST", `/api/teams/${teamId}/projects`, {
    projectKey: "PASS",
    name: "Passkeys",
    enabledFeatures: ["tests"],
  });
  const base = `/api/projects/${project.id}`;
  const cases = [];
  for (const title of [
    "Sign in with a registered passkey",
    "Reject an unknown passkey",
    "Remove a passkey",
    "Add a second passkey",
  ]) {
    cases.push(await api(facilitator, "POST", `${base}/test-cases`, { title }));
  }
  const plan = await api(facilitator, "POST", `${base}/test-plans`, {
    name: "Release smoke test",
    caseIds: cases.map((c) => c.id),
  });
  const run = await api(facilitator, "POST", `${base}/test-plans/${plan.id}/runs`, {
    build: "2.4.0-rc1",
    environment: "Staging",
  });
  for (const [index, status] of ["passed", "failed", "passed"].entries()) {
    const { id, revision } = cases[index];
    await api(facilitator, "POST", `${base}/test-runs/${run.id}/cases/${id}/results`, {
      status,
      revision,
    });
  }
  await facilitator.page.goto(`/projects/${project.id}/tests/runs/${run.id}`);
  await captureFrom("test-counts", "test_management_guide", 720, 150);
});
