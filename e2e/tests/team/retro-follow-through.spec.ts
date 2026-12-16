import { expect, test } from "@fixtures/integration-setup";
import { RetroPage } from "@fixtures/pages/retro-page";
import { TeamPage } from "@fixtures/pages/team-page";

test.describe("Retro action follow through", { tag: ["@team", "@retro"] }, () => {
  test("a team sees what became of the actions of its retros", async ({
    page,
    member,
    testDatabase,
  }) => {
    const { pool } = testDatabase;
    const teamResponse = await page.request.post(`/api/users/${member.id}/teams`, {
      data: { name: "e2e follow through" },
    });
    const team = (await teamResponse.json()).data;
    const createTeamRetro = async (retroName: string) => {
      const res = await page.request.post(`/api/teams/${team.id}/users/${member.id}/retros`, {
        data: { retroName, brainstormVisibility: "visible", maxVotes: 3 },
      });
      expect(res.ok()).toBeTruthy();

      return (await res.json()).data;
    };
    const earlier = await createTeamRetro("e2e earlier retro");
    const current = await createTeamRetro("e2e current retro");
    await pool.query(
      "UPDATE thunderdome.retro SET phase = 'completed', created_date = NOW() - INTERVAL '14 days' WHERE id = $1",
      [earlier.id],
    );
    const action = (content: string, completed: boolean, due: string | null) =>
      pool
        .query(
          `INSERT INTO thunderdome.retro_action (retro_id, content, completed, due_date, created_date)
           VALUES ($1, $2, $3, $4, NOW() - INTERVAL '14 days') RETURNING id`,
          [earlier.id, content, completed, due],
        )
        .then((result) => result.rows[0].id);
    await action("ship the runbook", true, null);
    await action("trim the build", true, null);
    const overdue = await action("fix flaky tests", false, "2020-01-01");
    await action("write the postmortem", false, null);
    await pool.query(
      "INSERT INTO thunderdome.retro_action_assignee (action_id, user_id) VALUES ($1, $2)",
      [overdue, member.id],
    );

    // the facilitator of the next retro is told what is open before it starts
    const next = new RetroPage(page);
    await next.goto(current.id);
    await expect(page.getByTestId("follow-through-start-open")).toContainText(
      "2 open from earlier retros",
    );
    await expect(page.getByTestId("follow-through-start-overdue")).toContainText("1 overdue");

    // and the team page reports on it
    const teamPage = new TeamPage(page);
    await teamPage.goto(team.id);
    const report = page.getByTestId("retro-follow-through");
    await expect(report.getByTestId("follow-through-created")).toContainText("4");
    await expect(report.getByTestId("follow-through-completed")).toContainText("2 (50%)");
    await expect(report.getByTestId("follow-through-open")).toContainText("2");
    await expect(report.getByTestId("follow-through-carried")).toContainText("2");
    await expect(report.getByTestId("follow-through-overdue")).toContainText("1");
    await expect(report.getByTestId("follow-through-retro")).toContainText("50%");

    const open = report.getByTestId("follow-through-action");
    await expect(open).toHaveCount(2);
    await expect(open.first()).toContainText("fix flaky tests");
    await expect(open.first().getByTestId("follow-through-due")).toContainText("Overdue");
    await expect(open.first().getByTestId("follow-through-age")).toContainText("14 days");

    // narrowed to one person
    await report.getByTestId("follow-through-assignee").selectOption(member.id);
    await expect(open).toHaveCount(1);
    await expect(open).toContainText("fix flaky tests");
  });
});
