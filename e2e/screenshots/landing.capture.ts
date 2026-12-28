import { expect, test } from "@playwright/test";
import { setupDB } from "../fixtures/db/setup";
import * as path from "path";
import {
  api,
  capture,
  playStories,
  people,
  Person,
  PersonKey,
  previewDir,
  seedPeople,
  sendEvents,
  signIn,
  stamp,
  tidy,
} from "./demo";

const crew: Record<string, Person> = {};
let teamId = "";
const p = (key: PersonKey) => crew[key];
// what the projects scene made, for the scenes that plan across it
const storefront = {
  projectId: "",
  releaseId: "",
  epicIds: [] as string[],
  itemIds: [] as string[],
};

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

const pokerStories = [
  {
    name: "Checkout: save card for faster repeat purchases",
    type: "Story",
    referenceId: "PAY-142",
  },
  { name: "Show delivery estimate on the product page", type: "Story", referenceId: "PAY-139" },
  { name: "Order history export to CSV", type: "Story", referenceId: "PAY-151" },
  { name: "Payment fails silently when the session expires", type: "Bug", referenceId: "PAY-148" },
  { name: "Upgrade the payment provider SDK", type: "Task", referenceId: "PAY-150" },
  { name: "Apply promo codes to subscriptions", type: "Story", referenceId: "PAY-155" },
];

test("poker planning", async () => {
  const facilitator = p("avery");
  const game = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/battles`,
    {
      name: "Sprint 24 Refinement",
      pointValuesAllowed: ["1", "2", "3", "5", "8", "13", "21", "?", "☕️"],
      pointAverageRounding: "ceil",
      autoFinishVoting: false,
      plans: pokerStories,
    },
  );

  for (const person of Object.values(crew)) {
    await person.page.goto(`/game/${game.id}`);
  }
  const fp = facilitator.page;
  await fp.getByTestId("plan-activate").first().click();

  const vote = async (key: PersonKey, value: string) => {
    await p(key).page.getByRole("radio", { name: value, exact: true }).first().click();
  };
  // a short reason goes with the vote, and stays private until the votes are revealed
  const because = async (key: PersonKey, reason: string) => {
    const input = p(key).page.getByTestId("vote-reason-input");
    await input.fill(reason);
    await input.press("Enter");
  };

  // most of the team has voted, a couple are still thinking
  for (const [key, value] of [
    ["avery", "5"],
    ["jordan", "5"],
    ["sam", "8"],
    ["taylor", "3"],
  ] as const) {
    await vote(key, value);
  }
  await because("avery", "Similar to the saved card form we built last quarter");
  await fp.waitForTimeout(1000);
  await capture(fp, "poker_game", { height: 980 });

  await vote("morgan", "3");
  await vote("riley", "5");
  await because("sam", "The provider's tokenization API is new to us");
  await because("taylor", "The form is mostly there, we only need the vault call");
  await because("morgan", "Agree with Taylor");
  await fp.getByTestId("voting-finish").click();
  // who needs to explain first, the reasons and what the story is missing, for the facilitator to settle
  await fp.getByTestId("story-needsinfo-toggle").check();
  await fp.getByTestId("story-needsinfo-note").fill("Which payment providers must it support?");
  await fp.getByTestId("story-discussion-save").click();
  await fp.waitForTimeout(1000);
  await capture(fp, "poker_results", { height: 1480 });

  await fp.getByRole("button", { name: "Import Stories" }).click();
  const importDialog = fp.getByRole("dialog");
  await expect(importDialog).toBeVisible();
  await capture(fp, "poker_import", { target: importDialog });
  await fp.keyboard.press("Escape");
});

// a finished game: what the team pointed, where it disagreed and what is still missing
test("poker planning summary", async () => {
  const facilitator = p("avery");
  const game = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/battles`,
    {
      name: "Sprint 24 Refinement",
      pointValuesAllowed: ["1", "2", "3", "5", "8", "13", "21", "?"],
      pointAverageRounding: "ceil",
      autoFinishVoting: false,
      plans: pokerStories,
    },
  );
  const { plans } = await api(facilitator, "GET", `/api/battles/${game.id}`);
  const planId = (referenceId: string) => plans.find((s) => s.referenceId === referenceId).id;
  for (const person of Object.values(crew)) {
    await person.page.goto(`/game/${game.id}`);
  }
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
  await fp.waitForTimeout(1000);
  await capture(fp, "poker_summary", { height: 980 });
});

test("poker planning setup", async () => {
  const page = p("avery").page;
  await page.goto("/games");
  const form = page.locator('div.p-6:has(form[name="createBattle"])');
  await expect(form).toBeVisible();
  await page.waitForTimeout(500);
  await capture(page, "poker_create", { target: form, height: 760 });
});

test("affinity estimation", async () => {
  const facilitator = p("avery");
  const columns = ["3", "2", "2", "5", "8", "5"];
  const unsized = { name: "Refunds to a different card", type: "Story", referenceId: "PAY-158" };
  const game = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/battles`,
    {
      name: "Q1 Backlog Sizing",
      pointValuesAllowed: ["1", "2", "3", "5", "8", "13", "?"],
      pointAverageRounding: "ceil",
      votingMode: "affinity",
      plans: [...pokerStories, unsized],
    },
  );

  for (const person of Object.values(crew)) {
    await person.page.goto(`/game/${game.id}`);
  }
  const fp = facilitator.page;
  await fp.getByTestId("affinity-start-sorting").click();
  for (const [i, column] of columns.entries()) {
    const card = fp.locator(`[data-testid="affinity-card"][aria-label="${pokerStories[i].name}"]`);
    await card.getByTestId("affinity-card-move").selectOption(column);
    await expect(
      fp.locator(`[data-testid="affinity-zone"][data-column="${column}"]`),
    ).toContainText(pokerStories[i].name);
  }
  await fp.getByTestId("affinity-start-review").click();
  await expect(fp.getByTestId("affinity-confirm")).toBeVisible();
  await fp.waitForTimeout(1000);
  await capture(fp, "poker_affinity", { height: 952 });
});

test("asynchronous poker planning", async () => {
  const facilitator = p("avery");
  const stories = pokerStories.slice(0, 4);
  const game = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/battles`,
    {
      name: "Sprint 25 Async Refinement",
      pointValuesAllowed: ["1", "2", "3", "5", "8", "13", "21", "?"],
      pointAverageRounding: "ceil",
      votingMode: "async",
      plans: stories,
    },
  );

  for (const person of Object.values(crew)) {
    await person.page.goto(`/game/${game.id}`);
  }
  const fp = facilitator.page;
  await fp.getByTestId("async-open").click();

  // most stories land on a shared estimate, one splits the team and needs a conversation
  const ballots: [PersonKey, string[]][] = [
    ["avery", ["5", "3", "8", "2"]],
    ["jordan", ["5", "3", "13", "2"]],
    ["sam", ["5", "3", "3", "2"]],
    ["taylor", ["5", "3", "8", "2"]],
    ["morgan", ["5", "3", "21", "2"]],
    ["riley", ["5", "3", "5", "2"]],
  ];
  // each point is clicked once: clicking a chosen point again takes the vote back
  for (const [key, points] of ballots) {
    const page = p(key).page;
    for (const [i, story] of stories.entries()) {
      await page
        .getByTestId("async-story")
        .filter({ hasText: story.name })
        .locator(`[data-point="${points[i]}"]`)
        .click();
    }
  }
  await fp.getByTestId("async-close").click();
  await expect(fp.getByTestId("async-summary")).toBeVisible();
  for (const story of [stories[0], stories[1], stories[3]]) {
    await fp
      .getByTestId("async-story")
      .filter({ hasText: story.name })
      .getByTestId("async-save-points")
      .click();
  }
  // fold the stories the team agreed on away, so the one to discuss is what is left open
  for (const story of [stories[0], stories[1], stories[3]]) {
    await fp
      .getByTestId("async-story")
      .filter({ hasText: story.name })
      .getByTestId("async-story-toggle")
      .click();
  }
  await fp.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
  await fp.waitForTimeout(1000);
  await capture(fp, "poker_async", { height: 980 });
});

const retroFeedback: [PersonKey, "worked" | "improve" | "question", string][] = [
  ["jordan", "worked", "Pairing on the checkout flow caught bugs before review"],
  ["sam", "worked", "Release went out with zero rollbacks"],
  ["taylor", "worked", "Design review before building saved us a week of rework"],
  ["morgan", "worked", "Pairing sessions got Riley up to speed quickly"],
  ["riley", "worked", "Check-ins kept blockers visible every day"],
  ["sam", "improve", "Too many meetings in the middle of the sprint"],
  ["avery", "improve", "Flaky end-to-end tests held up merges"],
  ["jordan", "improve", "Stories reached refinement without acceptance criteria"],
  ["taylor", "improve", "The CI pipeline takes over 20 minutes"],
  ["riley", "improve", "Unplanned support work broke up focus time"],
  ["morgan", "question", "Could we try a no-meeting Wednesday?"],
  ["taylor", "question", "Should QA join refinement sessions?"],
];

