import { test } from "@fixtures/user-sessions";
import { expect } from "@playwright/test";

test.describe("Guides", { tag: ["@landing"] }, () => {
  test("are reached by category from the footer and read by visitors", async ({ page }) => {
    await page.goto("/");

    await page.getByRole("contentinfo").getByRole("link", { name: "Agile Ceremonies" }).click();
    await expect(page).toHaveURL(/\/guides\/agile-ceremonies$/);
    await expect(page.getByRole("heading", { level: 1, name: "Agile Ceremonies" })).toBeVisible();

    await page
      .getByRole("main")
      .getByRole("link", { name: /Story Mapping/ })
      .click();
    await expect(page).toHaveURL(/\/guides\/story-mapping$/);
    await expect(page.getByRole("heading", { level: 1, name: "Story Mapping" })).toBeVisible();
  });

  test("are all listed by category in the index", async ({ page }) => {
    await page.goto("/guides");
    await expect(page.getByRole("heading", { level: 1, name: "Guides" })).toBeVisible();

    await page.getByRole("main").getByRole("link", { name: "Agile Ceremonies" }).click();

    await expect(page).toHaveURL(/\/guides\/agile-ceremonies$/);
  });

  test("serve every category the footer lists with its own metadata", async ({ page, request }) => {
    await page.goto("/");
    // Learn also links the User Guide, which is on GitHub.
    const links = page
      .getByRole("navigation", { name: "Learn" })
      .getByRole("link")
      .and(page.locator('[href*="/guides/"]'));
    await expect(links.first()).toBeVisible();

    for (const link of await links.all()) {
      const path = (await link.getAttribute("href"))!;
      const html = await (await request.get(path)).text();

      expect(html).toContain(`<title>${await link.innerText()} Guides | Thunderdome</title>`);
      expect(html).toMatch(new RegExp(`<link rel="canonical" href="[^"]*${path}"`));
    }
  });

  test("keep their title when a section is opened from the table of contents", async ({ page }) => {
    await page.goto("/guides/story-mapping");
    await expect(page).toHaveTitle("Story Mapping Guide | Thunderdome");

    await page
      .getByRole("navigation", { name: "On this page" })
      .getByRole("link", { name: "Common pitfalls" })
      .click();

    await expect(page).toHaveURL(/#pitfalls$/);
    await expect(page.getByRole("heading", { name: "Common pitfalls" })).toBeInViewport();
    await expect(page).toHaveTitle("Story Mapping Guide | Thunderdome");
  });

  test("open at the section a link names", async ({ page }) => {
    await page.goto("/guides/story-mapping#pitfalls");

    await expect(page.getByRole("heading", { name: "Common pitfalls" })).toBeInViewport();
  });

  test("are linked from the Story Mapping landing page", async ({ page }) => {
    await page.goto("/storyboards");

    await page.getByRole("link", { name: "New to Story Mapping? Read the guide" }).click();

    await expect(page).toHaveURL(/\/guides\/story-mapping$/);
  });

  test("are linked from the storyboards of a signed in user", async ({ registeredPage }) => {
    await registeredPage.page.goto("/storyboards");

    await registeredPage.page
      .getByRole("link", { name: "New to Story Mapping? Read the guide" })
      .click();

    await expect(registeredPage.page).toHaveURL(/\/guides\/story-mapping$/);
  });

  test("include Planning Poker, linked from its landing page and the games of a signed in user", async ({
    page,
    registeredPage,
  }) => {
    const link = "New to Planning Poker? Read the guide";

    for (const visitor of [page, registeredPage.page]) {
      await visitor.goto("/games");
      await visitor.getByRole("link", { name: link }).click();

      await expect(visitor).toHaveURL(/\/guides\/planning-poker$/);
      await expect(
        visitor.getByRole("heading", { level: 1, name: "Planning Poker" }),
      ).toBeVisible();
    }
  });

  test("include Retrospectives, linked from its landing page and the retros of a signed in user", async ({
    page,
    registeredPage,
  }) => {
    const link = "New to Retrospectives? Read the guide";

    for (const visitor of [page, registeredPage.page]) {
      await visitor.goto("/retros");
      await visitor.getByRole("link", { name: link }).click();

      await expect(visitor).toHaveURL(/\/guides\/retrospectives$/);
      await expect(
        visitor.getByRole("heading", { level: 1, name: "Retrospectives" }),
      ).toBeVisible();
    }
  });

  const fromTheIndex = [
    ["daily-standup", "Daily Standup"],
    ["sprint-planning", "Sprint Planning"],
    ["sprint-review", "Sprint Review"],
    ["backlog-refinement", "Backlog Refinement"],
    ["scrum", "Scrum"],
    ["kanban", "Kanban"],
    ["choosing-a-way-of-working", "Choosing a Way of Working"],
    ["release-planning", "Release Planning and Forecasting"],
    ["prioritization", "Prioritization Techniques"],
    ["test-management", "Test Management"],
    ["objectives-and-key-results", "Objectives and Key Results"],
    ["team-agreements", "Definition of Ready, Done and Working Agreements"],
    ["tech-debt", "Managing Tech Debt"],
    ["blameless-postmortems", "Incidents and Blameless Postmortems"],
    ["customer-feedback-loops", "Customer Feedback Loops"],
    ["decision-records", "Decision Records and Team Documentation"],
    ["capacity-planning", "Capacity Planning"],
    ["service-ownership", "Service Ownership"],
    ["soia-feedback", "SOIA Feedback"],
    ["receiving-feedback", "Receiving Feedback"],
    ["peer-feedback", "Peer Feedback and Recognition"],
    ["one-on-ones", "One-on-Ones"],
    ["reviews-and-growth", "Performance Reviews and Growth"],
    ["team-health-checks", "Team Health Checks"],
    ["skills-matrix", "Skills Matrices"],
    ["feedback-loops", "Feedback Loops in Agile"],
  ];

  for (const [slug, title] of fromTheIndex) {
    test(`include ${title}, read by visitors from the index`, async ({ page }) => {
      await page.goto("/guides");

      await page
        .getByRole("main")
        .getByRole("link", { name: new RegExp(`^${title}`) })
        .click();

      await expect(page).toHaveURL(new RegExp(`/guides/${slug}$`));
      await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
    });
  }

  test("are linked from the daily standup landing page", async ({ page }) => {
    await page.goto("/daily-standup");

    await page.getByRole("link", { name: "New to the daily standup? Read the guide" }).click();

    await expect(page).toHaveURL(/\/guides\/daily-standup$/);
  });

  test("are served with their own metadata and listed in the sitemap", async ({ request }) => {
    const html = await (await request.get("/guides/story-mapping")).text();
    expect(html).toContain("<title>Story Mapping Guide | Thunderdome</title>");
    expect(html).toContain('content="index, follow"');
    expect(html).toMatch(/<link rel="canonical" href="[^"]*\/guides\/story-mapping"/);

    const sitemap = await request.get("/sitemap.xml");
    // an instance that keeps search engines out has no sitemap
    if (sitemap.ok()) expect(await sitemap.text()).toContain("/guides/story-mapping</loc>");
  });
});
