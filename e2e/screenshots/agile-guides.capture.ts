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
const crew = {} as Record<PersonKey, Person>;

test.beforeAll(async ({ browser }, testInfo) => {
  pool = setupDB({
    name: process.env.DB_NAME || "thunderdome",
    user: process.env.DB_USER || "thor",
    pass: process.env.DB_PASS || "odinson",
    port: process.env.DB_PORT || "5432",
    host: process.env.DB_HOST || "localhost",
  });
  const { seeded } = await seedPeople(pool);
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
        storyIds[release].push(story.id);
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
  // the map itself, from the activity headings down to the last row of stories
  const top = (await page.getByTestId("activity-heading").first().boundingBox())!.y - 12;
  const bottom = (await page.getByText("Suggest products").boundingBox())!.y + 118;
  await capture(page, "story_mapping_guide", {
    clip: { x: 0, y: top, width: 1424, height: bottom - top },
  });
  // a closer part of it for the guide's tile in the index
  const column = (await page.getByText("Search by name").boundingBox())!;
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