const retroGroups = [
  { name: "Pairing", items: [0, 3] },
  { name: "Testing and CI", items: [6, 8] },
  { name: "Focus time", items: [5, 9, 10] },
  { name: "Refinement", items: [7, 11] },
];

test("retrospectives", async () => {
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
  const socket = `/api/retro/${retro.id}`;

  for (const person of Object.values(crew)) {
    await person.page.goto(`/retro/${retro.id}`);
  }
  const fp = facilitator.page;
  const placeholders = {
    worked: "What worked well...",
    improve: "What needs improvement...",
    question: "I want to ask...",
  };
  const firstInput = fp.getByPlaceholder(placeholders.worked);
  if (!(await firstInput.isVisible())) {
    await fp.getByRole("button", { name: "Next Phase" }).click();
  }
  for (const [key, type, content] of retroFeedback) {
    const input = p(key).page.getByPlaceholder(placeholders[type]);
    await input.fill(content);
    await input.press("Enter");
  }

  // items are saved over the socket, so wait for them all before looking them up
  let current;
  await expect
    .poll(async () => {
      current = await api(facilitator, "GET", `/api/retros/${retro.id}`);
      return current.items.length;
    })
    .toBe(retroFeedback.length);
  const itemId = (content: string) => current.items.find((i) => i.content === content).id;
  const item = (n: number) => current.items.find((i) => i.content === retroFeedback[n][2]);

  // a few reactions and a comment, as a team would leave them while reading the board
  for (const [key, n, reaction] of [
    ["sam", 1, "🎉"],
    ["avery", 1, "🚀"],
    ["riley", 1, "🎉"],
    ["jordan", 6, "👍"],
    ["morgan", 6, "👍"],
    ["avery", 10, "❤️"],
  ] as const) {
    await sendEvents(p(key), socket, [
      { type: "item_reaction_add", value: { item_id: item(n).id, reaction } },
    ]);
  }
  await sendEvents(p("taylor"), socket, [
    {
      type: "item_comment_add",
      value: {
        item_id: itemId(retroFeedback[6][2]),
        comment: "Mostly the payment tests, they time out on CI",
      },
    },
  ]);
  await fp.waitForTimeout(1000);
  await capture(fp, "retro_brainstorm", { height: 860 });

  await fp.getByRole("button", { name: "Next Phase" }).click();
  for (const group of retroGroups) {
    const groupId = item(group.items[0]).groupId;
    await sendEvents(facilitator, socket, [
      ...group.items
        .slice(1)
        .map((n) => ({ type: "group_item", value: { itemId: item(n).id, groupId } })),
      { type: "group_name_change", value: { groupId, name: group.name } },
    ]);
  }
  await fp.waitForTimeout(1000);
  await capture(fp, "retro_group", { height: 860 });

  await fp.getByRole("button", { name: "Next Phase" }).click();
  const groupOf = (n: number) => item(n).groupId;
  const votes: [PersonKey, number[]][] = [
    ["avery", [6, 5, 7]],
    ["jordan", [6, 7, 5]],
    ["sam", [5, 6, 0]],
    ["taylor", [6, 7, 0]],
    ["morgan", [5, 6, 0]],
    ["riley", [5, 6, 2]],
  ];
  for (const [key, items] of votes) {
    await sendEvents(
      p(key),
      socket,
      items.map((n) => ({ type: "group_vote", value: { groupId: groupOf(n) } })),
    );
  }
  await fp.waitForTimeout(1000);
  await capture(fp, "retro_vote", { height: 860 });

  // the team talks through the groups with the most votes first, and leaves action items against what they discuss
  await fp.getByRole("button", { name: "Next Phase" }).click();
  await fp.waitForTimeout(1000);
  current = await api(facilitator, "GET", `/api/retros/${retro.id}`);
  const topGroup = groupOf(6);
  const inDays = (days: number) => new Date(Date.now() + days * 864e5).toISOString().slice(0, 10);
  const mention = (key: PersonKey) => `<span data-mention="${p(key).id}">@${p(key).name}</span>`;

  // a reply with a mention under the comment already there, and a reaction to it
  const thread = item(6).comments[0];
  await sendEvents(facilitator, socket, [
    {
      type: "item_comment_add",
      value: {
        item_id: item(6).id,
        parent_id: thread.id,
        comment: `<p>${mention("taylor")} can you list the five worst, so we can fix them first?</p>`,
      },
    },
    { type: "item_comment_reaction_add", value: { comment_id: thread.id, reaction: "👍" } },
  ]);
  for (const [actionText, days, who, group] of [
    ["Quarantine the flaky payment tests and fix the five worst", 7, ["taylor", "avery"], topGroup],
    ["Trial a no-meeting Wednesday for the next two sprints", 14, ["sam"], groupOf(5)],
    ["Add acceptance criteria to the refinement checklist", 10, ["jordan"], groupOf(7)],
  ] as const) {
    await sendEvents(facilitator, socket, [
      {
        type: "create_action",
        value: {
          content: actionText,
          dueDate: inDays(days),
          groupId: group,
          assignees: who.map((key) => p(key).id),
        },
      },
    ]);
  }
  await fp.waitForTimeout(1000);
  await capture(fp, "retro_discuss", { height: 860 });

  // the comments of a feedback item, with replies, mentions and reactions
  await fp
    .locator("div", { hasText: retroFeedback[6][2] })
    .getByRole("button", { name: /comment/i })
    .first()
    .click();
  const dialog = fp.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await fp.waitForTimeout(800);
  await capture(fp, "retro_comments", { target: dialog });
  await fp.keyboard.press("Escape");

  await fp.getByRole("button", { name: "Next Phase" }).click();
  await fp.waitForTimeout(1000);
  await capture(fp, "retro_actions", { height: 860 });

  // everyone scores the retro on its way out
  await fp.getByRole("button", { name: "Next Phase" }).click();
  for (const [key, score] of [
    ["avery", 4],
    ["jordan", 5],
    ["sam", 4],
    ["taylor", 3],
    ["morgan", 5],
    ["riley", 4],
  ] as const) {
    await sendEvents(p(key), socket, [{ type: "roti_submit", value: { score } }]);
  }
  await fp.waitForTimeout(1000);
  await capture(fp, "retro_results", { height: 980 });
});

type MapStory = [name: string, color: string, points?: string];

const storyMap: {
  goal: string;
  columns: { name: string; activity?: string; stories: MapStory[]; personas?: string[] }[];
}[] = [
  {
    goal: "A faster checkout",
    columns: [
      {
        name: "Find a product",
        activity: "Shop",
        personas: ["Busy Parent"],
        stories: [
          ["Search with typo tolerance", "green", "5"],
          ["Filter by delivery date", "blue", "3"],
          ["Recently viewed products", "yellow", "2"],
        ],
      },
      {
        name: "Build the cart",
        activity: "Shop",
        stories: [
          ["Edit quantities in the cart", "green", "2"],
          ["Save the cart across devices", "blue", "8"],
        ],
      },
      {
        name: "Pay",
        activity: "Check out",
        personas: ["Busy Parent", "Small Business Buyer"],
        stories: [
          ["Save card for repeat purchases", "green", "5"],
          ["Apple Pay and Google Pay", "green", "8"],
          ["Payment fails when the session expires", "red", "3"],
          ["Pay by invoice for business accounts", "purple", "13"],
        ],
      },
      {
        name: "Track the order",
        activity: "After the order",
        stories: [
          ["Delivery estimate on the order page", "green", "3"],
          ["Text message when the order ships", "yellow", "5"],
        ],
      },
      {
        name: "Get help",
        activity: "After the order",
        stories: [
          ["Chat with support from the order", "blue", "8"],
          ["Interview customers about support", "purple"],
        ],
      },
      {
        name: "Return an item",
        activity: "After the order",
        personas: ["Busy Parent"],
        stories: [
          ["Start a return in two taps", "green", "5"],
          ["Refund status updates", "yellow", "3"],
        ],
      },
    ],
  },
  {
    goal: "Come back for more",
    columns: [
      {
        name: "Save favourites",
        activity: "Keep in touch",
        stories: [
          ["Wishlist with price drop alerts", "blue", "8"],
          ["Share a wishlist", "yellow", "3"],
        ],
      },
      {
        name: "Earn rewards",
        activity: "Keep in touch",
        personas: ["Small Business Buyer"],
        stories: [
          ["Points on every order", "blue", "13"],
          ["Interview customers about rewards", "purple"],
        ],
      },
      {
        name: "Reorder",
        activity: "Buy again",
        stories: [["One click reorder from history", "green", "5"]],
      },
    ],
  },
];

