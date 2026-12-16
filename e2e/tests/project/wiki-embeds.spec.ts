import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";
const video = "https://www.youtube.com/watch?v=dQw4w9WgXcQ";
const frame = "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ";

test.describe("Wiki embeds", { tag: ["@project"] }, () => {
  test("show a video in a sandboxed frame, and only for services on the allowlist", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `e${uniqueSuffix()}`;
    const user = await seeder.createUser(`WE ${run}`, `wiki-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Embed Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('WEM', $1, $2) RETURNING id`,
      [`Embeds ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    // the server decides what is embedded: a service of the allowlist gets its own address, anything else is refused
    const accepted = await page.request.get(
      `/api/wiki-embeds/resolve?url=${encodeURIComponent(video)}`,
    );
    expect((await accepted.json()).data.embedUrl).toBe(frame);
    const refused = await page.request.get(
      `/api/wiki-embeds/resolve?url=${encodeURIComponent("https://evil.example/embed")}`,
    );
    expect(refused.status()).toBe(400);

    const markdown = [
      "Watch this:",
      "",
      "```embed",
      video,
      "```",
      "",
      "```embed",
      "https://evil.example/embed",
      "```",
    ].join("\n");
    const made = await page.request.post(`/api/projects/${rows[0].id}/wiki/pages`, {
      data: { title: "Demo", format: "markdown", markdown },
    });
    const pageId = (await made.json()).data.id;
    const wiki = new ProjectWikiPage(page);
    await wiki.goto(rows[0].id, pageId);

    // the video is framed, sandboxed and lazy, and the other link is only a link
    const embed = wiki.body.getByTestId("wiki-embed-frame");
    await expect(embed).toHaveCount(1);
    await expect(embed).toHaveAttribute("src", frame);
    await expect(embed).toHaveAttribute("loading", "lazy");
    await expect(embed).toHaveAttribute("sandbox", /allow-scripts/);
    await expect(wiki.body.getByTestId("wiki-embed-open")).toHaveAttribute("href", video);
    await expect(wiki.body.getByTestId("wiki-embed-link")).toContainText(
      "https://evil.example/embed",
    );

    // the content security policy frames the allowed services and nothing else
    const policy = (await page.request.get("/")).headers()["content-security-policy"] ?? "";
    expect(policy).toMatch(/frame-src [^;]*https:\/\/www\.youtube-nocookie\.com/);
    expect(policy).not.toMatch(/frame-src [^;]*evil\.example/);

    // a Markdown download holds the link where the frame is
    const download = await page.request.get(
      `/api/projects/${rows[0].id}/wiki/pages/${pageId}/markdown`,
    );
    const downloaded = await download.text();
    expect(downloaded).toContain(`[${video}](${video})`);
    expect(downloaded).not.toContain("```embed\n" + video);

    // a new one, from the slash menu of rich text
    await wiki.editButton.click();
    await page.getByTestId("wiki-mode-rich").click();
    await wiki.bodyField.locator("p", { hasText: "Watch this" }).click();
    await page.keyboard.press("End");
    await page.keyboard.press("Enter");
    await page.keyboard.type("/embed");
    await page.keyboard.press("Enter");
    await page.getByTestId("wiki-embed-link").fill("https://evil.example/embed");
    await page.getByTestId("wiki-embed-apply").click();
    await expect(page.getByTestId("wiki-embed-refused")).toBeVisible();
    await page.getByTestId("wiki-embed-link").fill("https://vimeo.com/76979871");
    await page.getByTestId("wiki-embed-apply").click();
    await expect(wiki.bodyField.locator('[data-language="embed"]')).toHaveCount(3);
    await wiki.saveButton.click();
    await expect(wiki.body.getByTestId("wiki-embed-frame")).toHaveCount(2);
    await expect(wiki.body.getByTestId("wiki-embed-frame").first()).toHaveAttribute(
      "src",
      "https://player.vimeo.com/video/76979871?dnt=1",
    );
  });
});
