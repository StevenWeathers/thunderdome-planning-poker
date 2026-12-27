import { expect, test } from "@fixtures/test-setup";
import { createDiagram, diagramProject, signIn } from "@fixtures/pages/diagram-page";

test.describe("Diagram collaboration", { tag: ["@project"] }, () => {
  test("shows each person what the other does, as they do it", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { ann, bob, projectId } = await diagramProject(testDatabase);
    await signIn(page, ann.email);
    const { path } = await createDiagram(page, projectId);
    await page.goto(path);
    const other = await (await browser.newContext()).newPage();
    await signIn(other, bob.email);
    await other.goto(path);
    // a tab that connects before the other has is only heard of at its next heartbeat
    await expect(page.getByTestId("diagram-follow")).toBeVisible({ timeout: 15000 });

    // placed from the canvas, as leaving it takes the cursor away
    await other.getByTestId("diagram-canvas").hover({ position: { x: 300, y: 300 } });
    await expect(page.getByTestId("diagram-cursor")).toContainText(bob.name);

    await page.getByRole("button", { name: "Add Ellipse" }).click();
    await expect(other.getByTestId("diagram-node-ellipse")).toBeVisible();
    await other.getByRole("button", { name: "Add Database" }).click();
    await expect(page.getByTestId("diagram-node-database")).toBeVisible();

    // both changes are kept
    await expect(page.getByTestId("diagram-status")).toHaveText("Saved");
    await page.reload();
    await expect(page.getByTestId("diagram-node-ellipse")).toBeVisible();
    await expect(page.getByTestId("diagram-node-database")).toBeVisible();
    await other.context().close();
  });

  test("keeps the comments on a diagram and its shapes", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { ann, bob, projectId } = await diagramProject(testDatabase);
    await signIn(page, ann.email);
    const { path } = await createDiagram(page, projectId);
    await page.goto(path);
    const other = await (await browser.newContext()).newPage();
    await signIn(other, bob.email);
    await other.goto(path);
    await page.getByTestId("diagram-comments").click();
    await other.getByTestId("diagram-comments").click();

    await page.getByTestId("diagram-node-rectangle").click();
    await expect(page.getByTestId("diagram-comment-subject")).toContainText("Gateway");
    await page.getByTestId("comment-add").click();
    await page.getByRole("textbox", { name: "Comment" }).pressSequentially("Needs a retry");
    await page.getByTestId("comment-submit").click();

    const theirs = other.getByTestId("comment-thread");
    await expect(theirs).toContainText("Needs a retry");
    await expect(theirs.getByTestId("diagram-comment-about")).toContainText("Gateway");
    await theirs.getByTestId("comment-reply").click();
    await theirs.getByRole("textbox", { name: "Reply", exact: true }).fill("Added one");
    await theirs.getByRole("button", { name: "Post reply" }).click();
    await expect(page.getByTestId("comment-reply-item")).toContainText("Added one");

    await page.getByTestId("comment-resolve").click();
    // a resolved thread is put away until it is asked for
    await expect(theirs).toHaveCount(0);
    await other.getByTestId("diagram-hide-resolved").uncheck();
    await expect(other.getByTestId("comment-resolved")).toBeVisible();
    await other.context().close();
  });

  test("has a published version signed off by those asked", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const { ann, bob, projectId } = await diagramProject(testDatabase);
    await signIn(page, ann.email);
    const { id, path } = await createDiagram(page, projectId);
    const published = await page.request.post(
      `/api/projects/${projectId}/diagrams/${id}/versions`,
      {
        data: { revision: 1 },
      },
    );
    expect(published.ok()).toBeTruthy();

    const versions = async (on: typeof page) => {
      await on.goto(path);
      await on.getByTestId("diagram-actions").click();
      await on.getByTestId("diagram-history").click();
      await on.getByTestId("diagram-version-signoff").click();
      return on.getByTestId("diagram-version");
    };
    const mine = await versions(page);
    await mine.getByTestId("diagram-approver-choose").selectOption({ label: bob.name });
    await mine.getByTestId("diagram-approver-ask").click();
    await expect(mine.getByTestId("diagram-approver")).toContainText(bob.name);

    const other = await (await browser.newContext()).newPage();
    await signIn(other, bob.email);
    const theirs = await versions(other);
    await theirs.getByTestId("diagram-request-changes").click();
    await theirs.getByTestId("diagram-decision-note").fill("Show the queue");
    await theirs.getByTestId("diagram-decision-submit").click();
    await expect(theirs).toContainText("Changes requested");

    await theirs.getByTestId("diagram-approve").click();
    await theirs.getByTestId("diagram-decision-submit").click();
    await expect(theirs).toContainText("Approved");

    const seen = await versions(page);
    await expect(seen.getByTestId("diagram-approver")).toContainText("Approved");
    await other.context().close();
  });
});
