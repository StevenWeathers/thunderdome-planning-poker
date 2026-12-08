import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro action items", { tag: ["@retro"] }, () => {
  test("an action item carries a due date and its group, and everyone can comment on it", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro action items",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro action items");

    await facilitator.retroPhaseBrainstormBtn.click();
    await facilitator.retroWorkedWellInput.fill("slow deploys");
    await facilitator.retroWorkedWellInput.press("Enter");
    await expect(facilitator.page.getByTestId("retro-feedback-item")).toHaveCount(1);

    await facilitator.retroPhaseGroupBtn.click();
    await facilitator.retroPhaseVoteBtn.click();
    await facilitator.retroNextPhaseBtn.click();
    await expect(facilitator.page.getByTestId("retro-discuss")).toBeVisible();

    // started from the group, the action item is linked to it
    await facilitator.page.getByTestId("retro-discuss-add-action").click();
    await expect(facilitator.page.getByLabel("From group")).not.toHaveValue("");
    await facilitator.retroActionItemInput.press("End");
    await facilitator.retroActionItemInput.pressSequentially("cache the builds");
    await facilitator.page.getByLabel("Due date").fill("2020-01-01");
    await facilitator.page
      .getByTestId("action-form-assignee")
      .filter({ hasText: verifiedPage.user.name })
      .click();
    await facilitator.retroActionItemInput.press("Enter");

    for (const page of [facilitator.page, participant.page]) {
      await expect(page.getByText("cache the builds")).toBeVisible();
      await expect(page.getByTestId("action-due-date")).toContainText("Overdue");
      await expect(page.getByTestId("action-group")).toBeVisible();
    }

    // the assignee is on it for everyone
    await participant.page.getByTestId("action-assignees").click();
    await expect(participant.page.getByRole("dialog")).toContainText(verifiedPage.user.name);
    await participant.page.keyboard.press("Escape");

    // the form starts over for the next one
    await expect(facilitator.page.getByLabel("Due date")).toHaveValue("");
    await expect(facilitator.page.getByLabel("From group")).toHaveValue("");

    // a participant comments and the facilitator sees it arrive
    await participant.page.getByTestId("action-comments").click();
    await participant.page.getByTestId("comment-add").click();
    await participant.page
      .getByRole("textbox", { name: "Comment", exact: true })
      .fill("I can take this");
    await participant.page.getByTestId("comment-submit").click();
    await expect(facilitator.page.getByTestId("action-comments")).toContainText("1");

    // the comments and details survive the retro moving on, the open discussion also has this test id
    await participant.page.keyboard.press("Escape");
    await facilitator.retroNextPhaseBtn.click();
    await expect(participant.page.getByTestId("action-due-date")).toContainText("Overdue");
    await expect(participant.page.getByRole("button", { name: /Action Comments/ })).toContainText(
      "1",
    );
  });

  test("the open actions of earlier team retros are listed to be finished or dropped", async ({
    registeredPage,
  }) => {
    const team = await registeredPage.createTeam("e2e retro carry over");
    const createTeamRetro = async (retroName: string) => {
      const res = await registeredPage.page.request.post(
        `/api/teams/${team.id}/users/${registeredPage.user.id}/retros`,
        { data: { retroName, brainstormVisibility: "visible", maxVotes: 3 } },
      );
      expect(res.ok()).toBeTruthy();

      return (await res.json()).data;
    };
    const earlier = await createTeamRetro("e2e earlier retro");
    const current = await createTeamRetro("e2e current retro");

    // the earlier retro ends with two action items nobody finished
    const first = new RetroPage(registeredPage.page);
    await first.goto(earlier.id);
    await first.retroPhaseActionItemsBtn.click();
    for (const content of ["write the runbook", "fix flaky tests"]) {
      await first.retroActionItemInput.fill(content);
      await first.retroActionItemInput.press("Enter");
      await expect(registeredPage.page.getByText(content)).toBeVisible();
    }

    // the next retro lists them on its first screen, but none of its own
    const next = new RetroPage(registeredPage.page);
    await next.goto(current.id);
    const carried = registeredPage.page.getByTestId("carry-over-action");
    await expect(carried).toHaveCount(2);
    await expect(carried.filter({ hasText: "write the runbook" })).toBeVisible();

    // done and dropped ones leave the list, kept ones stay
    await carried.filter({ hasText: "write the runbook" }).getByTestId("carry-over-done").click();
    await expect(carried).toHaveCount(1);
    await carried.getByTestId("carry-over-keep").click();
    await expect(carried).toContainText("Kept open");

    await registeredPage.page.reload();
    await expect(carried).toHaveCount(1);
    await expect(carried).toContainText("fix flaky tests");
    await carried.getByTestId("carry-over-drop").click();
    await registeredPage.page.getByTestId("confirm-confirm").click();
    await expect(registeredPage.page.getByTestId("carry-over-actions")).toHaveCount(0);
  });
});
