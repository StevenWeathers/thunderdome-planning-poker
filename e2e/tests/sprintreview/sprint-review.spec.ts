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

    await facilitator.getByTestId("participants-toggle").click();
    await expect(facilitator.getByTestId("participant")).toHaveCount(2);
    await facilitator.keyboard.press("Escape");

    // the stakeholder follows what the facilitator presents
    await facilitator
      .getByRole("button", { name: /Dark mode/ })
      .first()
      .click();
    await facilitator.getByRole("button", { name: "Present this item" }).click();
    await expect(stakeholder.getByRole("heading", { level: 2, name: "Dark mode" })).toBeVisible();

    const itemFeedback = stakeholder.getByRole("region", { name: "Feedback on this item" });
    await itemFeedback.getByTestId("comment-add").click();
    await itemFeedback.getByRole("textbox").fill("Easy on the eyes");
    await itemFeedback.getByTestId("comment-submit").click();
    await expect(
      facilitator.getByTestId("sprint-review-feedback").filter({ visible: true }),
    ).toContainText("Easy on the eyes");

    // the facilitator makes an action item of the feedback, which everyone sees
    await facilitator.getByTestId("sprint-review-follow-up").click();
    await facilitator.getByRole("button", { name: "Add action item" }).click();
    await facilitator.getByRole("button", { name: "Close", exact: true }).last().click();
    await expect(stakeholder.getByTestId("sprint-review-action")).toContainText("Easy on the eyes");

    await facilitator.getByTestId("sprint-review-notes-open").click();
    const notes = facilitator.getByRole("dialog", { name: "Notes" });
    await notes.getByRole("textbox").fill("Ship it next week");
    await notes.getByRole("button", { name: "Save" }).click();
    await stakeholder.getByTestId("sprint-review-notes-open").click();
    await expect(stakeholder.getByTestId("sprint-review-notes")).toHaveText("Ship it next week");
    await stakeholder.getByRole("button", { name: "Close modal" }).click();

    // what is not needed all the time is behind the menu
    await facilitator.getByTestId("sprint-review-more").click();
    await expect(facilitator.getByTestId("sprint-review-edit")).toBeVisible();
    await expect(facilitator.getByTestId("sprint-review-delete")).toBeVisible();
    await facilitator.getByTestId("sprint-review-more").click();

    // completing brings those following to the feedback on the whole review
    await facilitator.getByRole("button", { name: "Complete review" }).click();
    await expect(stakeholder.getByRole("status").filter({ hasText: "completed" })).toBeVisible();
    await expect(
      stakeholder.getByRole("region", { name: "Feedback on the whole review" }),
    ).toBeVisible();

    await stakeholder
      .getByRole("button", { name: /Dark mode/ })
      .first()
      .click();
    await expect(
      stakeholder.getByTestId("sprint-review-feedback").filter({ visible: true }),
    ).toContainText("Easy on the eyes");
    await expect(stakeholder.getByTestId("comment-add")).toHaveCount(0);
    await expect(stakeholder.getByTestId("sprint-review-attendees")).toContainText("E2E");
  });
});
