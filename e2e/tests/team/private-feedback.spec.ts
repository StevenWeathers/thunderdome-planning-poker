import { expect, test } from "@fixtures/user-sessions";
import { PrivateFeedbackPage } from "@fixtures/pages/private-feedback-page";
import { setupDB } from "@fixtures/db/setup";
import { ThunderdomeSeeder } from "@fixtures/db/seeder";

test.describe("Private feedback", { tag: ["@team", "@registered"] }, () => {
  test("feedback is asked for, given, and can't be withdrawn once opened", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const team = await registeredPage.createTeam("E2E FEEDBACK TEAM");
    const pool = setupDB();
    await new ThunderdomeSeeder(pool).addUserToTeam(verifiedPage.user.id, team.id);
    await pool.end();

    const about = `How was my demo ${team.id}`;
    const answer = `Clear and short ${team.id}`;
    const asker = new PrivateFeedbackPage(registeredPage.page);
    await asker.goto();
    await asker.ask(verifiedPage.user.id, about);
    await expect(asker.form.locator("textarea")).toHaveValue("");

    const giver = new PrivateFeedbackPage(verifiedPage.page);
    await giver.goto("?tab=requests");
    const request = giver.requests.filter({ hasText: about });
    await request.getByRole("button", { name: "Write feedback" }).click();
    await giver.send(answer);
    await expect(request).toHaveCount(0);
    await giver.show("Sent");
    const sent = giver.entries.filter({ hasText: answer });
    await expect(sent.getByTestId("private-feedback-withdraw")).toBeVisible();

    await asker.goto();
    const received = asker.entries.filter({ hasText: about });
    await expect(received).not.toContainText(answer);
    await received.getByTestId("private-feedback-open").click();
    await expect(received).toContainText(answer);

    await giver.goto();
    await giver.show("Sent");
    await expect(sent).toContainText("Read");
    await expect(sent.getByTestId("private-feedback-withdraw")).toHaveCount(0);
  });

  test("a lead asks about a report, and gets feedback shared along the reporting line", async ({
    registeredPage: lead,
    verifiedPage: report,
    adminPage: peer,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E FEEDBACK ORG ${Date.now()}`],
    );
    for (const person of [lead, report, peer]) {
      await pool.query(
        `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
        [orgId, person.user.id],
      );
    }
    const roleId = await insert(
      `INSERT INTO thunderdome.organization_role (organization_id, name, can_request_feedback)
      VALUES ($1, 'Manager', TRUE) RETURNING id`,
      [orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_reporting_link
      (organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
      VALUES ($1, $2, $3, $4, 'Manager', 'reporting', TRUE)`,
      [orgId, report.user.id, lead.user.id, roleId],
    );
    await pool.end();

    const about = `How are the handovers ${orgId}`;
    const answer = `Thorough and early ${orgId}`;
    const praise = `You ran that incident well ${orgId}`;

    const asker = new PrivateFeedbackPage(lead.page);
    await asker.goto();
    await asker.form.getByRole("button", { name: "Ask for feedback" }).click();
    await asker.form
      .getByLabel("About", { exact: true })
      .selectOption(`${orgId}:${report.user.id}`);
    await asker.form.getByLabel("Ask", { exact: true }).selectOption(peer.user.id);
    await asker.form.locator("textarea").fill(about);
    await asker.form.getByTestId("private-feedback-submit").click();
    await expect(asker.form.locator("textarea")).toHaveValue("");

    const giver = new PrivateFeedbackPage(peer.page);
    await giver.goto("?tab=requests");
    await giver.requests
      .filter({ hasText: about })
      .getByRole("button", { name: "Write feedback" })
      .click();
    await giver.send(answer);
    await expect(giver.requests.filter({ hasText: about })).toHaveCount(0);

    // and then, unasked, to the report, shared with their lead
    await giver.form.locator("select").selectOption(report.user.id);
    await giver.form.getByTestId("private-feedback-share").check();
    await giver.send(praise);

    await asker.goto("?tab=shared");
    const shared = asker.entries.filter({ hasText: report.user.name });
    await shared.first().getByTestId("private-feedback-open").click();
    await expect(shared.filter({ hasText: praise })).toBeVisible();

    const subject = new PrivateFeedbackPage(report.page);
    await subject.goto();
    const received = subject.entries.filter({ hasText: lead.user.name });
    await expect(received.first()).toContainText("Shared with");
    await expect(subject.entries.filter({ hasText: answer })).toHaveCount(0);
  });
});
