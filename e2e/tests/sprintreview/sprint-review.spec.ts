import { expect, test } from "@fixtures/user-sessions";

test.describe("Sprint Review", { tag: ["@sprint-review"] }, () => {
  test("a review is run from creation to its summary, with feedback from a second user", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const facilitator = registeredPage.page;
    const stakeholder = verifiedPage.page;

    await facilitator.goto("/sprint-reviews");
    const form = facilitator.locator('form[name="createSprintReview"]');
    await form.locator('[name="sprintReviewName"]').fill("e2e sprint review");
    await form.locator("#sprintReviewTypedItems").fill("Login page\nDark mode");
    await form.getByRole("button", { name: "Create Sprint Review" }).click();
    await expect(facilitator.getByRole("heading", { level: 1 })).toHaveText("e2e sprint review");

    await stakeholder.goto(new URL(facilitator.url()).pathname);
    await expect(stakeholder.getByRole("heading", { level: 1 })).toHaveText("e2e sprint review");
    await expect(stakeholder.getByRole("button", { name: "Complete review" })).toHaveCount(0);

    // the stakeholder follows what the facilitator presents
    await facilitator
      .getByRole("button", { name: /Dark mode/ })
      .first()
      .click();
    await facilitator.getByRole("button", { name: "Present this item" }).click();
    await expect(stakeholder.getByRole("heading", { level: 2, name: "Dark mode" })).toBeVisible();

    await stakeholder
      .getByRole("textbox", { name: "Feedback on this item" })
      .fill("Easy on the eyes");
    await stakeholder
      .getByRole("region", { name: "Feedback on this item" })
      .getByRole("button", { name: "Add feedback" })
      .click();
    await expect(facilitator.getByTestId("sprint-review-feedback")).toContainText(
      "Easy on the eyes",
    );

    // the facilitator makes an action item of the feedback, which everyone sees
    await facilitator.getByTestId("sprint-review-follow-up").click();
    await facilitator.getByRole("button", { name: "Add action item" }).click();
    await facilitator.getByRole("button", { name: "Close", exact: true }).last().click();
    await expect(stakeholder.getByTestId("sprint-review-action")).toContainText("Easy on the eyes");

    await facilitator.getByRole("button", { name: "Complete review" }).click();
    await expect(stakeholder.getByRole("status").filter({ hasText: "completed" })).toBeVisible();
    await expect(stakeholder.getByRole("textbox", { name: "Feedback on this item" })).toHaveCount(
      0,
    );
    await expect(stakeholder.getByTestId("sprint-review-feedback")).toContainText(
      "Easy on the eyes",
    );
  });
});
