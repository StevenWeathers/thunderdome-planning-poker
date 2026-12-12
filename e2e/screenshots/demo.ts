import { Browser, BrowserContext, Locator, Page, expect } from "@playwright/test";
import * as path from "path";
import { ThunderdomeSeeder } from "../fixtures/db/seeder";
import { LoginPage } from "../fixtures/pages/login-page";

// the demo people are recognised, and removed again, by their email domain
export const demoDomain = "demo.thunderdome.example";
const password = "kentRules!";

export const people = [
  { key: "avery", name: "Avery Chen" },
  { key: "jordan", name: "Jordan Patel" },
  { key: "sam", name: "Sam Rivera" },
  { key: "taylor", name: "Taylor Okafor" },
  { key: "morgan", name: "Morgan Lindqvist" },
  { key: "riley", name: "Riley Santos" },
] as const;

export type PersonKey = (typeof people)[number]["key"];

export interface Person {
  key: PersonKey;
  id: string;
  name: string;
  email: string;
  context: BrowserContext;
  page: Page;
}

export const previewDir = path.resolve(__dirname, "../../ui/public/img/previews");

// the date in each file name, so a new set never replaces images an older build still points at
export const stamp =
  process.env.SCREENSHOT_DATE || new Date().toISOString().slice(0, 10).replace(/-/g, "");

export async function seedPeople(pool) {
  const seeder = new ThunderdomeSeeder(pool);
  await pool.query(`DELETE FROM thunderdome.users WHERE email LIKE $1`, [`%@${demoDomain}`]);
  await pool.query(`DELETE FROM thunderdome.team WHERE name = $1`, ["Phoenix Squad"]);

  const seeded: Record<string, { id: string; name: string; email: string }> = {};
  for (const p of people) {
    const email = `${p.key}@${demoDomain}`;
    const user = await seeder.createUser(p.name, email, "REGISTERED", true);
    seeded[p.key] = { id: user.id, name: p.name, email };
  }

  const team = await seeder.createUserTeam("Phoenix Squad", seeded.avery.id);
  for (const p of people.slice(1)) {
    await seeder.addUserToTeam(seeded[p.key].id, team.id);
  }

  return { seeded, team };
}

export async function signIn(
  browser: Browser,
  baseURL: string,
  user: { id: string; name: string; email: string },
  key: PersonKey,
): Promise<Person> {
  const context = await browser.newContext({
    baseURL,
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 1,
    colorScheme: "light",
  });
  await context.addInitScript(() => {
    localStorage.setItem("theme", "light");
    // keeps the page's own session sockets at hand, a session allows only one per person
    const NativeWebSocket = window.WebSocket;
    const sockets: Record<string, WebSocket> = {};
    (window as any).__demoSockets = sockets;
    window.WebSocket = class extends NativeWebSocket {
      constructor(url: string | URL, protocols?: string | string[]) {
        super(url, protocols);
        sockets[new URL(url.toString()).pathname] = this;
      }
    } as typeof WebSocket;
  });
  // the app keeps who is signed in in local storage as well as the session cookie, so sign in through the form
  const page = await context.newPage();
  const login = new LoginPage(page);
  await login.goto();
  await login.login(user.email, password);
  await expect(page.locator("h1")).toHaveText(`Welcome back, ${user.name}`);
  return { key, ...user, context, page };
}

export async function api(person: Person, method: string, url: string, data?: unknown) {
  const res = await person.context.request.fetch(url, { method, data });
  const text = await res.text();
  expect(res.ok(), `${method} ${url}: ${res.status()} ${text}`).toBeTruthy();
  return text ? JSON.parse(text).data : null;
}

/**
 * Sends session events as the person through their page's own socket, for what the page only offers by dragging.
 */
