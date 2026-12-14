import { createHmac } from "node:crypto";
import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project work item code links", { tag: ["@project"] }, () => {
  test("a code host's webhook links its commits and pull requests to the work items they name", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${uniqueSuffix()}`;
    const user = await seeder.createUser(`CL ${run}`, `codelink-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Code Link Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CLK', $1, $2) RETURNING id`,
      [`Code links ${run}`, team.id],
    );
    const projectId: string = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Has code");

    // the secret is only shown when it is made
    await page.goto(`/projects/${projectId}/settings?settings=integrations`);
    await page.getByTestId("code-webhook-create").click();
    const secret = await page.getByTestId("code-webhook-secret").inputValue();
    expect(secret).toHaveLength(64);
    const address = await page.getByTestId("code-webhook-address").inputValue();
    expect(address).toContain(`/api/projects/${projectId}/webhooks/code`);
    const hook = `/api/projects/${projectId}/webhooks/code`;

    // a host that can't sign is refused without the secret
    const push = {
      ref: "refs/heads/feature/clk-1-votes",
      repository: { full_name: "org/repo" },
      commits: [
        {
          id: "abcdef1234567890",
          message: "CLK-1 Count the votes\n\nmore",
          url: "https://github.com/org/repo/commit/abcdef1234567890",
          author: { name: "Ann", username: "ann" },
        },
      ],
    };
    const body = JSON.stringify(push);
    const refused = await page.request.post(hook, {
      data: body,
      headers: { "Content-Type": "application/json", "X-GitHub-Event": "push" },
    });
    expect(refused.status()).toBe(401);

    // GitHub signs the body with the secret
    const signature = "sha256=" + createHmac("sha256", secret).update(body).digest("hex");
    const pushed = await page.request.post(hook, {
      data: body,
      headers: {
        "Content-Type": "application/json",
        "X-GitHub-Event": "push",
        "X-Hub-Signature-256": signature,
      },
    });
    expect(pushed.status()).toBe(200);
    expect((await pushed.json()).data.linked).toEqual(["CLK-1"]);

    // GitLab sends the secret as it is, and a pull request is updated as it changes
    const merge = (state: string) =>
      JSON.stringify({
        user: { username: "cy" },
        project: { path_with_namespace: "g/p" },
        object_attributes: {
          iid: 4,
          url: "https://gitlab.example.com/g/p/-/merge_requests/4",
          title: "Votes",
          description: "Closes clk-1",
          state,
          source_branch: "votes",
        },
      });
    for (const state of ["opened", "merged"]) {
      const res = await page.request.post(hook, {
        data: merge(state),
        headers: {
          "Content-Type": "application/json",
          "X-Gitlab-Event": "Merge Request Hook",
          "X-Gitlab-Token": secret,
        },
      });
      expect(res.status()).toBe(200);
    }

    // a key of another project links nothing
    const other = await page.request.post(`${hook}?token=${secret}`, {
      data: {
        kind: "commit",
        reference: "f00",
        url: "https://h.example/f00",
        title: "ABC-1 other",
      },
    });
    expect((await other.json()).data.linked).toEqual([]);

    await items.goto(projectId);
    await items.openPage("Has code");
    const section = page.getByTestId("item-code-links");
    const links = section.getByTestId("item-code-link");
    await expect(links).toHaveCount(2);
    await expect(links.getByRole("link", { name: "Votes", exact: true })).toHaveAttribute(
      "href",
      "https://gitlab.example.com/g/p/-/merge_requests/4",
    );
    await expect(section.getByTestId("item-code-link-status")).toHaveText("Merged");
    await expect(links.filter({ hasText: "abcdef1" })).toContainText("CLK-1 Count the votes");

    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByText("Linked commit or pull request: Votes")).toBeVisible();

    // a new secret stops the old one
    await page.goto(`/projects/${projectId}/settings?settings=integrations`);
    await page.getByTestId("code-webhook-rotate").click();
    await expect(page.getByTestId("code-webhook-secret")).not.toHaveValue(secret);
    const stale = await page.request.post(`${hook}?token=${secret}`, { data: push });
    expect(stale.status()).toBe(401);

    // removing it stops every secret
    const fresh = await page.getByTestId("code-webhook-secret").inputValue();
    await page.getByTestId("code-webhook-remove").click();
    await page.getByRole("button", { name: "Remove webhook" }).last().click();
    await expect(page.getByTestId("code-webhook-create")).toBeVisible();
    const gone = await page.request.post(`${hook}?token=${fresh}`, { data: push });
    expect(gone.status()).toBe(401);
  });

  test("a pull request moves the work items it names by the project's rules", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${uniqueSuffix()}`;
    const user = await seeder.createUser(`CR ${run}`, `coderule-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Code Rule Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CRL', $1, $2) RETURNING id`,
      [`Code rules ${run}`, team.id],
    );
    const projectId: string = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Finish me", { status: "To do" });
    await items.create("Only mentioned", { status: "To do" });

    await page.goto(`/projects/${projectId}/settings?settings=integrations`);
    await page.getByTestId("code-webhook-create").click();
    const secret = await page.getByTestId("code-webhook-secret").inputValue();
    // choosing saves at once, so wait for the save: the select already shows the choice before it is kept
    const chooseRule = async (rule: string, status: string) => {
      const saved = page.waitForResponse(
        (res) =>
          res.url().includes("/code-webhook/status-rules") && res.request().method() === "PUT",
      );
      await page.getByTestId(`code-rule-${rule}`).selectOption({ label: status });
      expect((await saved).ok()).toBeTruthy();
    };
    await chooseRule("opened", "In progress");
    await chooseRule("merged", "Done");

    // the rules are kept
    await page.reload();
    await expect(page.getByTestId("code-rule-opened")).not.toHaveValue("");

    const hook = `/api/projects/${projectId}/webhooks/code?token=${secret}`;
    const pull = (state: string, draft = false) => ({
      kind: "pullRequest",
      repository: "org/repo",
      reference: "5",
      url: "https://h.example/org/repo/pull/5",
      title: "Votes",
      text: "Fixes CRL-1, see CRL-2",
      status: state,
      draft,
    });
    const send = async (data: object) =>
      (await (await page.request.post(hook, { data })).json()).data;

    // a draft waits, then opening it for review moves the work
    expect((await send(pull("open", true))).moved).toEqual([]);
    expect((await send(pull("open"))).moved).toEqual(["CRL-1", "CRL-2"]);

    // merging finishes only the work it says it fixes
    const merged = await send(pull("merged"));
    expect(merged.moved).toEqual(["CRL-1"]);
    expect(merged.skipped).toEqual([]);

    await items.goto(projectId);
    await expect(items.row("Finish me")).toContainText("Done");
    await expect(items.row("Only mentioned")).toContainText("In progress");

    await items.openPage("Finish me");
    await page.getByTestId("item-history-toggle").click();
    await expect(page.getByTestId("history-change").first()).toContainText("Code host");
  });
});
