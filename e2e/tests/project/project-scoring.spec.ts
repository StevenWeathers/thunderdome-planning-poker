import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project prioritization scoring", { tag: ["@project"] }, () => {
  test("a model scores items from custom fields, ranks the backlog, and shows in the report", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `s${uniqueSuffix()}`;
    const user = await seeder.createUser(`SC ${run}`, `scoring-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Scoring Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SCR', $1, $2) RETURNING id`,
      [`Scoring ${run}`, team.id],
    );
    const projectId = rows[0].id;

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Small win", { type: "Story" });
    await items.create("Big bet", { type: "Story" });

    // the model is chosen in the project's settings, which makes the fields it reads
    await page.goto(`/projects/${projectId}/settings?settings=work-items`);
    const scoring = page.getByTestId("project-scoring");
    await scoring.getByTestId("scoring-model").selectOption("ice");
    await expect(scoring.getByTestId("scoring-hint")).toContainText("impact × confidence × ease");
    await scoring.getByTestId("scoring-save").click();
    await expect(scoring.getByTestId("scoring-remove")).toBeVisible();

    const fields = (
      await (await page.request.get(`/api/projects/${projectId}/custom-fields`)).json()
    ).data as { id: string; name: string }[];
    expect(fields.map((field) => field.name).sort()).toEqual(["Confidence", "Ease", "Impact"]);
    const byName = (name: string) => fields.find((field) => field.name === name)!.id;

    const listed = (await (await page.request.get(`/api/projects/${projectId}/items`)).json()).data;
    const all = listed.items ?? listed;
    const idOf = (title: string) => all.find((item: { title: string }) => item.title === title).id;

    // an item has no score until it has every input
    const partial = await page.request.put(
      `/api/projects/${projectId}/items/${idOf("Small win")}/custom-fields`,
      { data: { values: { [byName("Impact")]: 2, [byName("Confidence")]: 5 } } },
    );
    expect(partial.ok()).toBeTruthy();
    const noScore = (
      await (await page.request.get(`/api/projects/${projectId}/items/${idOf("Small win")}`)).json()
    ).data;
    expect(noScore.score).toBeNull();

    for (const [title, impact, confidence, ease] of [
      ["Small win", 2, 5, 4],
      ["Big bet", 9, 8, 6],
    ] as const) {
      const set = await page.request.put(
        `/api/projects/${projectId}/items/${idOf(title)}/custom-fields`,
        {
          data: {
            values: {
              [byName("Impact")]: impact,
              [byName("Confidence")]: confidence,
              [byName("Ease")]: ease,
            },
          },
        },
      );
      expect(set.ok()).toBeTruthy();
    }

    // the score shows on the item, and the list sorts and filters by it
    await items.goto(projectId);
    await expect(items.row("Big bet").getByTestId("item-score-badge")).toContainText("432");
    await expect(items.row("Small win").getByTestId("item-score-badge")).toContainText("40");
    const sorted = (
      await (
        await page.request.get(`/api/projects/${projectId}/items?sort=score&order=desc&scored=true`)
      ).json()
    ).data;
    expect((sorted.items ?? sorted).map((item: { title: string }) => item.title)).toEqual([
      "Big bet",
      "Small win",
    ]);

    // the backlog is put in the order of the scores in one action
    await page.goto(`/projects/${projectId}/backlog`);
    const ranked = page.waitForResponse(
      (response) => response.url().endsWith("/scoring/rank") && response.ok(),
    );
    await page.getByTestId("rank-by-score").click();
    await ranked;
    const order = (await (await page.request.get(`/api/projects/${projectId}/items`)).json()).data;
    expect((order.items ?? order).map((item: { title: string }) => item.title)).toEqual([
      "Big bet",
      "Small win",
    ]);

    // a field the model reads can't be deleted, and the report lists the top work
    const blocked = await page.request.delete(
      `/api/projects/${projectId}/custom-fields/${byName("Ease")}`,
    );
    expect(blocked.status()).toBe(409);
    await page.goto(`/projects/${projectId}/reports`);
    await expect(page.getByTestId("scoring-report-table")).toContainText("Big bet");
  });
});
