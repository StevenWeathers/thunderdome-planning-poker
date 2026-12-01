import { expect, test } from "@fixtures/integration-setup";
import { PokerIntegrationPage } from "@fixtures/pages/poker-integration-page";

const pokerGame = (name: string) => ({
  name,
  pointValuesAllowed: ["1", "2", "3", "5", "8"],
  pointAverageRounding: "ceil",
  plans: [],
  autoFinishVoting: false,
});

test.describe("Searching Jira from Poker Planning", { tag: ["@integration", "@poker"] }, () => {
  test.beforeEach(async ({ page, member }) => {
    const created = await page.request.post(`/api/users/${member.id}/battles`, {
      data: pokerGame("Searches"),
    });
    await page.goto(`/game/${(await created.json()).data.id}`);
  });

  /** the query Jira was last asked to search for */
  const lastQuery = (fakeJira: { sent: (m: string, p: string) => { query: URLSearchParams }[] }) =>
    fakeJira.sent("GET", "/search").at(-1)?.query.get("jql");

  test("guides the search with a project and filters, and shows the query it makes", async ({
    page,
    connection,
    fakeJira,
  }) => {
    const jira = new PokerIntegrationPage(page);
    await jira.open(connection.id);

    // nothing to search for until a project, words or issues are given
    await expect(jira.jql).toContainText("Choose a project");
    await expect(jira.searchBtn).toBeDisabled();

    await jira.projectSelect.selectOption("ABC");
    await page.getByLabel("Bug").check();
    await page.getByLabel("Assignee").selectOption("me");
    await page.getByLabel("Status", { exact: true }).selectOption("inprogress");
    const expected =
      'project = "ABC" AND issuetype in ("Bug") AND statusCategory = "In Progress" AND assignee = currentUser() ORDER BY created DESC';
    await expect(jira.jql).toHaveText(expected);
    // sub-tasks can be chosen too
    await expect(page.getByLabel("Sub-task")).toBeVisible();

    await jira.searchBtn.click();

    await expect(page.getByTestId("jira-issue")).toHaveCount(3);
    expect(lastQuery(fakeJira)).toBe(expected);
    // each result says what it is
    await expect(page.getByTestId("jira-issue").first()).toContainText("Bug · High");
  });

  test("imports exactly the issues whose keys or links are pasted", async ({
    page,
    connection,
    fakeJira,
  }) => {
    const jira = new PokerIntegrationPage(page);
    await jira.open(connection.id);

    await jira.textField.fill(`${fakeJira.address}/browse/ABC-2, abc-1`);

    await expect(jira.jql).toHaveText("key in (ABC-2, ABC-1) ORDER BY key ASC");
    await jira.searchBtn.click();
    await expect(page.getByTestId("jira-issue")).toHaveCount(2);
    expect(lastQuery(fakeJira)).toBe("key in (ABC-2, ABC-1) ORDER BY key ASC");
    await page.getByTestId("jira-import-all").click();
    await page.getByText("All stories have been imported!").waitFor();
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("plan-name")).toHaveText([
      "Fix the login page",
      "Speed up search",
    ]);
  });

  test("lets the query be written when the choices aren't enough", async ({
    page,
    connection,
    fakeJira,
  }) => {
    const jira = new PokerIntegrationPage(page);
    await jira.open(connection.id);
    await jira.textField.fill("login");

    await page.getByTestId("jira-edit-jql").click();
    const field = page.getByLabel("Jira query (JQL)");
    await expect(field).toHaveValue(
      'statusCategory != Done AND text ~ "login" ORDER BY created DESC',
    );
    await field.fill("assignee = currentUser() ORDER BY rank");
    await jira.searchBtn.click();

    await expect(page.getByTestId("jira-issue")).toHaveCount(3);
    expect(lastQuery(fakeJira)).toBe("assignee = currentUser() ORDER BY rank");
  });

  test("starts with the project last used", async ({ page, connection }) => {
    const jira = new PokerIntegrationPage(page);
    await jira.open(connection.id);
    await jira.projectSelect.selectOption("ABC");
    await page.keyboard.press("Escape");

    await jira.open(connection.id);

    await expect(jira.projectSelect).toHaveValue("ABC");
    await expect(jira.jql).toContainText('project = "ABC"');
  });
});