// what each goal is for, which shows under its name
const goalNotes: Record<string, string> = {
  "A faster checkout": "Get a returning customer from cart to paid order in under a minute.",
  "Come back for more": "Give people a reason to return after their first order.",
};

// the release a story is in by how much it is wanted, which slices each goal across its columns
const colorReleases: Record<string, string> = {
  green: "MVP",
  blue: "Release 2",
  red: "Release 2",
};

// stories that are already done, and who has which of the others, how they are labelled and when they are due
const doneStories = [
  "Search with typo tolerance",
  "Filter by delivery date",
  "Edit quantities in the cart",
];
const storyDetails: Record<string, { assignee?: PersonKey; labels?: string[]; due?: string }> = {
  "Save the cart across devices": { assignee: "jordan", labels: ["Mobile"], due: "2027-03-12" },
  "Save card for repeat purchases": {
    assignee: "sam",
    labels: ["Payments", "Security"],
    due: "2027-03-19",
  },
  "Start a return in two taps": { assignee: "avery", labels: ["Mobile"] },
  "Wishlist with price drop alerts": { assignee: "jordan", labels: ["Growth"], due: "2027-05-07" },
};

// a review of a sprint the team finished most of, with what stakeholders said and what came of it
test("sprint review", async () => {
  const facilitator = p("avery");
  const project = await api(facilitator, "POST", `/api/teams/${teamId}/projects`, {
    projectKey: "PAY",
    name: "Payments",
    description: "Checkout and saved cards.",
  });
  const base = `/api/projects/${project.id}`;
  const options = await api(facilitator, "GET", `${base}/item-options`);
  const statusId = options.statuses.find((s) => s.category === "done").id;
  const typeId = (key: string) => (options.types.find((t) => t.key === key) ?? options.types[0]).id;
  const day = (offset: number) => new Date(Date.now() + offset * 864e5).toISOString().slice(0, 10);
  const dates = { startDate: day(-13), endDate: day(0) };
  const sprint = await api(facilitator, "POST", `${base}/sprints`, {
    name: "Sprint 24",
    goal: "A returning customer can pay with a saved card",
    ...dates,
  });
  for (const [title, type, points] of [
    ["Save a card at checkout", "story", "5"],
    ["Pay with a saved card", "story", "5"],
    ["Show delivery estimate on the product page", "story", "3"],
    ["Payment fails silently when the session expires", "bug", "3"],
    ["Order history export to CSV", "story", "2"],
  ]) {
    await api(facilitator, "POST", `${base}/items`, {
      title,
      typeId: typeId(type),
      statusId,
      storyPoints: points,
      sprintId: sprint.id,
      assigneeIds: [],
      labels: [],
    });
  }
  await api(facilitator, "POST", `${base}/sprints/${sprint.id}/start`, dates);

  const fp = facilitator.page;
  await fp.goto("/sprint-reviews");
  const form = fp.locator('div.p-6:has(form[name="createSprintReview"])');
  await form.locator("#sprintReviewName").fill("Sprint 24 Review");
  await form.locator("#sprintReviewTeam").selectOption({ label: "Phoenix Squad" });
  await form.locator("#sprintReviewProject").selectOption({ label: "Payments" });
  await form.locator("#sprintReviewSprint").selectOption({ label: "Sprint 24" });
  await form.locator("#sprintReviewTypedItems").fill("Wallet payments spike");
  await fp.waitForTimeout(500);
  await capture(fp, "sprint_review_create", { target: form });

  const review = await api(
    facilitator,
    "POST",
    `/api/teams/${teamId}/users/${facilitator.id}/sprint-reviews`,
    { name: "Sprint 24 Review", sprintId: sprint.id, projectIds: [project.id], items: [] },
  );
  const socket = `/api/sprint-review/${review.id}`;
  const current = () => api(facilitator, "GET", `/api/sprint-reviews/${review.id}`);
  for (const person of Object.values(crew)) {
    await person.page.goto(`/sprint-review/${review.id}`);
    await expect(person.page.locator("h1")).toHaveText("Sprint 24 Review");
  }

  const { items } = await current();
  const item = items.find((i) => i.title === "Pay with a saved card");
  await sendEvents(facilitator, socket, [
    {
      type: "item_details",
      value: { itemId: item.id, presenterId: p("jordan").id, timeboxMinutes: 10 },
    },
    { type: "current_item", value: { itemId: items[0].id } },
  ]);
  // marking the first item as presented moves everyone on to the next
  await fp.getByRole("button", { name: "Mark as presented" }).click();
  await expect.poll(async () => (await current()).currentItemId).toBe(item.id);

  const said: [PersonKey, string][] = [
    ["riley", "Customers have been asking for this for months. Can they remove a card too?"],
    ["taylor", "What happens when the saved card has expired?"],
    ["morgan", "Checkout took me two taps on my phone. Lovely."],
  ];
  for (const [key, content] of said) {
    await sendEvents(p(key), socket, [
      { type: "feedback_add", value: { itemId: item.id, content: `<p>${content}</p>` } },
    ]);
  }
  await expect.poll(async () => (await current()).feedback.length).toBe(said.length);
  const feedback = (await current()).feedback;
  const from = (key: PersonKey) => feedback.find((f) => f.userId === p(key).id).id;
  for (const [key, on, reaction] of [
    ["avery", "morgan", "🎉"],
    ["jordan", "morgan", "🎉"],
    ["sam", "taylor", "👍"],
  ] as const) {
    await sendEvents(p(key), socket, [
      { type: "reaction_add", value: { feedbackId: from(on), reaction } },
    ]);
  }
  await fp.waitForTimeout(1000);
  await capture(fp, "sprint_review_present", { height: 1100 });

  for (const [key, content, assignee] of [
    ["riley", "Let customers remove a saved card", "jordan"],
    ["taylor", "Show what an expired card looks like at checkout", "sam"],
  ] as const) {
    await api(
      facilitator,
      "POST",
      `/api/sprint-reviews/${review.id}/feedback/${from(key)}/actions`,
      { content, dueDate: day(10), assigneeIds: [p(assignee).id] },
    );
  }
  await fp.waitForTimeout(1500);
  await capture(fp, "sprint_review_follow_up", { height: 1100 });

  // what was said of the sprint as a whole, which the summary opens on
  for (const [key, content] of [
    ["riley", "Great sprint. Saved cards are the thing our customers will notice most."],
    ["avery", "Sprint goal met. Removing a saved card goes into the next sprint."],
  ] as const) {
    await sendEvents(p(key), socket, [
      { type: "feedback_add", value: { itemId: "", content: `<p>${content}</p>` } },
    ]);
  }
  await expect.poll(async () => (await current()).feedback.length).toBe(said.length + 2);
  await sendEvents(facilitator, socket, [
    {
      type: "notes_update",
      value: {
        notes:
          "<p>Sprint goal met. Removing a saved card goes into the next sprint, as support expects to be asked for it.</p>",
      },
    },
    { type: "item_status", value: { itemId: item.id, status: "shown" } },
    { type: "complete_review", value: "" },
  ]);
  await fp.reload();
  await fp.waitForTimeout(1500);
  await capture(fp, "sprint_review_summary", { height: 860 });
});

