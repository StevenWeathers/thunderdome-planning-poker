import { expect, test } from "@fixtures/user-sessions";
import { Page } from "@playwright/test";

async function attach(page: Page, title: string) {
  await page.getByTestId("session-attach").click();
  const picker = page.getByRole("dialog", { name: "Attach" });
  await picker.getByRole("searchbox").fill(title);
  await picker.getByRole("button", { name: new RegExp(title) }).click();
}

test.describe("Session attachments", { tag: ["@retro", "@storyboard", "@poker"] }, () => {
  let team = { id: "" };
  const sketchboard = `e2e attachment ${Date.now()}`;

  test.beforeAll(async ({ registeredPage }) => {
    team = await registeredPage.createTeam("e2e attachments");
    const created = await registeredPage.page.request.post(`/api/teams/${team.id}/sketchboards`, {
      data: { name: sketchboard },
    });
    expect(created.ok()).toBeTruthy();
  });

  test("a facilitator attaches to a retro, which others see live", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro attachments",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const facilitator = registeredPage.page;
    const participant = verifiedPage.page;
    await facilitator.goto(`/retro/${retro.id}`);
    await participant.goto(`/retro/${retro.id}`);
    await expect(participant.getByRole("heading", { name: "e2e retro attachments" })).toBeVisible();

    await attach(facilitator, sketchboard);

    const link = facilitator
      .getByTestId("session-attachments")
      .getByRole("link", { name: sketchboard });
    await expect(link).toHaveAttribute("target", "_blank");
    // someone outside the team is told only how many, and can't attach
    const seen = participant.getByTestId("session-attachments");
    await expect(seen).toContainText("1 attachment you can't open");
    await expect(seen).not.toContainText(sketchboard);
    await expect(participant.getByTestId("session-attach")).toHaveCount(0);

    await facilitator.getByRole("button", { name: `Remove ${sketchboard}` }).click();
    await expect(seen).toHaveCount(0);
  });

  test("a facilitator attaches to a storyboard, which others see live", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const storyboard = await registeredPage.createStoryboard({
      storyboardName: "e2e storyboard attachments",
    });
    const facilitator = registeredPage.page;
    const participant = verifiedPage.page;
    await facilitator.goto(`/storyboard/${storyboard.id}`);
    await participant.goto(`/storyboard/${storyboard.id}`);
    await expect(
      participant.getByRole("heading", { name: "e2e storyboard attachments" }),
    ).toBeVisible();

    await attach(facilitator, sketchboard);

    const seen = participant.getByTestId("session-attachments");
    await expect(seen).toContainText("1 attachment you can't open");
    await expect(participant.getByTestId("session-attach")).toHaveCount(0);

    await facilitator.getByRole("button", { name: `Remove ${sketchboard}` }).click();
    await expect(seen).toHaveCount(0);
  });
});
