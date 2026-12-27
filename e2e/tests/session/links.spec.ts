import { expect, test } from "@fixtures/user-sessions";
import { Page } from "@playwright/test";

async function addLink(page: Page, title: string) {
  await page.getByTestId("session-link").click();
  const picker = page.getByRole("dialog", { name: "Link" });
  await picker.getByRole("searchbox").fill(title);
  await picker.getByRole("button", { name: new RegExp(title) }).click();
}

test.describe("Session links", { tag: ["@retro", "@storyboard", "@poker"] }, () => {
  let team = { id: "" };
  const sketchboard = `e2e link ${Date.now()}`;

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

    await addLink(facilitator, sketchboard);

    const link = facilitator.getByTestId("session-links").getByRole("link", { name: sketchboard });
    await expect(link).toHaveAttribute("target", "_blank");
    // someone outside the team is told only how many, and can't link
    const seen = participant.getByTestId("session-links");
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

    await addLink(facilitator, sketchboard);

    const seen = participant.getByTestId("session-links");
    await expect(seen).toContainText("1 link you can't open");
    await expect(participant.getByTestId("session-link")).toHaveCount(0);

    await facilitator.getByRole("button", { name: `Remove ${sketchboard}` }).click();
    await expect(seen).toHaveCount(0);
  });
});