test("story mapping", async () => {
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
  const base = `/api/storyboards/${board.id}`;
  const columnIds: Record<string, string> = {};
  const storyIds: Record<string, string> = {};
  const releaseIds: Record<string, string> = {};
  for (const [name, targetDate] of [
    ["MVP", "2027-03-31"],
    ["Release 2", "2027-06-30"],
  ]) {
    releaseIds[name] = (
      await api(facilitator, "POST", `${base}/releases`, { name, targetDate })
    ).id;
  }

  for (const goal of storyMap) {
    const { id: goalId } = await api(facilitator, "POST", `${base}/goals`, { name: goal.goal });
    await api(facilitator, "PUT", `${base}/goals/${goalId}`, {
      name: goal.goal,
      description: goalNotes[goal.goal] ?? "",
    });
    for (const column of goal.columns) {
      const { id: columnId } = await api(facilitator, "POST", `${base}/columns`, {
        goalId,
        name: column.name,
      });
      columnIds[column.name] = columnId;
      for (const [name, color, points] of column.stories) {
        const story = await api(facilitator, "POST", `${base}/stories`, {
          goalId,
          columnId,
          color,
        });
        await api(facilitator, "PUT", `${base}/stories/${story.id}/name`, { name });
        storyIds[name] = story.id;
        if (colorReleases[color]) {
          await api(facilitator, "PUT", `${base}/stories/${story.id}/release`, {
            releaseId: releaseIds[colorReleases[color]],
          });
        }
        if (doneStories.includes(name)) {
          await api(facilitator, "PUT", `${base}/stories/${story.id}/status`, { status: "done" });
        }
        if (points) {
          await api(facilitator, "PUT", `${base}/stories/${story.id}/points`, { points });
        }
      }
    }
    const activities = new Map<string, string[]>();
    for (const column of goal.columns) {
      if (column.activity) {
        activities.set(column.activity, [
          ...(activities.get(column.activity) ?? []),
          columnIds[column.name],
        ]);
      }
    }
    for (const [name, ids] of activities) {
      await api(facilitator, "POST", `${base}/activities`, { name, columnIds: ids });
    }
  }

  for (const person of Object.values(crew)) {
    await person.page.goto(`/storyboard/${board.id}`);
  }
  const fp = facilitator.page;
  const socket = `/api/storyboard/${board.id}`;
  await sendEvents(facilitator, socket, [
    {
      type: "add_persona",
      value: {
        name: "Busy Parent",
        role: "Shops on a phone",
        description: "Wants to finish a purchase in under a minute.",
      },
    },
    {
      type: "add_persona",
      value: {
        name: "Small Business Buyer",
        role: "Buys for an office",
        description: "Needs invoices and repeat orders.",
      },
    },
  ]);

  let personas: { id: string; name: string }[] = [];
  await expect
    .poll(async () => {
      personas = (await api(facilitator, "GET", base)).personas ?? [];
      return personas.length;
    })
    .toBe(2);
  const personaId = (name: string) => personas.find((x) => x.name === name)!.id;
  for (const column of storyMap.flatMap((g) => g.columns)) {
    for (const persona of column.personas ?? []) {
      await sendEvents(facilitator, socket, [
        {
          type: "column_persona_add",
          value: { column_id: columnIds[column.name], persona_id: personaId(persona) },
        },
      ]);
    }
  }

  // labels, who has what and when it is due, which show on the cards
  const labelColors: Record<string, string> = {
    Mobile: "blue",
    Payments: "green",
    Security: "red",
    Growth: "purple",
  };
  await sendEvents(
    facilitator,
    socket,
    Object.entries(labelColors).map(([name, color]) => ({
      type: "add_label",
      value: { name, color },
    })),
  );
  let labels: { id: string; name: string }[] = [];
  await expect
    .poll(async () => {
      labels = (await api(facilitator, "GET", base)).labels ?? [];
      return labels.length;
    })
    .toBe(Object.keys(labelColors).length);
  const details = Object.entries(storyDetails).flatMap(([name, detail]) => [
    ...(detail.assignee
      ? [
          {
            type: "update_story_assignee",
            value: { storyId: storyIds[name], assigneeId: p(detail.assignee).id },
          },
        ]
      : []),
    ...(detail.due
      ? [{ type: "update_story_due_date", value: { storyId: storyIds[name], dueDate: detail.due } }]
      : []),
    ...(detail.labels
      ? [
          {
            type: "update_story_labels",
            value: {
              storyId: storyIds[name],
              labelIds: detail.labels.map((label) => labels.find((x) => x.name === label)!.id),
            },
          },
        ]
      : []),
  ]);
  await sendEvents(facilitator, socket, details);
  await fp.getByTestId("swimlanes-toggle").click();
  await fp.waitForTimeout(1000);
  await capture(fp, "storyboard", { height: 900 });

  // both releases at once, the board opens at its smallest zoom so the picture is taller
  await capture(fp, "storyboard_overview", { height: 1500 });

  await fp.getByTestId("users-toggle").click();
  await fp.waitForTimeout(500);
  await capture(fp, "storyboard_users", { height: 800 });
  await fp.getByTestId("users-toggle").click();

  const detailed = "Save card for repeat purchases";
  await api(facilitator, "PUT", `${base}/stories/${storyIds[detailed]}/content`, {
    content:
      "<p>As a returning customer I want my card remembered so that I can pay without typing it again.</p>" +
      "<p><strong>Acceptance criteria</strong></p>" +
      "<ul><li>Saving the card is opt in at checkout</li><li>Only the last four digits are shown</li>" +
      "<li>A saved card can be removed from the account page</li></ul>",
  });
  await sendEvents(p("jordan"), socket, [
    {
      type: "add_story_comment",
      value: {
        storyId: storyIds[detailed],
        comment: "The payment provider can store the card, so we never hold it.",
      },
    },
  ]);
  await sendEvents(p("sam"), socket, [
    {
      type: "add_story_comment",
      value: {
        storyId: storyIds[detailed],
        comment: "Let's pair on this one, it touches the session bug too.",
      },
    },
  ]);
  // a reply under the first comment, and a reaction to it
  let discussion: { id: string; comment: string }[] = [];
  await expect
    .poll(async () => {
      const board = await api(facilitator, "GET", base);
      discussion = board.goals
        .flatMap((g: any) => g.columns)
        .flatMap((c: any) => c.stories)
        .find((s: any) => s.id === storyIds[detailed]).comments;
      return discussion.length;
    })
    .toBe(2);
  await sendEvents(p("avery"), socket, [
    {
      type: "add_story_comment",
      value: {
        storyId: storyIds[detailed],
        comment: "Agreed, keeping the card with the provider is the safer choice.",
        parentId: discussion[0].id,
      },
    },
    { type: "story_comment_reaction_add", value: { commentId: discussion[0].id, reaction: "👍" } },
  ]);
  await fp.reload();
  await fp.getByText(detailed).click();
  const dialog = fp.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await fp.waitForTimeout(500);
  await capture(fp, "storyboard_story", { target: dialog });
});

const checkins: [
  PersonKey,
  { yesterday: string; today: string; blockers?: string; discuss?: string; goalsMet: boolean },
][] = [
  [
    "jordan",
    {
      yesterday: "Finished the saved card form and its validation",
      today: "Wire the form to the payment provider's card vault",
      goalsMet: true,
    },
  ],
  [
    "sam",
    {
      yesterday: "Reproduced the expired session payment bug",
      today: "Pair with Jordan on the session refresh fix",
      blockers: "Need a sandbox account with the payment provider",
      goalsMet: false,
    },
  ],
  [
    "taylor",
    {
      yesterday: "Designs for the delivery estimate on mobile",
      today: "Usability check with two customers",
      discuss: "Should the estimate show a range or a single date?",
      goalsMet: true,
    },
  ],
  [
    "morgan",
    {
      yesterday: "Quarantined three flaky payment tests",
      today: "Cut CI time by running test shards in parallel",
      goalsMet: true,
    },
  ],
  [
    "riley",
    {
      yesterday: "Paired with Morgan on the test pipeline",
      today: "Order history CSV export",
      goalsMet: true,
    },
  ],
];

const today = new Date().toLocaleDateString("en-CA");
const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
const html = (text?: string) => (text ? `<p>${text}</p>` : "");

test("team check-ins", async () => {
  for (const [key, c] of checkins) {
    await api(p(key), "POST", `/api/teams/${teamId}/checkins`, {
      checkinDate: today,
      timeZone,
      yesterday: html(c.yesterday),
      today: html(c.today),
      blockers: html(c.blockers),
      discuss: html(c.discuss),
      goalsMet: c.goalsMet,
    });
  }
  await api(p("sam"), "POST", `/api/teams/${teamId}/checkins/kudos`, {
    targetUserId: p("morgan").id,
    kudosDate: today,
    timeZone,
    comment: "Thanks for taming the flaky tests, merges are fast again!",
  });

  const page = p("avery").page;
  await page.goto(`/team/${teamId}/checkin`);
  await expect(page.getByText(checkins[0][1].today)).toBeVisible();
  await page.waitForTimeout(500);
  await capture(page, "team_checkins", { height: 900 });

  // a blocker that teammates offered to help with
  const day = await api(
    p("avery"),
    "GET",
    `/api/teams/${teamId}/checkins?date=${today}&tz=${encodeURIComponent(timeZone)}`,
  );
  const blocked = day.find(
    (c: { user: { id: string }; blockers: string }) => c.user.id === p("sam").id,
  );
  for (const name of ["morgan", "riley"]) {
    await api(p(name), "POST", `/api/teams/${teamId}/checkins/${blocked.id}/help`);
  }
  await page.reload();
  const card = page
    .getByTestId("checkin")
    .filter({ hasText: checkins.find(([key]) => key === "sam")![1].blockers! });
  await expect(card.getByTestId("checkin-help-offers")).toBeVisible();
  await page.waitForTimeout(500);
  await capture(page, "team_blockers", { target: card });

  // the guided stand-up, which steps the whole team through each person
  await page.getByTestId("standup-start").click();
  await page.getByTestId("standup-begin").click();
  const standup = page.getByTestId("standup");
  await expect(standup.getByTestId("standup-person")).toBeVisible();
  await page.waitForTimeout(500);
  await capture(page, "team_standup", { target: standup });
  await page.getByTestId("standup-end").click();
});