export async function sendEvents(
  person: Person,
  socketPath: string,
  events: { type: string; value: unknown }[],
) {
  await person.page.waitForFunction(
    (socketPath) => (window as any).__demoSockets?.[socketPath]?.readyState === WebSocket.OPEN,
    socketPath,
  );
  await person.page.evaluate(
    async ({ socketPath, events }) => {
      const ws = (window as any).__demoSockets[socketPath] as WebSocket;
      for (const event of events) {
        // event values travel as strings, objects as JSON inside the string
        const value = typeof event.value === "string" ? event.value : JSON.stringify(event.value);
        ws.send(JSON.stringify({ type: event.type, value }));
        await new Promise((r) => setTimeout(r, 150));
      }
    },
    { socketPath, events },
  );
}

// hides what would date a preview or distract from the feature: the app header, footer, toasts and alerts
const tidyCss = `
  header[class~="print:hidden"], footer, [role="status"], .toast { display: none !important; }
  *, *::before, *::after { transition: none !important; animation: none !important; caret-color: transparent !important; }
`;

export async function tidy(page: Page) {
  await page.addStyleTag({ content: tidyCss });
}

async function setTheme(page: Page, theme: "light" | "dark") {
  await page.evaluate((t) => {
    localStorage.setItem("theme", t);
    document.documentElement.classList.toggle("dark", t === "dark");
  }, theme);
  await page.waitForTimeout(250);
}

interface CaptureOptions {
  // one part of the page, in place of the whole width
  target?: Locator;
  // an area of the page, in page coordinates, in place of a target
  clip?: { x: number; y: number; width: number; height: number };
  // how much to keep from the top: of the page in place of the window's height, or of the target
  height?: number;
}

/**
 * Saves a light and a dark preview of the page, or of one part of it.
 */
export async function capture(
  page: Page,
  name: string,
  { target, height, clip }: CaptureOptions = {},
) {
  await tidy(page);
  // no focus rings or hover states left over from setting the scene
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
  await page.mouse.move(0, 0);
  for (const theme of ["light", "dark"] as const) {
    await setTheme(page, theme);
    const file = path.join(previewDir, `${name}_${stamp}_${theme}.png`);
    if (clip) {
      await page.screenshot({ path: file, fullPage: true, clip });
    } else if (target && height) {
      const box = (await target.boundingBox())!;
      const scrollY = await page.evaluate(() => window.scrollY);
      const clip = {
        x: box.x,
        y: box.y + scrollY,
        width: box.width,
        height: Math.min(box.height, height),
      };
      await page.screenshot({ path: file, fullPage: true, clip });
    } else if (target) {
      await target.screenshot({ path: file });
    } else if (height) {
      const width = page.viewportSize()!.width;
      await page.screenshot({ path: file, fullPage: true, clip: { x: 0, y: 0, width, height } });
    } else {
      await page.screenshot({ path: file });
    }
  }
  await setTheme(page, "light");
}

export interface PlayedStory {
  planId: string;
  // each player's vote, with the reason they may have given
  votes: [PersonKey, string, string?][];
  points?: string;
  rationale?: string;
  needsInfo?: string;
}

/**
 * Plays stories through to their points as the people in the game, over their own sockets: the game must be open
 * in each person's page and the first person must be a facilitator.
 */
export async function playStories(
  crew: Record<string, Person>,
  gameId: string,
  facilitator: Person,
  stories: PlayedStory[],
) {
  const socket = `/api/arena/${gameId}`;
  const send = (person: Person, type: string, value: unknown) =>
    sendEvents(person, socket, [{ type, value }]);
  for (const story of stories) {
    await send(facilitator, "activate_plan", story.planId);
    for (const [key, voteValue, comment] of story.votes) {
      await send(crew[key], "vote", {
        planId: story.planId,
        voteValue,
        autoFinishVoting: false,
        comment: comment ?? "",
      });
    }
    await send(facilitator, "end_voting", story.planId);
    if (story.needsInfo !== undefined) {
      await send(facilitator, "story_needs_info", {
        planId: story.planId,
        needsInfo: true,
        note: story.needsInfo,
      });
    }
    if (story.points) {
      await send(facilitator, "finalize_plan", {
        planId: story.planId,
        planPoints: story.points,
        rationale: story.rationale ?? "",
      });
    }
  }
}
