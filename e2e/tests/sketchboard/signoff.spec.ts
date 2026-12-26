import { expect, test } from "@fixtures/test-setup";
import { createBoard, teamMember, teammate } from "@fixtures/pages/sketchboard-page";

const rect = (id: string, x: number, text: string) => ({
  id,
  type: "rect",
  x,
  y: 200,
  w: 160,
  h: 90,
  angle: 0,
  z: 1,
  style: "clean",
  text,
});

test.describe("Sketchboard compare and sign-off", { tag: ["@sketchboard"] }, () => {
  test("compares a version with the board and has it approved", async ({
    page,
    browser,
    testDatabase,
  }) => {
    const boards = await teamMember(page, testDatabase);
    const { page: other, user } = await teammate(browser, testDatabase, boards.team.id);
    const id = await createBoard(page, boards.api, "To approve");
    const change = (upsert: unknown[]) =>
      page.request.patch(`${boards.api}/${id}/elements`, { data: { upsert, remove: [] } });
    await change([rect("a", 100, "Cart")]);
    await page.goto(`${boards.route}/${id}`);
    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-versions").click();
    await page.getByTestId("sketchboard-publish").click();
    await expect(page.getByTestId("sketchboard-version")).toHaveCount(1);

    await change([rect("a", 400, "Cart"), rect("b", 100, "Pay")]);
    await page.reload();
    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-versions").click();
    await page.getByTestId("sketchboard-version-compare").click();
    await expect(page.getByTestId("sketchboard-compare-side")).toHaveCount(2);
    await expect(
      page.locator('[data-testid="sketchboard-change"][data-kind="added"]'),
    ).toContainText("Pay");
    await expect(
      page.locator('[data-testid="sketchboard-change"][data-kind="moved"]'),
    ).toContainText("Cart");
    await page.getByTestId("sketchboard-compare").getByRole("button", { name: "Versions" }).click();

    await page.getByTestId("sketchboard-version-signoff").click();
    await page.getByTestId("sketchboard-approver-choose").selectOption({ label: user.name });
    await page.getByTestId("sketchboard-approver-ask").click();
    await expect(page.getByTestId("sketchboard-approver")).toContainText(user.name);
    await expect(page.getByTestId("wiki-approval-status")).toHaveAttribute(
      "data-status",
      "in_review",
    );

    await other.goto("/profile");
    await other.getByTestId("user-notifications").click();
    await other
      .getByTestId("user-notification")
      .filter({ hasText: "asked you to approve" })
      .click();
    await other.getByTestId("sketchboard-approve").click();
    await other.getByTestId("sketchboard-decision-submit").click();
    await expect(other.getByTestId("wiki-approval-status")).toHaveAttribute(
      "data-status",
      "approved",
    );
    await other.close();

    await page.goto("/profile");
    await page.getByTestId("user-notifications").click();
    await expect(
      page.getByTestId("user-notification").filter({ hasText: "approved version 1" }),
    ).toBeVisible();
  });
});
