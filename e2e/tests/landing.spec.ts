import { expect, test } from "@playwright/test";

test.beforeEach(async ({ page }) => {
  await page.goto("/");
});

test("Landing Page", { tag: "@landing" }, async ({ page }) => {
  const title = page.locator("h1 + p");
  await expect(title).toHaveText(
    "Transform your agile ceremonies from time-wasters into team-builders. Get the tools that make Planning Poker, retrospectives, Sprint Reviews, and story mapping actually work for remote and in-person teams.",
  );
});

test(
  "Teams landing page is public and linked from the landing page",
  { tag: "@landing" },
  async ({ page }) => {
    await page.getByTestId("landing-teams-link").getByRole("link").click();

    await expect(page).toHaveURL(/\/for-teams$/);
    await expect(
      page.getByRole("heading", {
        level: 1,
        name: "One Arena for Every Team in Your Organization",
      }),
    ).toBeVisible();
    await expect(page.getByRole("heading", { name: "Find the Right Person Fast" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Create Your Team" })).toHaveAttribute(
      "href",
      "/register",
    );
  },
);

test(
  "Daily standup landing page is public and linked from the header and the landing page",
  { tag: "@landing" },
  async ({ page }) => {
    await page.getByRole("link", { name: "Daily Standup" }).first().click();

    await expect(page).toHaveURL(/\/daily-standup$/);
    await expect(
      page.getByRole("heading", {
        level: 1,
        name: "The Async Daily Standup That Surfaces Blockers, Not Status Updates",
      }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Park the Tangents, Keep the Standup Short" }),
    ).toBeVisible();
    await expect(page).toHaveTitle("Async Daily Standup Tool | Thunderdome");
    await expect(
      page.getByRole("link", { name: "Start Your Daily Standup" }).first(),
    ).toHaveAttribute("href", "/register");

    await page.goto("/");
    await page
      .locator("#checkins")
      .getByRole("link", { name: "Learn About the Daily Standup" })
      .click();
    await expect(page).toHaveURL(/\/daily-standup$/);
  },
);

test(
  "Organizations landing page is public and linked from the header",
  { tag: "@landing" },
  async ({ page }) => {
    await page.getByRole("link", { name: "For Organizations" }).first().click();

    await expect(page).toHaveURL(/\/for-organizations$/);
    await expect(
      page.getByRole("heading", {
        level: 1,
        name: "The People Behind Every Team, in One Place",
      }),
    ).toBeVisible();
    await expect(page.getByRole("heading", { name: "Know Who Knows What" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Create Your Organization" })).toHaveAttribute(
      "href",
      "/register",
    );
  },
);

test.describe("Page titles and descriptions", { tag: "@landing" }, () => {
  const head = async (page, path: string) => {
    const html = await (await page.request.get(path)).text();
    const tag = (pattern: RegExp) => html.match(pattern)?.[1];

    return {
      title: tag(/<title>([^<]*)<\/title>/),
      description: tag(/<meta name="description" content="([^"]*)"/),
      robots: tag(/<meta name="robots" content="([^"]*)"/),
      canonical: tag(/<link rel="canonical" href="([^"]*)"/),
      ogTitle: tag(/<meta property="og:title" content="([^"]*)"/),
      ogUrl: tag(/<meta property="og:url" content="([^"]*)"/),
    };
  };

  test("a public page is served with its own title, description and canonical link", async ({
    page,
  }) => {
    const standup = await head(page, "/daily-standup");

    expect(standup.title).toBe("Async Daily Standup Tool | Thunderdome");
    expect(standup.description).toContain("daily standup");
    expect(standup.robots).toBe("index, follow");
    expect(standup.canonical).toMatch(/\/daily-standup$/);
    expect(standup.ogTitle).toBe(standup.title);
    expect(standup.ogUrl).toBe(standup.canonical);

    const retros = await head(page, "/retros");
    expect(retros.title).not.toBe(standup.title);
    expect(retros.description).not.toBe(standup.description);
  });

  test("a page behind sign in is not listed", async ({ page }) => {
    const dashboard = await head(page, "/dashboard");

    expect(dashboard.robots).toBe("noindex, nofollow");
    expect(dashboard.canonical).toBeUndefined();
  });

  test("the browser title follows the page when navigating in the app", async ({ page }) => {
    await page.goto("/daily-standup");
    await expect(page).toHaveTitle("Async Daily Standup Tool | Thunderdome");

    await page.getByRole("link", { name: "For Teams" }).first().click();
    await expect(page).toHaveURL(/\/for-teams$/);
    await expect(page).toHaveTitle("Thunderdome for Teams and Organizations | Thunderdome");
  });
});
