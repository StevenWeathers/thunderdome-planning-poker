import { expect, test } from "@fixtures/test-setup";
import { createBoard, teamMember, teammate } from "@fixtures/pages/sketchboard-page";

test.describe("Sketchboard comments and watching", { tag: ["@sketchboard"] }, () => {
  test("comments on an element reach those watching, mentioned or replied to", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const boards = await teamMember(page, testDatabase);
    const id = await createBoard(page, boards.api, "Talked about");
    await page.request.patch(`${boards.api}/${id}/elements`, {
      data: {
        upsert: [
          {
            id: "a",
            type: "rect",
            x: 200,
            y: 200,
            w: 160,
            h: 90,
            angle: 0,
            z: 1,
            style: "clean",
            text: "Cart",
          },
        ],
        remove: [],
      },
    });
    const route = `${boards.route}/${id}`;
    await page.goto(route);
    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-watch").click();
    await page.getByTestId("sketchboard-actions").click();
    await expect(page.getByTestId("sketchboard-watch")).toContainText("Stop watching");
    await page.keyboard.press("Escape");

    const { page: other } = await teammate(browser, testDatabase, boards.team.id);
    await other.goto(route);
    await expect(other.getByTestId("sketchboard-canvas")).toBeVisible();
    await page.getByTestId("sketchboard-comments").click();
    await expect(page.getByTestId("sketchboard-comments-panel")).toBeVisible();

    const added = await other.request.post(`${boards.api}/${id}/comments`, {
      data: { comment: "<p>Too small?</p>", targetId: "a" },
    });
    expect(added.ok()).toBeTruthy();

    // seen without reloading, and marked on the element
    await expect(page.getByTestId("sketchboard-comments-panel")).toContainText("Too small?");
    await expect(page.getByTestId("sketchboard-comment-about")).toContainText("Cart");
    await expect(page.getByTestId("sketchboard-comment-mark")).toHaveText("1");

    const [comment] = (await (await page.request.get(`${boards.api}/${id}/comments`)).json()).data;
    expect(
      (
        await page.request.post(`${boards.api}/${id}/comments`, {
          data: { comment: "<p>Made bigger.</p>", parentId: comment.id },
        })
      ).ok(),
    ).toBeTruthy();

    await page.goto("/profile");
    await page.getByTestId("user-notifications").click();
    await expect(
      page.getByTestId("user-notification").filter({ hasText: "commented on a sketchboard" }),
    ).toBeVisible();

    await other.goto("/profile");
    await other.getByTestId("user-notifications").click();
    await other.getByTestId("user-notification").filter({ hasText: "replied" }).click();
    await expect(other.getByTestId("sketchboard-comments-panel")).toContainText("Made bigger.");
    await other.close();
  });
});
