import type { Page } from "@playwright/test";
import { expect, test } from "@fixtures/integration-setup";
import type { Member } from "@fixtures/integration-setup";
import { fakeRepository } from "@fixtures/fake-github";
import { PokerGitHubPage } from "@fixtures/pages/poker-github-page";
import { PokerIntegrationPage } from "@fixtures/pages/poker-integration-page";
import { LoginPage } from "@fixtures/pages/login-page";

const pokerGame = (name: string) => ({
  name,
  pointValuesAllowed: ["0", "1", "2", "3", "5", "8", "13", "?"],
  pointAverageRounding: "ceil",
  plans: [],
  autoFinishVoting: false,
});

/** makes a game and opens it, as the member */
async function openGame(page: Page, member: Member, name: string) {
  const created = await page.request.post(`/api/users/${member.id}/battles`, {
    data: pokerGame(name),
  });
  const game = (await created.json()).data;
  await page.goto(`/game/${game.id}`);

  return game as { id: string };
}

test.describe("GitHub in Poker Planning", { tag: ["@integration", "@poker"] }, () => {
  test("imports the issues of a repository with their details, once each", async ({
    page,
    member,
    githubConnection,
    fakeGitHub,
  }) => {
    const created = await page.request.post(`/api/users/${member.id}/battles`, {
      data: pokerGame("GitHub imports"),
    });
    const game = (await created.json()).data;
    await page.goto(`/game/${game.id}`);
    const github = new PokerGitHubPage(page);

    await github.search(githubConnection.id);
    // the pull request GitHub counts among the issues is not one
    await expect(github.issues).toHaveCount(3);
    await expect(github.query).toContainText(`repo:${fakeRepository} is:issue is:open`);
    const searched = fakeGitHub.sent("GET", "/search/issues").at(-1);
    expect(searched?.query.get("q")).toContain(`repo:${fakeRepository}`);
    expect(searched?.query.get("q")).toContain("is:issue");

    await page.getByTestId("github-import").first().click();
    await page.getByText("All stories have been imported!").waitFor({ state: "hidden" });
    // the rest, the first isn't added again
    await github.importAllBtn.click();
    await expect(page.getByText("All stories have been imported!")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("plan-name")).toHaveCount(3);

    const stories = (await (await page.request.get(`/api/battles/${game.id}`)).json()).data.plans;
    expect(stories.map((s: { referenceId: string }) => s.referenceId)).toEqual([
      `${fakeRepository}#1`,
      `${fakeRepository}#2`,
      `${fakeRepository}#3`,
    ]);
    expect(stories[0]).toMatchObject({
      name: "Fix the login page",
      type: "Bug",
      priority: 3,
      link: `${fakeGitHub.address}/${fakeRepository}/issues/1`,
    });
    // what GitHub rendered is made safe, links are made to work away from it and images become links
    expect(stories[0].description).toContain(
      `href="${fakeGitHub.address}/${fakeRepository}/issues/9"`,
    );
    expect(stories[0].description).toContain("☑ reproduced");
    expect(stories[0].description).toContain(
      `href="${fakeGitHub.address}/${fakeRepository}/assets/shot.png"`,
    );
    expect(stories[0].description).not.toContain("<script");
    expect(stories[0].description).not.toContain("<img");
    expect(stories[0].description).not.toContain("<input");
    // a type game stories don't have is a story, and an issue with no body has no description
    expect(stories[1]).toMatchObject({ type: "Story", description: "" });
  });

  test("finds issues by words, closed ones included, and lets the search be written", async ({
    page,
    member,
    githubConnection,
    fakeGitHub,
  }) => {
    fakeGitHub.issues[1].state = "closed";
    await openGame(page, member, "GitHub searches");
    const github = new PokerGitHubPage(page);
    await github.open(githubConnection.id);
    await github.repositorySelect.selectOption(fakeRepository);

    await github.textField.fill("search");
    await expect(github.query).toContainText("search");
    await github.searchBtn.click();
    // it is closed, and only the open are asked for
    await expect(page.getByText("No stories found for this search.")).toBeVisible();

    await page.getByTestId("github-edit-query").click();
    const field = page.getByLabel("GitHub search");
    await expect(field).toHaveValue(/repo:acme\/widgets is:issue is:open/);
    await field.fill(`repo:${fakeRepository} search`);
    await github.searchBtn.click();
    await expect(github.issues).toHaveCount(1);
    await expect(github.issues.first()).toContainText("Speed up search");
  });

  test("starts with the repository last used", async ({ page, member, githubConnection }) => {
    await openGame(page, member, "GitHub repositories");
    const github = new PokerGitHubPage(page);
    await github.open(githubConnection.id);
    await github.repositorySelect.selectOption(fakeRepository);
    await page.keyboard.press("Escape");

    await github.open(githubConnection.id);

    await expect(github.repositorySelect).toHaveValue(fakeRepository);
    await expect(github.query).toContainText(`repo:${fakeRepository}`);
  });

  test("imports the issues chosen while creating a game", async ({
    page,
    githubConnection,
    fakeGitHub,
  }) => {
    await page.goto("/games");
    await page.getByRole("button", { name: "Create Game" }).first().click();
    await page.locator("#battleName").fill("Created with GitHub issues");
    const github = new PokerGitHubPage(page);
    await github.search(githubConnection.id);
    await page.getByTestId("github-import").nth(1).click();
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("pending-issues")).toContainText(`${fakeRepository}#2`);

    await page.locator("form[name=createBattle] button[type=submit]").click();
    await page.waitForURL(/\/game\//);

    await expect(page.getByTestId("plan-name")).toHaveText(["Speed up search"]);
    // fetched by the server with the person's token, the browser never saw GitHub
    expect(fakeGitHub.sent("GET", `/repos/${fakeRepository}/issues/2`).length).toBeGreaterThan(0);
  });

  test("only a facilitator can import, and only issues that exist", async ({
    page,
    member,
    githubConnection,
    browser,
    testDatabase,
  }) => {
    const created = await page.request.post(`/api/users/${member.id}/battles`, {
      data: pokerGame("GitHub facilitated"),
    });
    const game = (await created.json()).data;

    const missing = await page.request.post(`/api/battles/${game.id}/imports`, {
      data: { connectionId: githubConnection.id, issueKeys: [`${fakeRepository}#99`] },
    });
    expect(missing.ok()).toBe(false);
    const malformed = await page.request.post(`/api/battles/${game.id}/imports`, {
      data: { connectionId: githubConnection.id, issueKeys: ["../../user#1"] },
    });
    expect(malformed.ok()).toBe(false);

    const { seeder } = testDatabase;
    const other = await seeder.createUser("Player", seeder.generateEmail("player"));
    const context = await browser.newContext();
    const otherPage = await context.newPage();
    const login = new LoginPage(otherPage);
    await login.goto();
    await login.login(other.email, "kentRules!");
    await expect(otherPage.locator("h1")).toContainText("Welcome back");

    const refused = await otherPage.request.post(`/api/battles/${game.id}/imports`, {
      data: { connectionId: githubConnection.id, issueKeys: [`${fakeRepository}#1`] },
    });
    expect(refused.status()).toBe(403);
    await context.close();
  });

  test("copies the pictures GitHub holds when asked", async ({
    page,
    member,
    githubConnection,
  }) => {
    const created = await page.request.post(`/api/users/${member.id}/battles`, {
      data: pokerGame("GitHub pictures"),
    });
    const game = (await created.json()).data;
    await page.goto(`/game/${game.id}`);
    const github = new PokerGitHubPage(page);

    await github.importAll(githubConnection.id, true);

    const imagePath = `/api/battles/${game.id}/images/`;
    await expect
      .poll(
        async () => {
          const plans = (await (await page.request.get(`/api/battles/${game.id}`)).json()).data
            .plans as { description: string }[];
          return plans.filter((s) => s.description.includes(imagePath)).length;
        },
        { timeout: 20000 },
      )
      .toBe(1);
  });

  test("sends estimates back to a label or a comment of the issue", async ({
    page,
    member,
    fakeGitHub,
  }) => {
    const connected = await page.request.post(`/api/users/${member.id}/connections`, {
      data: {
        provider: "github",
        name: "Writes",
        address: fakeGitHub.address,
        token: fakeGitHub.token,
        allowWrite: true,
      },
    });
    const connectionId = (await connected.json()).data.id;
    const game = await openGame(page, member, "GitHub estimates");
    await new PokerGitHubPage(page).importAll(connectionId);
    const poker = new PokerIntegrationPage(page);
    await poker.estimatePanel.waitFor();
    await (await poker.sendEstimatesToggle()).check();

    // GitHub has no field of its own for estimates, so which one is chosen
    await poker.point("Fix the login page", "5");
    const story = poker.estimate(`${fakeRepository}#1`);
    await expect(story.getByTestId("estimate-state")).toContainText("Choose which field");
    await story.getByTestId("estimate-field").click();
    await page.getByLabel("Story points field").selectOption("label");
    await story.getByTestId("estimate-use-field").click();
    await expect(story.getByTestId("estimate-state")).toContainText("Sent 5");
    expect(fakeGitHub.written.get(1)?.labels).toEqual(["points:5"]);

    // pointing it again moves the label rather than adding one
    await poker.point("Fix the login page", "8");
    await expect(story.getByTestId("estimate-state")).toContainText("Sent 8");
    expect(fakeGitHub.written.get(1)?.labels).toEqual(["points:8"]);

    // the comment is kept up to date, not added to. The choice is the one the panel makes, applying to the repository.
    const stories = (await (await page.request.get(`/api/battles/${game.id}`)).json()).data
      .plans as { id: string; referenceId: string }[];
    const chosen = await page.request.put(
      `/api/battles/${game.id}/estimate-sync/stories/${stories.find((s) => s.referenceId === `${fakeRepository}#1`)!.id}/field`,
      {
        data: { fieldId: "comment" },
      },
    );
    expect(chosen.ok()).toBeTruthy();
    await poker.point("Fix the login page", "13");
    await expect(story.getByTestId("estimate-state")).toContainText("Sent 13");
    const comments = fakeGitHub.written.get(1)?.comments ?? [];
    expect(comments).toHaveLength(1);
    expect(comments[0].body).toContain("**13**");
  });
});
