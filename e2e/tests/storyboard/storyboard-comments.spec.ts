import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

test.describe("Storyboard story comments", { tag: ["@storyboard"] }, () => {
  test("a comment mentions a person, who replies in its thread and reacts", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e comments", ["Discuss me"]);
    const author = new StoryboardPage(registeredPage.page);
    const reader = new StoryboardPage(verifiedPage.page);
    // the one to mention has to have joined the board
    await reader.goto(id);
    await expect(reader.page.getByTestId("column-story")).toHaveCount(1);
    await author.goto(id);
    await expect(author.page.getByTestId("column-story")).toHaveCount(1);

    await author.page.getByTestId("story-comments").click();
    const discussion = author.page.getByTestId("story-discussion");
    await discussion.getByTestId("comment-add").click();
    const editor = discussion.getByRole("textbox", { name: "Comment", exact: true });
    await editor.pressSequentially(`Can you look, @${verifiedPage.user.name.split(" ")[0]}`);
    await discussion.getByRole("option", { name: verifiedPage.user.name }).click();
    await discussion.getByTestId("comment-submit").click();
    await expect(discussion.locator("[data-mention]")).toHaveText(`@${verifiedPage.user.name}`);

    // the mentioned person is told, and opens the board
    await reader.page.reload();
    await reader.page.getByTestId("user-notifications").click();
    const dialog = reader.page.getByRole("dialog", { name: "Notifications" });
    await expect(dialog).toContainText(`${registeredPage.user.name} mentioned you`);
    // the newest is first, older ones stay from earlier tries of this test
    await dialog
      .getByRole("link", { name: /e2e comments/ })
      .first()
      .click();
    await expect(reader.page.getByTestId("column-story")).toHaveCount(1);
    // the notifications, and a story the link opens, are put away before the board is used
    await reader.page.keyboard.press("Escape");
    await expect(reader.page.getByRole("dialog")).toHaveCount(0);

    // they reply inside the thread, which the author sees without reloading
    await reader.page.getByTestId("story-comments").click();
    await reader.page.getByTestId("story-comment-preview-open").click();
    const theirs = reader.page.getByTestId("story-discussion");
    await theirs.getByTestId("comment-reply").click();
    await theirs.getByRole("textbox", { name: "Reply" }).pressSequentially("On it");
    await theirs.getByTestId("comment-submit").first().click();
    await expect(discussion.getByTestId("comment-replies")).toContainText("On it");
    await expect(discussion.getByTestId("comment-reply")).toHaveCount(1);

    // and react to the comment, which counts for both
    await theirs.getByTestId("comment-reaction-picker-toggle").first().click();
    await reader.page.getByTestId("reaction-picker-option-rocket").first().click();
    await expect(discussion.getByTestId("reaction-rocket")).toHaveText(/1/);
  });
});
