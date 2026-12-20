import { expect, test } from "@fixtures/user-sessions";
import { ReviewCyclesPage } from "@fixtures/pages/review-cycles-page";
import { setupDB } from "@fixtures/db/setup";

test.describe("Review cycles", { tag: ["@organization", "@registered"] }, () => {
  test("an organization runs a cycle along its reporting lines and its people see who can read it", async ({
    registeredPage,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E CYCLE ORG ${Date.now()}`],
    );
    const join = (userId: string, role: string) =>
      pool.query(
        `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
        [orgId, userId, role],
      );
    await join(registeredPage.user.id, "ADMIN");
    const reportId = await insert(
      `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`,
      ["E2E Cycle Report"],
    );
    await join(reportId, "MEMBER");
    const roleId = await insert(
      `INSERT INTO thunderdome.organization_role (organization_id, name, can_write_reviews)
        VALUES ($1, 'E2E Lead', TRUE) RETURNING id`,
      [orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_reporting_link
        (organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
        VALUES ($1, $2, $3, $4, 'E2E Lead', 'reporting', TRUE)`,
      [orgId, reportId, registeredPage.user.id, roleId],
    );
    await pool.end();

    const page = registeredPage.page;
    const cycles = new ReviewCyclesPage(page);
    await cycles.goto(`/organization/${orgId}`);
    await cycles.create("E2E Q1", "sbi", { Self: "2027-04-09", "Reporting line": "2027-04-16" });

    await expect(cycles.subjects).toHaveCount(2);
    await expect(cycles.subjects.filter({ hasText: "E2E Cycle Report" })).toContainText(
      `Reporting line: ${registeredPage.user.name}`,
    );

    await cycles.addHRReviewer("E2E Cycle Report");
    await expect(
      page.getByRole("button", { name: "Remove HR reviewer E2E Cycle Report" }),
    ).toBeVisible();

    await page.getByRole("button", { name: /^Remove Self review of E2E Cycle Report/ }).click();
    await expect(page.getByText("Self: E2E Cycle Report reviews E2E Cycle Report")).toBeVisible();

    await page.getByRole("button", { name: "Back to cycles" }).click();
    await expect(cycles.cycles.filter({ hasText: "E2E Q1" })).toContainText(
      "0 of 2 reviews submitted",
    );

    await page.goto("/my-work");
    const mine = page.getByRole("region", { name: "My reviews" });
    await expect(mine).toContainText("HR reviewers who can read what is written: E2E Cycle Report");
    await mine.getByRole("link", { name: "Reporting line: E2E Cycle Report" }).click();

    const answers = cycles.answers();
    await expect(answers).toHaveCount(3);
    await answers.first().fill("Led the release");
    await cycles.saveDraft();
    await page.reload();
    await expect(answers.first()).toContainText("Led the release");
    for (const answer of await answers.all()) {
      await answer.fill("Led the release");
    }
    await cycles.submitReview();
    await expect(page.getByText("Submitted. It can no longer be changed.")).toBeVisible();

    await cycles.goto(`/organization/${orgId}`);
    await expect(cycles.cycles.filter({ hasText: "E2E Q1" })).toContainText(
      "1 of 2 reviews submitted",
    );
  });

  test("results are released, shared by the lead and acknowledged", async ({ registeredPage }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E RESULTS ORG ${Date.now()}`],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [orgId, registeredPage.user.id],
    );
    await pool.end();

    const page = registeredPage.page;
    const cycles = new ReviewCyclesPage(page);
    await cycles.goto(`/organization/${orgId}`);
    await cycles.create("E2E Results", "sbi", { Self: "2027-04-09" });
    await page.getByRole("button", { name: "Back to cycles" }).click();

    await page.goto("/my-work");
    await page
      .getByTestId("my-review-cycle")
      .filter({ hasText: "E2E Results" })
      .getByRole("link", { name: `Self: ${registeredPage.user.name}` })
      .click();
    await expect(cycles.answers()).toHaveCount(3);
    for (const answer of await cycles.answers().all()) {
      await answer.fill("Led the release");
    }
    await cycles.submitReview();
    await expect(page.getByText("Submitted. It can no longer be changed.")).toBeVisible();

    // no one leads them, so releasing gives them their results
    await cycles.goto(`/organization/${orgId}`);
    await page.getByRole("button", { name: "Open E2E Results" }).click();
    await page.getByRole("button", { name: "Release results" }).click();
    await page.getByRole("button", { name: "Release now" }).click();
    await expect(page.getByTestId("review-sharing")).toContainText("Shared");

    await page.goto("/review-results");
    await page
      .getByTestId("review-result-cycle")
      .filter({ hasText: "E2E Results" })
      .getByRole("link", { name: "Your results" })
      .click();
    await expect(page.getByTestId("review-result").first()).toContainText("Led the release");
    await page.getByRole("button", { name: "Acknowledge" }).click();
    await expect(page.getByText(/Acknowledged on/)).toBeVisible();

    // a copy to keep
    await page.goto("/review-results");
    const download = page.waitForEvent("download");
    await page.getByTestId("review-export").click();
    const file = await (await download).createReadStream();
    let csv = "";
    for await (const chunk of file) csv += chunk;
    expect(csv).toContain("Led the release");
  });

  test("an HR reviewer sees how ratings spread, and no group under three", async ({
    registeredPage,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E RATINGS ORG ${Date.now()}`],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
      [orgId, registeredPage.user.id],
    );
    const question = "8a4c1e2b-5f6d-4c3a-9b1e-2d7f8a9c0b1e";
    const content = {
      name: "Ratings",
      reviewTypes: ["self", "reporting"],
      ratingScale: ["Below", "Meets", "Above"],
      questions: [
        {
          id: question,
          heading: "Delivery",
          answerType: "rating",
          reviewTypes: ["self", "reporting"],
        },
      ],
    };
    const cycleId = await insert(
      `INSERT INTO thunderdome.review_cycle (organization_id, scope, name, period_kind, start_date, end_date, due_dates, content)
        VALUES ($1, 'organization', 'E2E Ratings', 'custom', '2027-01-01', '2027-03-31', '{"self":"2027-04-09"}', $2) RETURNING id`,
      [orgId, JSON.stringify(content)],
    );
    await pool.query(
      `INSERT INTO thunderdome.review_cycle_hr_reviewer (cycle_id, user_id) VALUES ($1, $2)`,
      [cycleId, registeredPage.user.id],
    );
    for (const rating of [1, 2, 2]) {
      const person = await insert(
        `INSERT INTO thunderdome.users (name, type) VALUES ('Rated', 'REGISTERED') RETURNING id`,
        [],
      );
      await pool.query(
        `INSERT INTO thunderdome.review_pairing (cycle_id, review_type, reviewer_id, subject_id, answers, submitted_date)
          VALUES ($1, 'self', $2, $2, $3, NOW())`,
        [cycleId, person, JSON.stringify({ [question]: { rating } })],
      );
    }
    await pool.end();

    const page = registeredPage.page;
    await page.goto("/review-results");
    await page
      .getByTestId("review-result-cycle")
      .filter({ hasText: "E2E Ratings" })
      .getByTestId("review-ratings")
      .click();
    await expect(page.getByTestId("review-rating-group").first()).toContainText("3 people rated");
    await expect(page.getByTestId("review-rating-group").nth(1)).toContainText(
      "Fewer than 3 people",
    );
  });

  test("a project's members review each other", async ({ registeredPage }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E PROJECT REVIEW ORG ${Date.now()}`],
    );
    await pool.query(
      `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [orgId, registeredPage.user.id],
    );
    const projectId = await insert(
      `INSERT INTO thunderdome.project (project_key, name, organization_id) VALUES ($1, 'E2E Release', $2) RETURNING id`,
      [`R${Date.now() % 100000000}`, orgId],
    );
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
      [projectId, registeredPage.user.id],
    );
    await pool.end();

    const page = registeredPage.page;
    await page.goto(`/projects/${projectId}/peer-reviews`);
    await page.getByRole("button", { name: "New peer review" }).click();
    await page.getByLabel("Cycle name").fill("E2E Retrospective review");
    await page.getByLabel("Template").selectOption("starter:sbi");
    await page.getByLabel("Due date").fill("2027-02-01");
    await page.getByRole("button", { name: "Set up cycle" }).click();
    await expect(page.getByTestId("review-subject")).toHaveCount(1);
    await page.getByRole("button", { name: "Release results" }).click();
    await page.getByRole("button", { name: "Release now" }).click();
    await expect(page.getByTestId("review-sharing")).toContainText("Shared");

    await page.goto("/review-results");
    await expect(
      page.getByTestId("review-result-cycle").filter({ hasText: "E2E Retrospective review" }),
    ).toContainText("Your results");
  });

  test("a person names a peer, their lead approves, and the peer gets the review", async ({
    registeredPage,
  }) => {
    const pool = setupDB();
    const insert = async (sql: string, values: string[]) =>
      (await pool.query(sql, values)).rows[0]?.id as string;
    const orgId = await insert(
      `INSERT INTO thunderdome.organization (name) VALUES ($1) RETURNING id`,
      [`E2E PEER ORG ${Date.now()}`],
    );
    const join = (userId: string, role: string) =>
      pool.query(
        `INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, $3)`,
        [orgId, userId, role],
      );
    await join(registeredPage.user.id, "ADMIN");
    const peerId = await insert(
      `INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`,
      ["E2E Peer"],
    );
    await join(peerId, "MEMBER");
    await pool.end();

    const page = registeredPage.page;
    const cycles = new ReviewCyclesPage(page);
    await cycles.goto(`/organization/${orgId}`);
    await cycles.create("E2E Peers", "sbi", { Peer: "2027-04-09" });
    await expect(page.getByText("No reviews yet.")).toBeVisible();

    // no one leads them, so there is no one to ask
    await page.goto("/my-work");
    await page.getByRole("link", { name: "Peer reviewers for E2E Peers" }).click();
    await cycles.namePeer("E2E Peer");
    await expect(page.getByTestId("named-peer")).toContainText("Approved");

    await cycles.goto(`/organization/${orgId}`);
    await page.getByRole("button", { name: "Open E2E Peers" }).click();
    await expect(cycles.subjects).toContainText("Peer: E2E Peer");
  });
});
