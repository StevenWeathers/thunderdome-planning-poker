import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { FeedbackPortalPage, ProjectFeedbackPage } from "@fixtures/pages/project-feedback-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project feedback portal", { tag: ["@project"] }, () => {
  test("takes ideas from the public, moderates them and follows the work they are tied to", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `n${uniqueSuffix()}`;
    const slug = `acme-${run}`;
    const user = await seeder.createUser(`FB ${run}`, `feedback-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const org = await seeder.createOrganization(`Feedback Org ${run}`, user.id);
    const team = await seeder.createOrgTeam(`Feedback Team ${run}`, org.id);
    await seeder.addUserToTeam(user.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FDB', $1, $2) RETURNING id`,
      [`Feedback ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    // the portal is off until its admins turn it on, and nobody finds it before
    const outsider = await browser.newContext();
    const visitor = await outsider.newPage();
    const portal = new FeedbackPortalPage(visitor);
    await portal.goto(slug);
    await expect(visitor.getByTestId("feedback-missing")).toBeVisible();

    const admin = new ProjectFeedbackPage(page);
    await admin.goto(projectId);
    await page.getByText("Turn on the public feedback portal").click();
    await admin.slug.fill(slug);
    await page.getByTestId("feedback-portal-title").fill("Ideas for Feedback Co");
    await admin.save.click();
    await expect(admin.publicLink).toContainText(`/feedback/${slug}`);

    // anyone with the address posts an idea without signing in, which waits for a moderator
    await portal.goto(slug);
    await expect(
      visitor.getByRole("heading", { name: "Ideas for Feedback Co", level: 1 }),
    ).toBeVisible();
    await portal.title.fill("Dark mode");
    await portal.body.fill("Easier on the eyes at night");
    await portal.email.fill(`ana-${run}@example.com`);
    await portal.submit.click();
    await expect(portal.submitted).toContainText("A moderator will review");
    await expect(portal.post("Dark mode")).toHaveCount(0);

    // the moderator approves it, and it is shown with its author's vote
    await admin.goto(projectId);
    await expect(admin.post("Dark mode")).toContainText(`ana-${run}@example.com`);
    await admin.post("Dark mode").getByTestId("feedback-approve").click();
    await expect(admin.post("Dark mode")).toHaveCount(0);

    await portal.goto(slug);
    await expect(portal.post("Dark mode")).toBeVisible();
    await expect(portal.post("Dark mode").getByTestId("feedback-vote-count")).toHaveText("1");
    await expect(portal.post("Dark mode").getByTestId("feedback-vote")).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await expect(portal.post("Dark mode").getByTestId("feedback-status")).toHaveText(
      "Under review",
    );
    await expect(visitor.getByText(`ana-${run}@example.com`)).toHaveCount(0);

    // another visitor's vote counts once, and can be taken back
    const other = await browser.newContext();
    const otherVisitor = await other.newPage();
    const otherPortal = new FeedbackPortalPage(otherVisitor);
    await otherPortal.goto(slug);
    const vote = otherPortal.post("Dark mode").getByTestId("feedback-vote");
    const count = otherPortal.post("Dark mode").getByTestId("feedback-vote-count");
    await vote.click();
    await expect(count).toHaveText("2");
    await otherVisitor.reload();
    await expect(vote).toHaveAttribute("aria-pressed", "true");
    await vote.click();
    await expect(count).toHaveText("1");
    await vote.click();
    await expect(count).toHaveText("2");
    await other.close();

    // tied to a work item, the post takes on its status and the item counts the votes
    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Build dark mode");
    await admin.goto(projectId);
    await admin.page.getByTestId("feedback-tab-open").click();
    await admin.post("Dark mode").getByTestId("feedback-link-open").click();
    await page.getByTestId("feedback-link-search").fill("Build dark mode");
    await page.getByTestId("feedback-link-item").first().click();
    await expect(admin.post("Dark mode").getByTestId("feedback-linked-item")).toContainText(
      "Build dark mode",
    );
    await expect(admin.post("Dark mode").getByTestId("feedback-status")).toHaveText("Planned");

    await portal.goto(slug);
    await expect(portal.post("Dark mode").getByTestId("feedback-status")).toHaveText("Planned");

    await items.goto(projectId);
    await items.openPage("Build dark mode");
    await expect(page.getByTestId("item-feedback-votes")).toHaveText("2");
    await expect(page.getByTestId("item-feedback-requesters")).toHaveText("2");

    // closing the post stops its votes
    await admin.goto(projectId);
    await admin.page.getByTestId("feedback-tab-open").click();
    await admin.post("Dark mode").getByTestId("feedback-close").click();
    await portal.goto(slug);
    await expect(portal.post("Dark mode").getByTestId("feedback-vote")).toBeDisabled();

    // the address in an email's link stops the emails
    const token = await pool.query(
      `SELECT s.token FROM thunderdome.feedback_subscriber s
       JOIN thunderdome.feedback_post p ON p.id = s.post_id WHERE p.project_id = $1 LIMIT 1`,
      [projectId],
    );
    await visitor.goto(`/feedback/unsubscribe/${token.rows[0].token}`);
    await visitor.getByTestId("feedback-unsubscribe").click();
    await expect(visitor.getByTestId("feedback-unsubscribed")).toBeVisible();

    await outsider.close();
  });

  test("creates a work item from a post and ties the post to it in one step", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `n${uniqueSuffix()}`;
    const user = await seeder.createUser(`FBW ${run}`, `feedback-item-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const org = await seeder.createOrganization(`Feedback Item Org ${run}`, user.id);
    const team = await seeder.createOrgTeam(`Feedback Item Team ${run}`, org.id);
    await seeder.addUserToTeam(user.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FWI', $1, $2) RETURNING id`,
      [`Feedback Item ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.feedback_portal (project_id, enabled, slug) VALUES ($1, true, $2)`,
      [projectId, `acme-${run}`],
    );
    const title = `Export to CSV ${run}`;
    await pool.query(
      `INSERT INTO thunderdome.feedback_post (project_id, title, body, state, author_name, author_email)
       VALUES ($1, $2, 'Let me export reports', 'open', 'Ana', 'ana@example.com')`,
      [projectId, title],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const admin = new ProjectFeedbackPage(page);
    await admin.goto(projectId);
    await admin.page.getByTestId("feedback-tab-open").click();
    await expect(admin.post(title).getByTestId("feedback-link-open")).toHaveText(/Link/);

    // the form starts from the post, and the author's email is not copied
    await admin.post(title).getByTestId("feedback-create-item").click();
    await expect(page.locator("#itemTitle")).toHaveValue(title);
    const description = page.getByRole("textbox", { name: "Description" });
    await expect(description).toContainText("Let me export reports");
    await expect(description).toContainText("Submitted by Ana");
    await expect(description).not.toContainText("ana@example.com");
    await page.getByTestId("item-save").click();

    // the post now shows its item and no longer offers to create one
    await expect(admin.post(title).getByTestId("feedback-linked-item")).toContainText(title);
    await expect(admin.post(title).getByTestId("feedback-create-item")).toHaveCount(0);
    await expect(admin.post(title).getByTestId("feedback-link-open")).toHaveText(/Change link/);
    await expect(admin.post(title).getByTestId("feedback-status")).toHaveText("Planned");

    const linked = await pool.query(
      `SELECT COUNT(*)::int AS items, MAX(p.item_id::text) IS NOT NULL AS tied
       FROM thunderdome.project_item i, thunderdome.feedback_post p
       WHERE i.project_id = $1 AND p.project_id = $1 AND i.title = $2`,
      [projectId, title],
    );
    expect(linked.rows[0]).toEqual({ items: 1, tied: true });
  });

  test("a portal that requires sign in is read by anyone and posted to by accounts only", async ({
    page,
    request,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `n${uniqueSuffix()}`;
    const slug = `signin-${run}`;
    const user = await seeder.createUser(
      `FB Login ${run}`,
      `feedback-login-${run}@thunderdome.dev`,
      "REGISTERED",
      true,
    );
    const org = await seeder.createOrganization(`Feedback Login Org ${run}`, user.id);
    const team = await seeder.createOrgTeam(`Feedback Login Team ${run}`, org.id);
    await seeder.addUserToTeam(user.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FLG', $1, $2) RETURNING id`,
      [`Feedback Login ${run}`, team.id],
    );
    const projectId = rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.feedback_portal (project_id, enabled, slug, title, moderate, require_login)
       VALUES ($1, true, $2, 'Members only ideas', false, true)`,
      [projectId, slug],
    );
    await pool.query(
      `INSERT INTO thunderdome.feedback_post (project_id, title, state, author_name)
       VALUES ($1, 'Keyboard shortcuts', 'open', 'Ana')`,
      [projectId],
    );

    // the API refuses a post and a vote without a session, whatever the page shows
    const refused = await request.post(`/api/shared/feedback/${slug}/posts`, {
      data: { title: "Sneaky", voterId: "browser-id-0001" },
    });
    expect(refused.status()).toBe(401);

    // a signed out visitor reads the portal and is asked to sign in instead of posting or voting
    const portal = new FeedbackPortalPage(page);
    await portal.goto(slug);
    await expect(portal.post("Keyboard shortcuts")).toBeVisible();
    await expect(page.getByTestId("feedback-sign-in")).toBeVisible();
    await expect(portal.title).toHaveCount(0);
    await expect(page.getByTestId("feedback-vote-sign-in")).toBeVisible();

    // signing in brings them back to the portal, with their details filled in
    await page.getByTestId("feedback-sign-in-link").click();
    const login = new LoginPage(page);
    await login.login(user.email, password);
    await expect(page).toHaveURL(new RegExp(`/feedback/${slug}$`));
    await expect(page.getByTestId("feedback-posting-as")).toBeVisible();
    await expect(page.getByLabel("Your name")).toHaveValue(user.name);
    await expect(portal.email).toHaveValue(user.email);

    await portal.title.fill("Dark mode");
    await portal.submit.click();
    await expect(portal.submitted).toBeVisible();
    await expect(portal.post("Dark mode")).toBeVisible();

    const { rows: posts } = await pool.query(
      `SELECT author_user_id, author_name FROM thunderdome.feedback_post WHERE project_id = $1 AND title = 'Dark mode'`,
      [projectId],
    );
    expect(posts[0].author_user_id).toBe(user.id);
    expect(posts[0].author_name).toBe(user.name);

    // and they can vote for what others asked for
    const vote = portal.post("Keyboard shortcuts").getByTestId("feedback-vote");
    await vote.click();
    await expect(portal.post("Keyboard shortcuts").getByTestId("feedback-vote-count")).toHaveText(
      "1",
    );
  });

  test("a person posts straight away and the checks against bots never get in their way", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `n${uniqueSuffix()}`;
    const slug = `quick-${run}`;
    const user = await seeder.createUser(`FB ${run}`, `feedback-quick-${run}@thunderdome.dev`);
    const org = await seeder.createOrganization(`Quick Org ${run}`, user.id);
    const team = await seeder.createOrgTeam(`Quick Team ${run}`, org.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('QCK', $1, $2) RETURNING id`,
      [`Quick ${run}`, team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.feedback_portal (project_id, enabled, slug, title, moderate)
       VALUES ($1, true, $2, 'Quick ideas', false)`,
      [rows[0].id, slug],
    );

    const portal = new FeedbackPortalPage(page);
    await portal.goto(slug);
    await expect(page.getByRole("heading", { name: "Quick ideas", level: 1 })).toBeVisible();

    // the field only programs fill in is out of reach of the keyboard and of screen readers
    await expect(page.getByRole("textbox", { name: "Website" })).toHaveCount(0);
    await portal.title.focus();
    for (let i = 0; i < 12; i++) {
      await page.keyboard.press("Tab");
      await expect(page.locator("#feedback-website")).not.toBeFocused();
    }

    // sent the moment it is written, which the form holds back unseen until it is believable
    await portal.title.fill("Keyboard shortcuts");
    await portal.submit.click();
    await expect(portal.submitted).toBeVisible();
    await expect(portal.post("Keyboard shortcuts")).toBeVisible();
  });
});
