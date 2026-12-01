import { expect, test } from "@fixtures/integration-setup";
import { PokerIntegrationPage } from "@fixtures/pages/poker-integration-page";

const pokerGame = (name: string) => ({
  name,
  pointValuesAllowed: ["0", "1", "2", "3", "5", "8", "13", "?"],
  pointAverageRounding: "ceil",
  plans: [],
  autoFinishVoting: false,
});

test.describe("Jira in Poker Planning", { tag: ["@integration", "@poker"] }, () => {
  test("imports stories with their details, once each", async ({
    page,
    member,
    connection,
    fakeJira,
  }) => {
    const created = await page.request.post(`/api/users/${member.id}/battles`, {
      data: pokerGame("Imports"),
    });
    const game = (await created.json()).data;
    await page.goto(`/game/${game.id}`);
    const jira = new PokerIntegrationPage(page);

    await jira.search(connection.id);
    await expect(page.getByTestId("jira-issue")).toHaveCount(3);
    await page.getByTestId("jira-import").first().click();
    await page.getByText("All stories have been imported!").waitFor({ state: "hidden" });
    // the rest, the first isn't added again
    await jira.importAllBtn.click();
    await expect(page.getByText("All stories have been imported!")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("plan-name")).toHaveCount(3);

    const stories = (await (await page.request.get(`/api/battles/${game.id}`)).json()).data.plans;
    expect(stories.map((s: { referenceId: string }) => s.referenceId)).toEqual([
      "ABC-1",
      "ABC-2",
      "ABC-3",
    ]);
    expect(stories[0]).toMatchObject({
      name: "Fix the login page",
      type: "Bug",
      priority: 3,
      link: `${fakeJira.address}/browse/ABC-1`,
    });
    // what Jira rendered is made safe, and images become links to Jira
    expect(stories[0].description).toContain(`href="${fakeJira.address}/browse/ABC-9"`);
    expect(stories[0].description).toContain(
      `href="${fakeJira.address}/secure/attachment/1/shot.png"`,
    );
    expect(stories[0].description).not.toContain("<script");
    expect(stories[0].description).not.toContain("<img");
    expect(stories[1]).toMatchObject({ type: "Story", priority: 4, description: "" });
  });

  test("imports the issues chosen while creating a game", async ({
    page,
    connection,
    fakeJira,
  }) => {
    await page.goto("/games");
    await page.getByRole("button", { name: "Create Game" }).first().click();
    await page.locator("#battleName").fill("Created with issues");
    const jira = new PokerIntegrationPage(page);
    await jira.search(connection.id);
    await page.getByTestId("jira-import").nth(1).click();
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("pending-issues")).toContainText("ABC-2");

    await page.locator("form[name=createBattle] button[type=submit]").click();
    await page.waitForURL(/\/game\//);

    await expect(page.getByTestId("plan-name")).toHaveText(["Speed up search"]);
    // fetched by the server with the person's token, the browser never saw Jira
    expect(fakeJira.sent("GET", "/search").length).toBeGreaterThan(0);
  });

  test("only a facilitator can import", async ({
    page,
    member,
    connection,
    browser,
    testDatabase,
  }) => {
    const created = await page.request.post(`/api/users/${member.id}/battles`, {
      data: pokerGame("Facilitated"),
    });
    const game = (await created.json()).data;

    const { seeder } = testDatabase;
    const other = await seeder.createUser("Player", seeder.generateEmail("player"));
    const context = await browser.newContext();
    const otherPage = await context.newPage();
    const { LoginPage } = await import("@fixtures/pages/login-page");
    const login = new LoginPage(otherPage);
    await login.goto();
    await login.login(other.email, "kentRules!");
    await expect(otherPage.locator("h1")).toContainText("Welcome back");

    const refused = await otherPage.request.post(`/api/battles/${game.id}/imports`, {
      data: { connectionId: connection.id, issueKeys: ["ABC-1"] },
    });
    expect(refused.status()).toBe(403);
    await context.close();
  });

  test("sends estimates back once the connection allows updates", async ({
    page,
    member,
    fakeJira,
  }) => {
    // a connection that only reads
    const read = await page.request.post(`/api/users/${member.id}/connections`, {
      data: {
        provider: "jira_data_center",
        name: "Reads",
        address: fakeJira.address,
        token: fakeJira.token,
      },
    });
    const connectionId = (await read.json()).data.id;
    const created = await page.request.post(`/api/users/${member.id}/battles`, {
      data: pokerGame("Estimates"),
    });
    const game = (await created.json()).data;
    await page.goto(`/game/${game.id}`);
    const jira = new PokerIntegrationPage(page);
    await jira.importAll(connectionId);
    await jira.estimatePanel.waitFor();
    await expect(jira.estimatePanel.getByTestId("estimate-story")).toHaveCount(0);

    // off until turned on, so pointing sends nothing
    await jira.point("Fix the login page", "3");
    await expect(page.getByTestId("plan-points").first()).toHaveText("3");
    expect(fakeJira.sent("PUT", "/issue/10001")).toHaveLength(0);

    await (await jira.sendEstimatesToggle()).check();
    await jira.point("Fix the login page", "5");
    await expect(jira.estimate("ABC-1").getByTestId("estimate-state")).toContainText("read only");
    expect(fakeJira.sent("PUT", "/issue/10001")).toHaveLength(0);

    // allowing updates, and sending again
    const allowed = await page.request.put(
      `/api/users/${member.id}/connections/${connectionId}/access`,
      {
        data: { allowWrite: true },
      },
    );
    expect(allowed.ok()).toBeTruthy();
    await jira.estimate("ABC-1").getByTestId("estimate-send").click();
    await expect(jira.estimate("ABC-1").getByTestId("estimate-state")).toContainText("Sent 5");
    const writes = fakeJira.sent("PUT", "/issue/10001");
    expect(writes).toHaveLength(1);
    expect(JSON.parse(writes[0].body)).toEqual({ fields: { customfield_10016: 5 } });
  });

  test("shows why Jira refused, and asks which field when it isn't clear", async ({
    page,
    member,
    connection,
    fakeJira,
  }) => {
    const created = await page.request.post(`/api/users/${member.id}/battles`, {
      data: pokerGame("Refusals"),
    });
    const game = (await created.json()).data;
    await page.goto(`/game/${game.id}`);
    const jira = new PokerIntegrationPage(page);
    await jira.importAll(connection.id);
    await jira.estimatePanel.waitFor();
    await (await jira.sendEstimatesToggle()).check();

    fakeJira.writeStatus = 400;
    await jira.point("Fix the login page", "8");
    await expect(jira.estimate("ABC-1").getByTestId("estimate-state")).toContainText(
      "The issue is closed.",
    );

    // two number fields, neither the one Jira uses for estimates
    fakeJira.writeStatus = 204;
    fakeJira.editFields = {
      customfield_20001: { name: "Budget", schema: { type: "number" } },
      customfield_20002: { name: "Effort", schema: { type: "number" } },
    };
    await jira.point("Speed up search", "2");
    const story = jira.estimate("ABC-2");
    await expect(story.getByTestId("estimate-state")).toContainText("Choose which field");
    await story.getByTestId("estimate-field").click();
    await page.getByLabel("Story points field").selectOption("customfield_20002");
    await story.getByTestId("estimate-use-field").click();
    await expect(story.getByTestId("estimate-state")).toContainText("Sent 2");
    expect(JSON.parse(fakeJira.sent("PUT", "/issue/10002")[0].body)).toEqual({
      fields: { customfield_20002: 2 },
    });
  });
});
