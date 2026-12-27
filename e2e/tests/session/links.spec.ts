import { expect, test } from "@fixtures/user-sessions";
import { seedStoryboard } from "@fixtures/storyboard-seed";
import { Page } from "@playwright/test";

async function addLink(page: Page, title: string) {
  await page.getByTestId("session-link").click();
  await pick(page, title);
}

// retros and storyboards keep the first link's action in their settings
async function addFirstLink(page: Page, settings: string, title: string) {
  await page.getByTestId(settings).click();
  await page.getByTestId("session-link-add").click();
  await pick(page, title);
}

async function pick(page: Page, title: string) {
  const picker = page.getByRole("dialog", { name: "Link" });
  await picker.getByRole("searchbox").fill(title);
  await picker.getByRole("button", { name: new RegExp(title) }).click();
}

test.describe("Session links", { tag: ["@retro", "@storyboard", "@poker"] }, () => {
  let team = { id: "" };
  const sketchboard = `e2e link ${crypto.randomUUID()}`;

  test.beforeAll(async ({ registeredPage }) => {
    team = await registeredPage.createTeam("e2e links");
    const created = await registeredPage.page.request.post(`/api/teams/${team.id}/sketchboards`, {
      data: { name: sketchboard },
    });
    expect(created.ok()).toBeTruthy();
  });

  test("a facilitator links to a retro, which others see live", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro links",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const facilitator = registeredPage.page;
    const participant = verifiedPage.page;
    await facilitator.goto(`/retro/${retro.id}`);
    await participant.goto(`/retro/${retro.id}`);
    await expect(participant.getByRole("heading", { name: "e2e retro links" })).toBeVisible();

    await expect(facilitator.getByTestId("session-links")).toHaveCount(0);
    await addFirstLink(facilitator, "retro-settings", sketchboard);
    await facilitator.getByTestId("session-links-toggle").click();

    const link = facilitator.getByTestId("session-links").getByRole("link", { name: sketchboard });
    await expect(link).toHaveAttribute("target", "_blank");
    // someone outside the team is told only how many, and can't link
    const seen = participant.getByTestId("session-links");
    await participant.getByTestId("session-links-toggle").click();
    await expect(seen).toContainText("1 link you can't open");
    await expect(seen).not.toContainText(sketchboard);
    await expect(participant.getByTestId("session-link")).toHaveCount(0);

    await facilitator.getByRole("button", { name: `Remove ${sketchboard}` }).click();
    await expect(seen).toHaveCount(0);
  });

  test("a facilitator links to a storyboard, which others see live", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const storyboard = await registeredPage.createStoryboard({
      storyboardName: "e2e storyboard links",
    });
    const facilitator = registeredPage.page;
    const participant = verifiedPage.page;
    await facilitator.goto(`/storyboard/${storyboard.id}`);
    await participant.goto(`/storyboard/${storyboard.id}`);
    await expect(participant.getByRole("heading", { name: "e2e storyboard links" })).toBeVisible();

    await expect(facilitator.getByTestId("session-links")).toHaveCount(0);
    await addFirstLink(facilitator, "storyboard-settings", sketchboard);
    await facilitator.getByTestId("session-links-toggle").click();

    const seen = participant.getByTestId("session-links");
    await participant.getByTestId("session-links-toggle").click();
    await expect(seen).toContainText("1 link you can't open");
    await expect(participant.getByTestId("session-link")).toHaveCount(0);

    await facilitator.getByRole("button", { name: `Remove ${sketchboard}` }).click();
    await expect(seen).toHaveCount(0);
  });

  test("those who may edit a story link to it, which its card shows", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e story card links", ["Sign in"]);
    const facilitator = registeredPage.page;
    const participant = verifiedPage.page;
    await participant.goto(`/storyboard/${id}`);
    await expect(participant.getByTestId("column-story")).toHaveCount(1);
    await facilitator.goto(`/storyboard/${id}`);
    await facilitator.getByTestId("column-story").click();
    // the storyboard as a whole has links of its own, behind the story
    const story = facilitator.getByRole("dialog", { name: "Storyboard story" });

    await story.getByTestId("session-link").click();
    const picker = facilitator.getByRole("dialog", { name: "Link", exact: true });
    await picker.getByRole("searchbox").fill(sketchboard);
    await picker.getByRole("button", { name: new RegExp(sketchboard) }).click();

    // the other sees the card marked, and in the story only how many they can't open, though they may link
    await expect(participant.getByTestId("story-link-count")).toHaveText("1");
    await participant.getByTestId("column-story").click();
    const opened = participant.getByRole("dialog", { name: "Storyboard story" });
    const seen = opened.getByTestId("session-links");
    await expect(seen).toContainText("1 link you can't open");
    await expect(seen).not.toContainText(sketchboard);
    await expect(opened.getByTestId("session-link")).toBeVisible();

    await story.getByRole("button", { name: `Remove ${sketchboard}` }).click();
    await expect(seen).not.toContainText("you can't open");
    await expect(participant.getByTestId("story-link-count")).toHaveCount(0);
  });

  test("a facilitator links to a poker story", async ({ registeredPage, verifiedPage }) => {
    const game = await registeredPage.createPokerGame({
      name: "e2e story links",
      pointValuesAllowed: ["1", "2", "3"],
      pointAverageRounding: "ceil",
      autoFinishVoting: true,
      plans: [{ name: "Sign in", type: "Story" }],
    });
    const facilitator = registeredPage.page;
    const participant = verifiedPage.page;
    await facilitator.goto(`/battle/${game.id}`);
    await participant.goto(`/battle/${game.id}`);
    for (const page of [facilitator, participant]) {
      await page.getByTestId("plan-view").click();
    }

    await addLink(facilitator, sketchboard);

    const seen = participant.getByTestId("session-links");
    await expect(seen).toContainText("1 link you can't open");
    await expect(participant.getByTestId("session-link")).toHaveCount(0);

    // Escape closes the picker alone, leaving the story open
    await facilitator.getByTestId("session-link").click();
    await facilitator.keyboard.press("Escape");
    await expect(facilitator.getByRole("dialog", { name: "Link" })).toHaveCount(0);

    await facilitator.getByRole("button", { name: `Remove ${sketchboard}` }).click();
    await expect(seen).toHaveCount(0);
  });
});
