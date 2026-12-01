import { expect, test } from "@fixtures/integration-setup";
import { tinyPng } from "@fixtures/fake-jira";
import { PokerIntegrationPage } from "@fixtures/pages/poker-integration-page";
import { LoginPage } from "@fixtures/pages/login-page";

const pokerGame = (name: string, extra = {}) => ({
  name,
  pointValuesAllowed: ["1", "2", "3", "5", "8"],
  pointAverageRounding: "ceil",
  plans: [],
  autoFinishVoting: false,
  ...extra,
});

test.describe(
  "Images of Jira descriptions in Poker Planning",
  { tag: ["@integration", "@poker"] },
  () => {
    test("copies them when asked, so that players see them", async ({
      page,
      member,
      connection,
      fakeJira,
    }) => {
      const created = await page.request.post(`/api/users/${member.id}/battles`, {
        data: pokerGame("Pictures"),
      });
      const game = (await created.json()).data;
      await page.goto(`/game/${game.id}`);
      const jira = new PokerIntegrationPage(page);

      await jira.importAll(connection.id, true);

      const stories = async () =>
        (await (await page.request.get(`/api/battles/${game.id}`)).json()).data.plans as {
          referenceId: string;
          description: string;
        }[];
      const imagePath = `/api/battles/${game.id}/images/`;
      // the stories are there at once, and the images follow in the background
      await expect
        .poll(
          async () => (await stories()).filter((s) => s.description.includes(imagePath)).length,
          {
            timeout: 20000,
          },
        )
        .toBe(2);

      const [first, , third] = await stories();
      expect(first.referenceId).toBe("ABC-1");
      expect(first.description).toMatch(
        new RegExp(`<img src="${imagePath}[0-9a-f-]{36}" alt="shot.png"/?>`),
      );
      expect(first.description).not.toContain("shot.png</a>");

      // a thumbnail in a link shows the larger picture, still linking to it in Jira
      expect(third.description).toMatch(
        new RegExp(
          `<a href="${fakeJira.address}/rest/api/2/attachment/content/2"[^>]*><img src="${imagePath}[0-9a-f-]{36}" alt="mock-up"/?></a>`,
        ),
      );
      // another site's image and a file that isn't one stay links
      expect(third.description).toContain('href="https://example.org/remote.png"');
      expect(third.description).toContain(
        `href="${fakeJira.address}/secure/attachment/9/notes.txt"`,
      );
      expect(third.description.match(/<img/g)).toHaveLength(1);

      // players are served them, as the picture they are
      const src = /<img src="([^"]+)"/.exec(first.description)![1];
      const served = await page.request.get(src);
      expect(served.status()).toBe(200);
      expect(served.headers()["content-type"]).toBe("image/png");
      expect(served.headers()["x-content-type-options"]).toBe("nosniff");
      expect(Buffer.from(await served.body()).equals(tinyPng)).toBe(true);

      // Jira was asked with the person's token, for the larger one first, and the thumbnail wasn't needed
      for (const path of [
        "/secure/attachment/1/shot.png",
        "/rest/api/2/attachment/content/2",
        "/secure/media/2.png",
      ]) {
        const asked = fakeJira.requests.filter((r) => r.path === path);
        expect(asked.length, path).toBeGreaterThan(0);
        expect(asked.every((r) => r.authorization === `Bearer ${fakeJira.token}`)).toBe(true);
      }
      expect(fakeJira.requests.some((r) => r.path.includes("/thumbnail/"))).toBe(false);
      // and a story opened in the game shows it, loaded from there
      await page.getByTestId("plan-view").first().click();
      await expect(page.locator(`img[src^="${imagePath}"]`).first()).toHaveJSProperty(
        "naturalWidth",
        1,
      );
    });

    test("copies nothing unless asked to", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const created = await page.request.post(`/api/users/${member.id}/battles`, {
        data: pokerGame("No pictures"),
      });
      const game = (await created.json()).data;
      await page.goto(`/game/${game.id}`);

      await new PokerIntegrationPage(page).importAll(connection.id);

      await expect(page.getByTestId("plan-name")).toHaveCount(3);
      const { rows } = await testDatabase.pool.query(
        `SELECT COUNT(*) FROM thunderdome.integration_job j
        JOIN thunderdome.poker_story s ON s.id = j.poker_story_id
        WHERE s.poker_id = $1 AND j.kind = 'poker_story_images'`,
        [game.id],
      );
      expect(rows[0].count).toBe("0");
      expect(fakeJira.requests.some((r) => r.path.startsWith("/secure/"))).toBe(false);
    });

    test("shows the images only to those who can open the game", async ({
      page,
      member,
      browser,
      testDatabase,
    }) => {
      const { pool, seeder } = testDatabase;
      const created = await page.request.post(`/api/users/${member.id}/battles`, {
        data: pokerGame("Private pictures", { joinCode: "letmein" }),
      });
      const game = (await created.json()).data;
      const story = await pool.query(
        `INSERT INTO thunderdome.poker_story (poker_id, name, position) VALUES ($1, 'Pictured', 0) RETURNING id`,
        [game.id],
      );
      const image = await pool.query(
        `INSERT INTO thunderdome.poker_imported_image (poker_id, story_id, source_url, content_type, size, data)
        VALUES ($1, $2, 'https://jira.example.com/a.png', 'image/png', $3, $4) RETURNING id`,
        [game.id, story.rows[0].id, tinyPng.length, tinyPng],
      );
      const url = `/api/battles/${game.id}/images/${image.rows[0].id}`;

      const outsider = await seeder.createUser("Outsider", seeder.generateEmail("outsider"));
      const context = await browser.newContext();
      const outsiderPage = await context.newPage();
      const login = new LoginPage(outsiderPage);
      await login.goto();
      await login.login(outsider.email, "kentRules!");
      await expect(outsiderPage.locator("h1")).toContainText("Welcome back");

      expect((await outsiderPage.request.get(url)).status()).toBe(403);
      // not through another game's address either
      const another = await page.request.post(`/api/users/${member.id}/battles`, {
        data: pokerGame("Another game"),
      });
      const anotherId = (await another.json()).data.id;
      expect(
        (await page.request.get(`/api/battles/${anotherId}/images/${image.rows[0].id}`)).status(),
      ).toBe(404);
      await context.close();
    });
  },
);
