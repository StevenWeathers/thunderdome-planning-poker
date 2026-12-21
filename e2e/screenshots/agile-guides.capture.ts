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

// each release has its own color, on the card and on its label
const releases = [
  { name: "Release 1: buy one thing", label: "Release 1", color: "green" },
  { name: "Release 2: come back and buy again", label: "Release 2", color: "blue" },
  { name: "Later", label: "Later", color: "yellow" },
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
  const storyIds: string[][] = releases.map(() => []);
  for (const activity of activities) {
    for (const [step, ...stories] of activity.steps) {
      const { id: columnId } = await api(facilitator, "POST", `${base}/columns`, {
        goalId,
        name: step,
      });
      for (const [release, name] of stories.entries()) {
        if (!name) continue;
        const story = await api(facilitator, "POST", `${base}/stories`, {
          goalId,
          columnId,
          color: releases[release].color,
        });
        storyIds[release].push(story.id);
        await api(facilitator, "PUT", `${base}/stories/${story.id}/name`, { name });
        await api(facilitator, "PUT", `${base}/stories/${story.id}/release`, {
          releaseId: releaseIds[release],
        });
      }
    }
  }

  const page = facilitator.page;
  await page.setViewportSize({ width: 1500, height: 900 });
  await page.goto(`/storyboard/${board.id}`);
  const socket = `/api/storyboard/${board.id}`;
  await sendEvents(facilitator, socket, [
    ...releases.map(({ label, color }) => ({ type: "add_label", value: { name: label, color } })),
  ]);
  let saved: { labels: { id: string; name: string }[] };
  await expect
    .poll(async () => {
      saved = await api(facilitator, "GET", base);
      return saved.labels?.length;
    })
    .toBe(releases.length);
  await sendEvents(facilitator, socket, [
    ...releases.flatMap(({ label }, release) =>
      storyIds[release].map((storyId) => ({
        type: "update_story_labels",
        value: { storyId, labelIds: [saved.labels.find((x) => x.name === label)!.id] },
      })),
    ),
  ]);
  await page.waitForTimeout(1500);

  // the app header goes before measuring, as hiding it moves everything up
  await tidy(page);
  // the map itself, from the column headings down to the last row of stories
  const top = (await page.getByText("Track delivery", { exact: true }).boundingBox())!.y - 20;
  const bottom = (await page.getByText("Suggest products").boundingBox())!.y + 118;
  await capture(page, "story_mapping_guide", {
    clip: { x: 0, y: top, width: 1424, height: bottom - top },
  });
  // a closer part of it for the guide's tile in the index
  const column = (await page.getByText("Search by name").boundingBox())!;
  await capture(page, "story_mapping_guide_tile", {
    clip: { x: 0, y: column.y - 140, width: 720, height: 405 },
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
