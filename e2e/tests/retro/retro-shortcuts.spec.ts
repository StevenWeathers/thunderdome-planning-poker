import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro keyboard shortcuts", { tag: ["@retro"] }, () => {
  test("a retro is run from the keyboard, with a guest taking part", async ({
    registeredPage,
    guestPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro keyboard",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const facilitator = registeredPage.page;
    const guest = guestPage.page;
    await new RetroPage(facilitator).goto(retro.id);
    await new RetroPage(guest).goto(retro.id);
    await expect(new RetroPage(guest).retroTitle).toHaveText("e2e retro keyboard");
    const phase = (name: string) =>
      expect(facilitator.getByTestId(`retro-phase-${name}`)).toHaveAttribute(
        "aria-current",
        "step",
      );
    // the keys are offered once the retro has loaded
    await expect(facilitator.getByTestId("retro-nextphase")).toBeVisible();
    await phase("intro");

    // ] moves on, 1 writes in the first column and Escape leaves it
    await facilitator.keyboard.press("]");
    await phase("brainstorm");
    const column = facilitator.locator("[data-retro-column] textarea").first();
    await expect(column).toBeVisible();
    await facilitator.keyboard.press("1");
    await expect(column).toBeFocused();
    await facilitator.keyboard.type("Ship small");
    await facilitator.keyboard.press("Enter");
    await expect(guest.getByText("Ship small")).toBeVisible();
    await facilitator.keyboard.press("Escape");
    await expect(column).not.toBeFocused();

    // a guest, without Projects, gets the list too, and can't move the phases
    await guest.keyboard.press("?");
    const help = guest.getByRole("dialog", { name: "Keyboard shortcuts" });
    await expect(help).toContainText("Add feedback to a column");
    await expect(help).not.toContainText("Next phase");
    await expect(help).not.toContainText("command palette");
    await guest.keyboard.press("Escape");
    await expect(help).toHaveCount(0);
    await guest.keyboard.press("]");
    await guest.keyboard.press("r");
    await expect(guest.getByRole("button", { name: /done brainstorming/i })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await phase("brainstorm");

    // grouping and voting
    await facilitator.keyboard.press("]");
    await phase("group");
    await expect(facilitator.getByTestId("retro-group")).toHaveCount(1);
    await facilitator.keyboard.press("j");
    await expect(facilitator.getByTestId("retro-feedback-item").first()).toBeFocused();
    await facilitator.keyboard.press("]");
    await phase("vote");
    await expect(facilitator.getByTestId("vote-summary")).toBeVisible();
    await facilitator.keyboard.press("j");
    await facilitator.keyboard.press("v");
    await expect(facilitator.getByRole("button", { name: /^Remove your vote/ })).toBeVisible();
    await facilitator.keyboard.press("Shift+V");
    await expect(facilitator.getByRole("button", { name: /^Vote for/ })).toBeVisible();

    // the discussion and an action item
    await facilitator.keyboard.press("]");
    await phase("discuss");
    await expect(facilitator.getByTestId("retro-discuss")).toBeVisible();
    await facilitator.keyboard.press("a");
    const action = facilitator.locator("#actionItem");
    await expect(action).toBeFocused();
    await facilitator.keyboard.type("Release weekly");
    await facilitator.keyboard.press("Enter");
    await expect(guest.getByText("Release weekly")).toBeVisible();
    await facilitator.keyboard.press("Escape");

    await facilitator.keyboard.press("?");
    const facilitatorHelp = facilitator.getByRole("dialog", { name: "Keyboard shortcuts" });
    await expect(facilitatorHelp).toContainText("Next phase");
    await facilitator.keyboard.press("Escape");
    await expect(facilitatorHelp).toHaveCount(0);

    // [ goes back
    await facilitator.keyboard.press("[");
    await phase("vote");
  });
});