// the team's own wiki, which belongs to no project
test("team wiki", async () => {
  const facilitator = p("avery");
  const wiki = `/api/teams/${teamId}/wiki/pages`;
  await api(facilitator, "POST", wiki, { title: "Team charter", bodyHtml: "<p>Why we exist.</p>" });
  const practices = await api(facilitator, "POST", wiki, {
    title: "How we work",
    bodyHtml: "<p>The habits that keep Phoenix Squad moving.</p>",
  });
  await api(facilitator, "POST", wiki, {
    title: "On-call rota",
    bodyHtml: "<p>Who is on call.</p>",
  });
  const agreement = await api(facilitator, "POST", wiki, {
    title: "Working agreement",
    parentId: practices.id,
    bodyHtml:
      "<h2>Our agreement</h2><p>We keep the team's habits in one place, so a new teammate can read them on day one.</p>" +
      "<ul><li>Estimate together in Poker Planning, and keep the reasoning</li><li>Retros end with an action item someone owns</li>" +
      "<li>Decisions are written down in the wiki, with the date and who was there</li><li>Check in async, and meet only when we need to talk</li></ul>" +
      "<h2>Reviewing it</h2><p>We read this page at the start of every quarter and change what no longer fits.</p>",
  });
  await api(facilitator, "POST", wiki, {
    title: "Definition of done",
    parentId: practices.id,
    bodyHtml: "<p>What done means.</p>",
  });

  const page = facilitator.page;
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto(`/team/${teamId}/wiki/${agreement.id}`);
  await expect(page.getByText("We keep the team's habits in one place")).toBeVisible();
  await page.waitForTimeout(800);
  await capture(page, "team_wiki", { height: 760 });
});

test("squad health checks", async () => {
  const facilitator = p("avery");
  const templates = await api(
    facilitator,
    "GET",
    `/api/teams/${teamId}/health-check-templates/available`,
  );
  const template = templates.find((t) => t.isPublic) ?? templates[0];
  const healthCheck = await api(facilitator, "POST", `/api/teams/${teamId}/health-checks`, {
    name: "Sprint 24 Health Check",
    templateId: template.id,
    deadline: new Date(Date.now() + 2 * 24 * 60 * 60 * 1000).toISOString(),
  });

  // a mostly healthy team with a couple of areas to talk about: one row per area, one letter per person
  const ratingRows = [
    "gggggy",
    "ggggyg",
    "gyyryg",
    "gggggr",
    "yyrrgy",
    "ggyggg",
    "gggygg",
    "yyyggr",
    "gggggy",
    "ggrygg",
  ];
  const ratingNames = { g: "green", y: "yellow", r: "red" };
  const trendRows = ["iisssi", "sssiss", "dsddss", "ssisss", "ddsdds", "iissis"];
  const trendNames = { i: "improving", s: "stable", d: "declining" };
  for (const [i, person] of Object.values(crew).entries()) {
    const answers = template.areas.map((area, a) => ({
      area: area.name,
      rating: ratingNames[ratingRows[a % ratingRows.length][i]],
      trend: trendNames[trendRows[a % trendRows.length][i]],
      comment: "",
    }));
    await api(person, "PUT", `/api/teams/${teamId}/health-checks/${healthCheck.id}/response`, {
      answers,
    });
  }
  await api(facilitator, "POST", `/api/teams/${teamId}/health-checks/${healthCheck.id}/close`);

  const page = facilitator.page;
  await page.goto(`/team/${teamId}/health-checks/${healthCheck.id}`);
  await page.waitForTimeout(1000);
  await capture(page, "health_check", { height: 900 });
});

const workItems: {
  title: string;
  type: string;
  status: "todo" | "in_progress" | "done";
  points?: string;
  who?: PersonKey;
  labels?: string[];
}[] = [
  {
    title: "Save card for repeat purchases",
    type: "story",
    status: "in_progress",
    points: "5",
    who: "jordan",
    labels: ["checkout"],
  },
  {
    title: "Payment fails when the session expires",
    type: "bug",
    status: "in_progress",
    points: "3",
    who: "sam",
  },
  {
    title: "Delivery estimate on the product page",
    type: "story",
    status: "todo",
    points: "3",
    who: "taylor",
  },
  {
    title: "Run payment tests in parallel shards",
    type: "task",
    status: "in_progress",
    points: "2",
    who: "morgan",
    labels: ["ci"],
  },
  {
    title: "Order history export to CSV",
    type: "story",
    status: "todo",
    points: "3",
    who: "riley",
  },
  {
    title: "Apple Pay and Google Pay",
    type: "story",
    status: "todo",
    points: "8",
    labels: ["checkout"],
  },
  { title: "Upgrade the payment provider SDK", type: "task", status: "todo", points: "2" },
  {
    title: "Edit quantities in the cart",
    type: "story",
    status: "done",
    points: "2",
    who: "jordan",
  },
  {
    title: "Quarantine flaky end-to-end tests",
    type: "task",
    status: "done",
    points: "1",
    who: "morgan",
    labels: ["ci"],
  },
  { title: "Search with typo tolerance", type: "story", status: "done", points: "5", who: "sam" },
];

