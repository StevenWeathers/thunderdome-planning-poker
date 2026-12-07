import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";
import type { Page } from "@playwright/test";

// everything the server sends this page over its websocket, parsed
const listenToSocket = (page: Page) => {
  const events: { type: string; value: string; raw: string }[] = [];
  page.on("websocket", (ws) => {
    ws.on("framereceived", (frame) => {
      const raw = String(frame.payload);
      try {
        const event = JSON.parse(raw);
        events.push({ type: event.type, value: event.value, raw });
      } catch {
        // not an event
      }
    });
  });
  return events;
};

test.describe("Retro anonymity", { tag: ["@retro"] }, () => {
  test("hidden feedback never reaches other browsers during brainstorm", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro hidden",
      maxVotes: 3,
      brainstormVisibility: "hidden",
    });
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);
    const received = listenToSocket(facilitator.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro hidden");

    await facilitator.retroPhaseBrainstormBtn.click();
    await participant.retroWorkedWellInput.fill("hidden secret words");
    await participant.retroWorkedWellInput.press("Enter");

    // the facilitator sees that a card exists, but not what it says
    const cards = facilitator.page.getByTestId("retro-feedback-item");
    await expect(cards).toHaveCount(1);
    await expect(cards.first()).toContainText("Feedback Hidden");
    expect(await facilitator.page.content()).not.toContain("hidden secret words");
    expect(received.some((e) => e.raw.includes("hidden secret words"))).toBe(false);

    // and the author still reads their own
    await expect(participant.page.getByTestId("retro-feedback-item").first()).toContainText(
      "hidden secret words",
    );

    // it is shown to everyone once brainstorming is over
    await facilitator.retroPhaseGroupBtn.click();
    await expect(facilitator.page.getByTestId("retro-feedback-item").first()).toContainText(
      "hidden secret words",
    );
  });

  test("anonymous feedback is sent without its author", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro anonymous",
      maxVotes: 3,
      brainstormVisibility: "visible",
      anonymousItems: true,
    });
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);
    const received = listenToSocket(facilitator.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro anonymous");
    await expect(facilitator.page.getByTestId("retro-anonymous-badge")).toBeVisible();
    await expect(participant.page.getByTestId("retro-anonymous-badge")).toBeVisible();

    await facilitator.retroPhaseBrainstormBtn.click();
    await participant.retroWorkedWellInput.fill("anonymous words");
    await participant.retroWorkedWellInput.press("Enter");

    // the content is shared, the author is not, not even with the facilitator
    const theirs = facilitator.page.locator('[data-testid="retro-feedback-item"]', {
      hasText: "anonymous words",
    });
    await expect(theirs).toBeVisible();
    const authors = () =>
      received
        .filter((e) => e.type === "items_updated")
        .flatMap((e) => JSON.parse(e.value) as { content: string; userId: string }[])
        .filter((item) => item.content === "anonymous words")
        .map((item) => item.userId);
    await expect.poll(authors).not.toHaveLength(0);
    expect(authors().every((userId) => userId === "")).toBe(true);

    // the author can still change their own card, and nobody else can
    await expect(
      participant.page
        .locator('[data-testid="retro-feedback-item"]', { hasText: "anonymous words" })
        .getByTestId("retro-feedback-item-edit"),
    ).toBeVisible();
    await expect(theirs.getByTestId("retro-feedback-item-edit")).toHaveCount(0);
  });

  test("turning anonymity on while a retro runs takes the authors off the cards at once", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro anonymity edit",
      maxVotes: 3,
      brainstormVisibility: "visible",
      anonymousItems: false,
    });
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro anonymity edit");
    await expect(facilitator.page.getByTestId("retro-anonymous-badge")).toHaveCount(0);

    await facilitator.retroPhaseBrainstormBtn.click();
    await participant.retroWorkedWellInput.fill("before the change");
    await participant.retroWorkedWellInput.press("Enter");
    await expect(facilitator.page.getByTestId("retro-feedback-item")).toHaveCount(1);
    // the card names who wrote it until the retro is made anonymous
    await expect(facilitator.page.getByTestId("retro-feedback-item-author")).toHaveCount(1);

    await facilitator.page.click('[data-testid="retro-settings"]');
    await facilitator.page.click('[data-testid="retro-edit"]');
    await facilitator.page.getByText("Anonymous feedback", { exact: true }).click();
    await facilitator.page.getByRole("button", { name: "Save" }).click();

    await expect(participant.page.getByTestId("retro-anonymous-badge")).toBeVisible();
    await expect(facilitator.page.getByTestId("retro-anonymous-badge")).toBeVisible();
    await expect(facilitator.page.getByTestId("retro-feedback-item-author")).toHaveCount(0);
    await expect(
      participant.page
        .locator('[data-testid="retro-feedback-item"]', { hasText: "before the change" })
        .getByTestId("retro-feedback-item-edit"),
    ).toBeVisible();
  });
});
