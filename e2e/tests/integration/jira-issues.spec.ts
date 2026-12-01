import { expect, test } from "@fixtures/integration-setup";
import type { Page } from "@playwright/test";
import { RetroPage } from "@fixtures/pages/retro-page";

/** the open dialog's issue panel */
const issuePanel = (page: Page) => page.getByTestId("issue-links");

async function fillIssueForm(page: Page) {
  const panel = issuePanel(page);
  await panel.getByTestId("issue-new").click();
  await panel.getByLabel("Project", { exact: true }).selectOption("ABC");
  return panel;
}

test.describe("Jira issues from retros and storyboards", { tag: ["@integration"] }, () => {
  test("makes an issue from a retro action item, sending only what is shown", async ({
    page,
    member,
    connection,
    fakeJira,
    testDatabase,
  }) => {
    const { pool } = testDatabase;
    const created = await page.request.post(`/api/users/${member.id}/retros`, {
      data: { retroName: "Issue retro", maxVotes: 3, brainstormVisibility: "visible" },
    });
    const retro = (await created.json()).data;
    await pool.query(
      "INSERT INTO thunderdome.retro_action (retro_id, content) VALUES ($1, 'Speed up the build')",
      [retro.id],
    );
    await pool.query("UPDATE thunderdome.retro SET phase = 'action' WHERE id = $1", [retro.id]);

    const retroPage = new RetroPage(page);
    await retroPage.goto(retro.id);
    await retroPage.openActionItemEditor();

    let panel = await fillIssueForm(page);
    // the form starts from the action item
    await expect(panel.getByLabel("Issue title")).toHaveValue("Speed up the build");
    await panel.getByLabel("Issue description").fill("It takes an hour.\n\nSee [the log]");
    await panel.getByTestId("issue-create").click();
    await expect(panel.getByRole("link", { name: "NEW-1" })).toBeVisible();

    const made = fakeJira.sent("POST", "/issue");
    expect(made).toHaveLength(1);
    expect(JSON.parse(made[0].body)).toEqual({
      fields: {
        project: { key: "ABC" },
        issuetype: { id: "3" },
        summary: "Speed up the build",
        description: "It takes an hour.\n\nSee \\[the log]",
      },
    });
    // the link is recorded for everyone in the retro
    const links = await (await page.request.get(`/api/retros/${retro.id}/issue-links`)).json();
    expect(links.data).toMatchObject([{ key: "NEW-1", url: `${fakeJira.address}/browse/NEW-1` }]);

    // a second one has to be asked for
    panel = await fillIssueForm(page);
    await expect(panel.getByTestId("issue-create")).toBeDisabled();
    await panel.getByRole("checkbox").check();

    // Jira turns it down, so nothing is recorded
    fakeJira.createStatus = 400;
    fakeJira.writeBody = '{"errors":{"components":"Component is required."}}';
    await panel.getByTestId("issue-create").click();
    await expect(panel.getByRole("alert")).toContainText("Component is required.");
    await expect(panel.getByTestId("issue-link")).toHaveCount(1);

    // Jira fails, so nobody knows if it was made: noted, and not tried again
    fakeJira.createStatus = 502;
    await panel.getByTestId("issue-create").click();
    await expect(panel.getByRole("alert")).toContainText("check there before trying again");
    await expect(panel.getByTestId("issue-dismiss")).toBeVisible();
    expect(fakeJira.sent("POST", "/issue")).toHaveLength(3);
    await panel.getByTestId("issue-dismiss").click();
    await expect(panel.getByTestId("issue-dismiss")).toHaveCount(0);
    expect(fakeJira.sent("POST", "/issue")).toHaveLength(3);
  });

  test("makes an issue from a storyboard story, as plain text", async ({
    page,
    member,
    connection,
    fakeJira,
    testDatabase,
  }) => {
    const { pool } = testDatabase;
    const created = await page.request.post(`/api/users/${member.id}/storyboards`, {
      data: { storyboardName: "Issue board" },
    });
    const board = (await created.json()).data;
    const goal = (
      await pool.query(
        "INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order) VALUES ($1, 'Goal', 'a0') RETURNING id",
        [board.id],
      )
    ).rows[0].id;
    const column = (
      await pool.query(
        "INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order) VALUES ($1, $2, 'Column', 'a0') RETURNING id",
        [board.id, goal],
      )
    ).rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, content, display_order)
      VALUES ($1, $2, $3, 'Sign in', '<p>As a person</p><ul><li>one</li><li>two</li></ul>', 'a0')`,
      [board.id, goal, column],
    );

    await page.goto(`/storyboard/${board.id}`);
    await page.getByTestId("column-story").getByTestId("story-name").click();
    const panel = await fillIssueForm(page);
    await expect(panel.getByLabel("Issue description")).toHaveValue("As a person\n\n- one\n- two");
    await panel.getByTestId("issue-create").click();
    await expect(panel.getByTestId("issue-link")).toContainText("NEW-1");

    const sent = JSON.parse(fakeJira.sent("POST", "/issue")[0].body).fields;
    expect(sent.summary).toBe("Sign in");
    expect(sent.description).toBe("As a person\n\n- one\n- two");
    expect(Object.keys(sent).sort()).toEqual(["description", "issuetype", "project", "summary"]);
  });

  test("cannot make issues with a connection that only reads", async ({
    page,
    member,
    fakeJira,
    testDatabase,
  }) => {
    const { pool } = testDatabase;
    await page.request.post(`/api/users/${member.id}/connections`, {
      data: {
        provider: "jira_data_center",
        name: "Reads",
        address: fakeJira.address,
        token: fakeJira.token,
      },
    });
    const created = await page.request.post(`/api/users/${member.id}/retros`, {
      data: { retroName: "Read only retro", maxVotes: 3, brainstormVisibility: "visible" },
    });
    const retro = (await created.json()).data;
    const action = (
      await pool.query(
        "INSERT INTO thunderdome.retro_action (retro_id, content) VALUES ($1, 'Do it') RETURNING id",
        [retro.id],
      )
    ).rows[0].id;
    await pool.query("UPDATE thunderdome.retro SET phase = 'action' WHERE id = $1", [retro.id]);

    const retroPage = new RetroPage(page);
    await retroPage.goto(retro.id);
    await retroPage.openActionItemEditor();
    await issuePanel(page).getByTestId("issue-new").click();
    await expect(page.getByText("Add a Jira connection that allows updates.")).toBeVisible();

    const refused = await page.request.post(`/api/retros/${retro.id}/actions/${action}/issues`, {
      data: {
        connectionId: (await (await page.request.get(`/api/users/${member.id}/connections`)).json())
          .data[0].id,
        containerKey: "ABC",
        issueTypeId: "3",
        title: "Do it",
        description: "",
      },
    });
    expect(refused.status()).toBe(400);
    expect((await refused.json()).error).toBe("CONNECTION_READ_ONLY");
    expect(fakeJira.sent("POST", "/issue")).toHaveLength(0);
  });
});