test("projects", async () => {
  const facilitator = p("avery");
  const project = await api(facilitator, "POST", `/api/teams/${teamId}/projects`, {
    projectKey: "SHOP",
    name: "Storefront",
    description: "The customer facing shop: browsing, checkout and orders.",
  });
  const base = `/api/projects/${project.id}`;
  const options = await api(facilitator, "GET", `${base}/item-options`);
  // the first status of each category, past the backlog, which shares the to do column
  const statuses = [...options.statuses].sort((a, b) => a.sortOrder - b.sortOrder);
  const statusId = (category: string) =>
    (statuses.find((s) => s.category === category && s.key !== "backlog" && s.name !== "Backlog") ??
      statuses.find((s) => s.category === category))!.id;
  const typeId = (key: string) =>
    (options.types.find((t) => t.key === key || t.name.toLowerCase() === key) ?? options.types[0])
      .id;
  const priorityId = (name: string) =>
    options.priorities.find((x) => x.name.toLowerCase() === name)?.id ?? "";

  // two finished two week sprints with their velocity, the one in progress and the one planned next
  const day = (offset: number) => {
    const d = new Date();
    d.setDate(d.getDate() + offset);
    return d.toISOString().slice(0, 10);
  };
  const sprintSpecs = [
    { name: "Sprint 22", goal: "Guest checkout", startDate: day(-28), endDate: day(-15) },
    { name: "Sprint 23", goal: "Faster product pages", startDate: day(-14), endDate: day(-1) },
    {
      name: "Sprint 24",
      goal: "Saved cards and a calmer checkout",
      startDate: day(-4),
      endDate: day(9),
    },
    { name: "Sprint 25", goal: "Wallets and order history", startDate: day(10), endDate: day(23) },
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

  const make = async (data: Record<string, unknown>) =>
    api(facilitator, "POST", `${base}/items`, { assigneeIds: [], labels: [], ...data });

  // work that finished in the earlier sprints
  const finished = [
    [0, "Guest checkout without an account", "story", "5", "jordan"],
    [0, "Validate postcodes as they are typed", "task", "3", "taylor"],
    [0, "Checkout page is blank on older Safari", "bug", "3", "sam"],
    [0, "Show order totals with tax", "story", "5", "riley"],
    [0, "Retry failed payment webhooks", "task", "3", "morgan"],
    [1, "Lazy load product images", "task", "3", "taylor"],
    [1, "Search with typo tolerance", "story", "5", "sam"],
    [1, "Edit quantities in the cart", "story", "5", "jordan"],
    [1, "Quarantine flaky end-to-end tests", "task", "3", "morgan"],
    [1, "Cache the product list for a minute", "story", "5", "riley"],
    [1, "Cart total flickers on slow networks", "bug", "3", "jordan"],
  ] as const;
  for (const [sprint, title, type, points, who] of finished) {
    await make({
      title,
      typeId: typeId(type),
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
  const historyEpic = await make({
    title: "Order history and reordering",
    typeId: typeId("epic"),
    statusId: statusId("todo"),
    startDate: day(8),
    endDate: day(50),
  });
  await api(facilitator, "POST", `${base}/releases`, {
    name: "Checkout 2.1",
    description: "Order history and reordering.",
    startDate: day(24),
    targetDate: day(52),
  });

  const current = [
    ["Save card for repeat purchases", "story", "in_progress", "5", "jordan", "high", ["checkout"]],
    ["Payment fails when the session expires", "bug", "in_progress", "3", "sam", "highest", []],
    ["Delivery estimate on the product page", "story", "todo", "3", "taylor", "medium", []],
    [
      "Run payment tests in parallel shards",
      "task",
      "in_progress",
      "2",
      "morgan",
      "medium",
      ["ci"],
    ],
    ["Upgrade the payment provider SDK", "task", "todo", "2", undefined, "low", []],
    ["Address book at checkout", "story", "done", "3", "riley", "medium", ["checkout"]],
    [
      "Remember the last used payment method",
      "story",
      "done",
      "2",
      "jordan",
      "medium",
      ["checkout"],
    ],
  ] as const;
  const made: Record<string, any> = {};
  for (const [title, type, status, points, who, priority, labels] of current) {
    made[title] = await make({
      title,
      typeId: typeId(type),
      statusId: statusId(status),
      priorityId: priorityId(priority),
      storyPoints: points,
      assigneeIds: who ? [p(who).id] : [],
      labels: [...labels],
      sprintId: sprints[2].id,
      releaseId: release.id,
      parentId: type === "story" ? epic.id : undefined,
    });
  }
  const next = [
    ["Apple Pay and Google Pay", "story", "8", "checkout"],
    ["Order history export to CSV", "story", "3", ""],
    ["Reorder from a past order", "story", "5", ""],
  ] as const;
  for (const [title, type, points, label] of next) {
    await make({
      title,
      typeId: typeId(type),
      statusId: statusId("todo"),
      storyPoints: points,
      labels: label ? [label] : [],
      sprintId: sprints[3].id,
      releaseId: release.id,
    });
  }
  // the backlog has no sprint yet
  for (const [title, type, points] of [
    ["Gift cards at checkout", "story", "8"],
    ["Email a receipt in the customer's language", "story", "3"],
    ["Show stock levels on the product page", "story", "5"],
    ["Slow query on the order list", "bug", "3"],
  ] as const) {
    await make({ title, typeId: typeId(type), statusId: statusId("todo"), storyPoints: points });
  }

  await api(facilitator, "POST", `${base}/sprints/${sprints[2].id}/start`, {
    startDate: sprintSpecs[2].startDate,
    endDate: sprintSpecs[2].endDate,
  });

  const star = made["Save card for repeat purchases"];
  await api(facilitator, "PATCH", `${base}/items/${star.id}`, {
    description:
      "<p>Offer to keep the card on the customer's account after a successful payment, and let them pick it on the next order.</p><ul><li>Store a token from the provider, never the card number</li><li>Show the brand and last four digits at checkout</li><li>Let customers remove a saved card</li></ul>",
  });
  for (const title of ["Tokenize the card with the provider", "Saved card picker at checkout"]) {
    await make({
      title,
      typeId: typeId("sub-task"),
      statusId: statusId("todo"),
      parentId: star.id,
      sprintId: sprints[2].id,
      releaseId: release.id,
    });
  }
  await api(facilitator, "POST", `${base}/items/${star.id}/links`, {
    relation: "blockedBy",
    itemId: made["Upgrade the payment provider SDK"].id,
  });
  await api(facilitator, "POST", `${base}/items/${star.id}/comments`, {
    content:
      "Tokens come from the new SDK, so the upgrade has to land first. I can start on the form meanwhile.",
  });

  // a form anyone on the project can send, which makes a work item
  const form = await api(facilitator, "POST", `${base}/item-templates`, {
    name: "Report a bug",
    typeId: typeId("bug"),
    priorityId: priorityId("medium"),
    titlePrefix: "",
    description: "",
    labels: [],
    storyPoints: "",
    subItems: [],
    isForm: true,
    formIntro: "Something not working in the shop? Tell us what you saw and we will triage it.",
    formFields: ["description", "priority"],
  });

  // a second board, so the board page offers the picker
  await api(facilitator, "POST", `${base}/boards`, {
    name: "Payments",
    teamId: "",
    filters: { label: "payments" },
  });

  // the project's wiki: a few pages in a tree, the open one a decision linking the work
  const wiki = `${base}/wiki/pages`;
  const home = await api(facilitator, "POST", wiki, {
    title: "Storefront handbook",
    bodyHtml: "<p>How the Storefront team works, what we decided and why.</p>",
  });
  const specs = await api(facilitator, "POST", wiki, {
    title: "Specs",
    bodyHtml: "<p>What we are building.</p>",
  });
  await api(facilitator, "POST", wiki, {
    title: "Onboarding",
    bodyHtml: "<p>Your first week on the team.</p>",
  });
  await api(facilitator, "POST", wiki, {
    title: "Checkout 2.0 spec",
    parentId: specs.id,
    bodyHtml: "<p>Scope for the release.</p>",
  });
  const decision = await api(facilitator, "POST", wiki, {
    title: "Decision: saved cards",
    parentId: specs.id,
    bodyHtml:
      "<h2>Context</h2><p>Shoppers retype their card on every order, and repeat purchases drop at the payment step.</p>" +
      "<h2>Decision</h2><p>Saved cards will be tokenized by the payment provider, so we never store card numbers. " +
      "The provider upgrade has to land first, see <strong>SHOP-1</strong>.</p>" +
      "<ul><li>Shoppers choose to save a card at checkout</li><li>Tokens are removed when an account is deleted</li><li>Wallets follow in Sprint 25</li></ul>",
  });
  void home;
  storefront.projectId = project.id;
  storefront.releaseId = release.id;
  storefront.epicIds = [epic.id, historyEpic.id];
  storefront.itemIds = Object.values(made).map((item) => item.id);

  const page = facilitator.page;
  // taller than the other previews, to show the whole of a board or a plan
  await page.setViewportSize({ width: 1440, height: 1000 });
  const shoot = async (route: string, name: string, ready: string, height = 1000) => {
    await page.goto(`/projects/${project.id}${route}`);
    await expect(page.getByText(ready).locator("visible=true").first()).toBeVisible();
    await page.waitForTimeout(1200);
    await capture(page, name, { height });
  };
  await shoot("/board", "project_board", "Save card for repeat purchases");
  await shoot(`/wiki/${decision.id}`, "project_wiki", "Saved cards will be tokenized", 800);
  await shoot(`/items/${star.id}`, "project_item", "Tokens come from the new SDK", 1130);
  await shoot("/backlog", "project_backlog", "Gift cards at checkout");
  await shoot("/timeline", "project_timeline", "Faster, calmer checkout", 720);

  // a test run part way through, with a failure to act on
  const cases: any[] = [];
  for (const title of [
    "Pay with a saved card",
    "Decline an expired card",
    "Remove a saved card",
    "Save a card after paying",
    "Pay with a new card",
    "Keep the basket when payment fails",
  ]) {
    cases.push(await api(facilitator, "POST", `${base}/test-cases`, { title }));
  }
  const plan = await api(facilitator, "POST", `${base}/test-plans`, {
    name: "Checkout 2.0 regression",
    caseIds: cases.map((c) => c.id),
  });
  const run = await api(facilitator, "POST", `${base}/test-plans/${plan.id}/runs`, {
    build: "2.0.0-rc1",
    environment: "Staging",
  });
  for (const [title, status, who] of [
    ["Pay with a saved card", "passed", "jordan"],
    ["Decline an expired card", "failed", "sam"],
    ["Remove a saved card", "passed", "taylor"],
    ["Save a card after paying", "passed", "riley"],
    ["Pay with a new card", "blocked", "morgan"],
    ["Keep the basket when payment fails", "", "sam"],
  ] as const) {
    const { id, revision } = cases.find((c) => c.title === title);
    const runCase = `${base}/test-runs/${run.id}/cases/${id}`;
    await api(facilitator, "PUT", `${runCase}/assignee`, { userId: p(who).id });
    if (status) await api(facilitator, "POST", `${runCase}/results`, { status, revision });
  }
  await shoot(`/tests/runs/${run.id}`, "project_tests", "Decline an expired card", 720);

  // a burndown of a sprint that began days ago is a short line, so show the velocity of the sprints before it
  await page.goto(`/projects/${project.id}/reports`);
  const velocity = page.getByRole("heading", { name: "Velocity" }).first();
  await expect(velocity).toBeVisible();
  await page.waitForTimeout(1200);
  await tidy(page);
  const velocityTop =
    (await velocity.boundingBox())!.y + (await page.evaluate(() => window.scrollY));
  await capture(page, "project_reports", {
    clip: { x: 256, y: velocityTop - 48, width: 1184, height: 566 },
  });

  await page.goto(`/projects/${project.id}/forms/${form.id}`);
  await expect(page.getByText("Report a bug").first()).toBeVisible();
  await page.getByLabel("Title").fill("Promo code is rejected at checkout");
  await page.waitForTimeout(500);
  await capture(page, "project_form", { height: 760 });
  console.log(
    "PROJECT",
    project.id,
    "ITEM",
    star.id,
    "SPRINT",
    sprints[2].id,
    "RELEASE",
    release.id,
  );
});

// an architecture diagram in the Storefront project, so it has to run after "projects"
test("diagrams", async () => {
  expect(storefront.projectId, "run the projects scene first").not.toBe("");
  const facilitator = p("avery");
  const node = (id: string, type: string, text: string, extra = {}) => ({
    id,
    type,
    text,
    ...extra,
  });
  const diagram = await api(
    facilitator,
    "POST",
    `/api/projects/${storefront.projectId}/diagram-spec`,
    {
      name: "Checkout architecture",
      nodes: [
        node("shopper", "user", "Shopper"),
        node("web", "browser", "Web shop", { color: "blue" }),
        node("app", "mobile", "Mobile app", { color: "blue" }),
        node("back", "group", "Checkout services"),
        node("gateway", "gateway", "API gateway", { parent: "back" }),
        node("api", "server", "Checkout API", { parent: "back", color: "teal" }),
        node("db", "database", "Orders", { parent: "back" }),
        node("queue", "queue", "Order events", { parent: "back" }),
        node("worker", "function", "Send receipt", { parent: "back", color: "teal" }),
        node("mail", "cloud", "Email service", { color: "purple" }),
      ],
      edges: [
        { from: "shopper", to: "web" },
        { from: "shopper", to: "app" },
        { from: "web", to: "gateway" },
        { from: "app", to: "gateway" },
        { from: "gateway", to: "api" },
        { from: "api", to: "db" },
        { from: "api", to: "queue" },
        { from: "queue", to: "worker" },
        { from: "worker", to: "mail" },
      ],
    },
  );

  const page = facilitator.page;
  await page.setViewportSize({ width: 1440, height: 1000 });
  await page.goto(`/projects/${storefront.projectId}/diagrams/${diagram.id}`);
  await expect(page.getByTestId("diagram-actions")).toBeVisible();
  await page.waitForTimeout(1500);
  await capture(page, "project_diagram", { height: 920 });
});

// roadmaps, the service catalog, objectives and initiatives of the demo team, planned over the Storefront project, so it
// has to run after "projects"
test("planning", async () => {
  expect(storefront.projectId, "run the projects scene first").not.toBe("");
  const facilitator = p("avery");
  const team = `/api/teams/${teamId}`;
  const day = (offset: number) => {
    const d = new Date();
    d.setDate(d.getDate() + offset);
    return d.toISOString().slice(0, 10);
  };

  // a roadmap of the checkout work, its epics and releases on one timeline
  const roadmap = await api(facilitator, "POST", `${team}/roadmaps`, {
    name: "Checkout 2.0",
    description: "The work that makes paying quicker, from saved cards to order history.",
  });
  for (const itemId of storefront.epicIds) {
    await api(facilitator, "POST", `${team}/roadmaps/${roadmap.id}/items`, { itemId });
  }
  await api(facilitator, "POST", `${team}/roadmaps/${roadmap.id}/items`, {
    releaseId: storefront.releaseId,
  });
  await api(facilitator, "POST", `${team}/roadmaps/${roadmap.id}/updates`, {
    health: "on_track",
    body: "Saved cards are in review and the payment provider upgrade lands this sprint.",
  });

  // the services the team runs, what they depend on and who looks after them
  const service = (data: Record<string, unknown>) =>
    api(facilitator, "POST", `${team}/services`, {
      description: "",
      lifecycle: "production",
      tier: 0,
      ownerTeamId: teamId,
      labels: [],
      links: [],
      dependsOn: [],
      ...data,
    });
  const payments = await service({
    name: "Payments API",
    description: "Takes cards and wallets for the shop and talks to the payment provider.",
    tier: 1,
    labels: ["payments", "go"],
    links: [
      {
        kind: "repository",
        name: "storefront/payments",
        url: "https://example.com/storefront/payments",
      },
      {
        kind: "dashboard",
        name: "Latency and errors",
        url: "https://example.com/dashboards/payments",
      },
      { kind: "on_call", name: "Payments on call", url: "https://example.com/oncall/payments" },
    ],
  });
  const orders = await service({
    name: "Order service",
    description: "Keeps carts, orders and their history.",
    tier: 2,
    labels: ["orders", "go"],
    dependsOn: [payments.id],
  });
  await service({
    name: "Storefront web",
    description: "The shop customers see in the browser.",
    tier: 1,
    labels: ["web"],
    dependsOn: [payments.id, orders.id],
  });
  await service({
    name: "Receipt mailer",
    description: "Sends receipts and shipping updates.",
    lifecycle: "experimental",
    tier: 3,
    labels: ["email"],
    dependsOn: [orders.id],
  });
  await service({
    name: "Legacy checkout",
    description: "The old checkout page, kept until saved cards ship.",
    lifecycle: "deprecated",
    tier: 4,
    labels: ["web"],
  });
  await api(facilitator, "POST", `${team}/services/${payments.id}/related/projects`, {
    id: storefront.projectId,
  });
  await api(facilitator, "POST", `${team}/services/${payments.id}/related/items`, {
    id: storefront.itemIds[0],
  });

  // objectives for the quarter, one with key results counted from the work itself
  const quarterStart = new Date();
  quarterStart.setMonth(Math.floor(quarterStart.getMonth() / 3) * 3, 1);
  const quarterEnd = new Date(quarterStart.getFullYear(), quarterStart.getMonth() + 3, 0);
  const iso = (d: Date) =>
    `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
  const period = {
    periodKind: "quarter",
    periodStart: iso(quarterStart),
    periodEnd: iso(quarterEnd),
  };
  const goal = await api(facilitator, "POST", `${team}/objectives`, {
    title: "Make paying the easiest part of the shop",
    description: "Shoppers should reach the confirmation page in a few taps.",
    ownerId: facilitator.id,
    ...period,
  });
  const keyResult = (objectiveId: string, data: Record<string, unknown>) =>
    api(facilitator, "POST", `${team}/objectives/${objectiveId}/key-results`, {
      unit: "",
      source: "manual",
      startValue: 0,
      currentValue: 0,
      ...data,
    });
  const conversion = await keyResult(goal.id, {
    title: "Raise checkout conversion",
    unit: "%",
    startValue: 62,
    targetValue: 75,
    currentValue: 69,
  });
  void conversion;
  const delivery = await keyResult(goal.id, {
    title: "Ship the checkout epic",
    source: "epics",
    targetValue: 1,
  });
  await api(
    facilitator,
    "POST",
    `${team}/objectives/${goal.id}/key-results/${delivery.id}/related`,
    { id: storefront.epicIds[0] },
  );
  await keyResult(goal.id, {
    title: "Cut payment errors",
    unit: "per 1000",
    startValue: 14,
    targetValue: 4,
    currentValue: 9,
  });
  await api(facilitator, "POST", `${team}/objectives/${goal.id}/updates`, {
    status: "on_track",
    note: "Conversion is climbing since guest checkout shipped.",
    keyResults: [],
  });
  const child = await api(facilitator, "POST", `${team}/objectives`, {
    title: "Keep the payment provider upgrade on schedule",
    ownerId: p("jordan").id,
    parentId: goal.id,
    ...period,
  });
  await keyResult(child.id, {
    title: "Ship the SDK upgrade",
    unit: "%",
    targetValue: 100,
    currentValue: 40,
  });

  // initiatives that group the epics, on the planning board of the team
  const initiative = (data: Record<string, unknown>) =>
    api(facilitator, "POST", `${team}/initiatives`, {
      description: "",
      ownerId: facilitator.id,
      ...data,
    });
  const checkout = await initiative({
    title: "Faster, calmer checkout",
    description: "Saved cards, wallets and fewer steps between the cart and the receipt.",
    startDate: day(-28),
    endDate: day(23),
    status: "on_track",
  });
  for (const id of storefront.epicIds) {
    await api(facilitator, "POST", `${team}/initiatives/${checkout.id}/items`, { id, teamId });
  }
  await initiative({
    title: "Payment provider upgrade",
    startDate: day(-10),
    endDate: day(14),
    status: "at_risk",
    ownerId: p("jordan").id,
  });
  await initiative({
    title: "Guest checkout",
    startDate: day(-60),
    endDate: day(-15),
    status: "done",
    ownerId: p("sam").id,
  });
  await initiative({
    title: "Wallets and gift cards",
    startDate: day(10),
    endDate: day(70),
    status: "planned",
    ownerId: p("riley").id,
  });

  const page = facilitator.page;
  await page.setViewportSize({ width: 1440, height: 1000 });
  const shoot = async (route: string, name: string, ready: string, height = 1000) => {
    await page.goto(`/team/${teamId}${route}`);
    await expect(page.getByText(ready).locator("visible=true").first()).toBeVisible();
    await page.waitForTimeout(1200);
    await capture(page, name, { height });
  };
  await shoot(`/roadmaps/${roadmap.id}`, "team_roadmap", "Faster, calmer checkout", 760);
  await shoot(`/objectives/${goal.id}`, "team_objective_detail", "Raise checkout conversion", 860);
});

// the profile's External Connections tab: the keys an agent signs in with and how to connect it over MCP.
// The same picture is used in docs/img for the user guide.
test("ai agents", async () => {
  const person = p("avery");
  await api(person, "POST", `/api/users/${person.id}/apikeys`, { name: "Claude Code" });
  await api(person, "POST", `/api/users/${person.id}/apikeys`, { name: "Deploy script" });

  const page = person.page;
  await page.goto("/profile?tab=connections");
  const section = page.getByTestId("mcp-connection");
  await expect(section).toBeVisible();
  await expect(page.getByTestId("apikey")).toHaveCount(2);
  await page.waitForTimeout(500);
  // hide the header first, as it moves everything up, then take the keys and the connection steps, without the
  // list of connections below them
  await tidy(page);
  const scrollY = await page.evaluate(() => window.scrollY);
  const keysBox = (await page.getByTestId("apikeys").boundingBox())!;
  const sectionBox = (await section.boundingBox())!;
  const top = Math.max(0, keysBox.y + scrollY - 24);
  const clip = {
    x: 0,
    y: top,
    width: page.viewportSize()!.width,
    height: sectionBox.y + scrollY + sectionBox.height + 24 - top,
  };
  await capture(page, "mcp", { clip });
  await page.screenshot({
    path: path.resolve(__dirname, "../../docs/img/api-access.png"),
    fullPage: true,
    clip,
  });
});

test("retrospective setup", async () => {
  const page = p("avery").page;
  await page.goto("/retros");
  const form = page.locator('div.p-6:has(form[name="createRetro"])');
  await expect(form).toBeVisible();
  await form.getByPlaceholder(/retro name/i).fill("Sprint 25 Retrospective");
  await page.waitForTimeout(500);
  await capture(page, "retro_create", { target: form, height: 690 });
});

// Seven finished retros before the one the team just ran, two weeks apart, that show a team improving: more of them
// take part, action items get finished and the ROTI score climbs, while a few themes keep coming back.
const trendHistory = [
  {
    worked: 3,
    improve: 6,
    question: 1,
    contributors: 3,
    actions: [4, 1],
    roti: [3, 3, 2],
    tags: ["CI", "Meetings", "Refinement"],
  },
  {
    worked: 4,
    improve: 6,
    question: 2,
    contributors: 4,
    actions: [4, 2],
    roti: [3, 4, 3, 3],
    tags: ["CI", "Meetings", "Pairing"],
  },
  {
    worked: 4,
    improve: 5,
    question: 2,
    contributors: 4,
    actions: [3, 2],
    roti: [3, 3, 4, 3],
    tags: ["CI", "Refinement"],
  },
  {
    worked: 5,
    improve: 5,
    question: 1,
    contributors: 5,
    actions: [4, 3],
    roti: [4, 3, 4, 4, 3],
    tags: ["CI", "Meetings", "Pairing"],
  },
  {
    worked: 6,
    improve: 4,
    question: 2,
    contributors: 5,
    actions: [3, 3],
    roti: [4, 4, 5, 4, 4],
    tags: ["Meetings", "Refinement"],
  },
  {
    worked: 6,
    improve: 4,
    question: 1,
    contributors: 6,
    actions: [4, 4],
    roti: [4, 5, 4, 4, 5, 4],
    tags: ["CI", "Pairing"],
  },
  {
    worked: 7,
    improve: 3,
    question: 2,
    contributors: 6,
    actions: [3, 3],
    roti: [5, 4, 5, 4, 4, 5],
    tags: ["CI", "Refinement"],
  },
];

const trendFeedback: Record<string, string[]> = {
  worked: [
    "Pairing caught bugs early",
    "Smooth release",
    "Clear sprint goal",
    "Good async updates",
    "Quick code reviews",
    "Great demo feedback",
    "Calm on-call week",
  ],
  improve: [
    "Flaky tests",
    "Too many meetings",
    "Vague acceptance criteria",
    "Slow CI pipeline",
    "Late scope changes",
    "Unclear ownership",
    "Review queue backlog",
  ],
  question: ["No-meeting Wednesday?", "QA in refinement?"],
};

test("retro trends", async () => {
  const pool = setupDB();
  const crewIds = people.map((person) => p(person.key).id);
  try {
    await pool.query(
      `DELETE FROM thunderdome.retro WHERE team_id = $1 AND name LIKE 'Sprint % Retrospective' AND name <> 'Sprint 24 Retrospective'`,
      [teamId],
    );
    for (const [index, past] of trendHistory.entries()) {
      const daysAgo = (trendHistory.length - index) * 14;
      const { rows } = await pool.query(
        `INSERT INTO thunderdome.retro (owner_id, name, phase, team_id, created_date, updated_date, last_active)
         VALUES ($1, $2, 'completed', $3, NOW() - $4 * INTERVAL '1 day', NOW() - $4 * INTERVAL '1 day', NOW() - $4 * INTERVAL '1 day')
         RETURNING id`,
        [crewIds[0], `Sprint ${17 + index} Retrospective`, teamId, daysAgo],
      );
      const retroId = rows[0].id;
      for (const userId of crewIds) {
        await pool.query(
          `INSERT INTO thunderdome.retro_user (retro_id, user_id, active, abandoned, spectator) VALUES ($1, $2, false, false, false)`,
          [retroId, userId],
        );
      }

      let written = 0;
      for (const type of ["worked", "improve", "question"] as const) {
        for (let n = 0; n < past[type]; n++) {
          // the improvement items carry the themes that keep coming back
          const tags = type === "improve" && n < past.tags.length ? [past.tags[n]] : [];
          await pool.query(
            `INSERT INTO thunderdome.retro_item (retro_id, user_id, content, type, tags) VALUES ($1, $2, $3, $4, $5)`,
            [
              retroId,
              crewIds[written++ % past.contributors],
              trendFeedback[type][n % trendFeedback[type].length],
              type,
              tags,
            ],
          );
        }
      }
      for (const [n, score] of past.roti.entries()) {
        await pool.query(
          `INSERT INTO thunderdome.retro_roti (retro_id, user_id, score) VALUES ($1, $2, $3)`,
          [retroId, crewIds[n], score],
        );
      }
      const [total, done] = past.actions;
      for (let n = 0; n < total; n++) {
        await pool.query(
          `INSERT INTO thunderdome.retro_action (retro_id, content, completed) VALUES ($1, $2, $3)`,
          [retroId, `Follow-up ${n + 1}`, n < done],
        );
      }
    }
    // the retro the team has just run is the last point, and its action items are not all done yet either
    await pool.query(
      `UPDATE thunderdome.retro_action SET completed = true
       WHERE id IN (SELECT a.id FROM thunderdome.retro_action a JOIN thunderdome.retro r ON r.id = a.retro_id
         WHERE r.team_id = $1 AND r.name = 'Sprint 24 Retrospective' ORDER BY a.created_date LIMIT 2)`,
      [teamId],
    );
  } finally {
    await pool.end();
  }

  const page = p("avery").page;
  await page.goto(`/team/${teamId}`);
  const trends = page.getByTestId("retro-trends");
  await expect(trends).toBeVisible();
  await expect(trends.getByTestId("trend-tags")).toBeVisible();
  await page.waitForTimeout(1000);
  await capture(page, "retro_trends", { target: trends });
});

// the top of the home page as someone who is not signed in sees it, used by the repository README
test("home page", async ({ browser, baseURL }) => {
  const context = await browser.newContext({
    baseURL,
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 1,
    colorScheme: "light",
  });
  const page = await context.newPage();
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.waitForTimeout(1500);
  await capture(page, "home", { height: 1020 });
  await context.close();
});

// the picture link previews show, which has a fixed name and size because the page's meta tags point to it
test("share preview", async ({ browser, baseURL }) => {
  const context = await browser.newContext({
    baseURL,
    viewport: { width: 1200, height: 630 },
    deviceScaleFactor: 1,
    colorScheme: "light",
  });
  await context.addInitScript(() => localStorage.setItem("theme", "light"));
  const page = await context.newPage();
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.waitForTimeout(1500);
  await tidy(page);
  await page.mouse.move(0, 0);
  await page.screenshot({ path: path.join(previewDir, `og_main_preview_${stamp}.png`) });
  await context.close();
});
