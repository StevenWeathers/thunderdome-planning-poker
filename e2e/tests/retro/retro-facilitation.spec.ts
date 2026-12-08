import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro facilitation extras", { tag: ["@retro"] }, () => {
  test("an icebreaker, a ROTI score and the next retro", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const retro = await registeredPage.createRetro({
      retroName: "e2e retro extras 7",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const facilitator = new RetroPage(registeredPage.page);
    const participant = new RetroPage(verifiedPage.page);

    await facilitator.goto(retro.id);
    await participant.goto(retro.id);
    await expect(participant.retroTitle).toHaveText("e2e retro extras 7");

    // only the facilitator can show an icebreaker, everyone sees it
    await expect(participant.page.getByTestId("retro-icebreaker-shuffle")).toHaveCount(0);
    await facilitator.page.getByTestId("retro-icebreaker-shuffle").click();
    await expect(facilitator.page.getByTestId("retro-icebreaker-question")).toBeVisible();
    await expect(participant.page.getByTestId("retro-icebreaker-question")).toHaveText(
      await facilitator.page.getByTestId("retro-icebreaker-question").innerText(),
    );

    // it goes when the retro moves on
    await facilitator.retroNextPhaseBtn.click();
    await expect(participant.page.getByTestId("retro-icebreaker")).toHaveCount(0);

    // on through to the end
    const roti = (page: RetroPage) => page.page.getByTestId("retro-roti");
    for (let step = 0; step < 6 && !(await roti(facilitator).isVisible()); step++) {
      await facilitator.retroNextPhaseBtn.click();
      await facilitator.page.waitForTimeout(300);
    }
    await expect(roti(facilitator)).toBeVisible();
    await expect(roti(participant)).toBeVisible();

    // everyone sees how the scores add up
    await expect(roti(participant).getByTestId("retro-roti-none")).toBeVisible();
    await participant.page.getByTestId("retro-roti-score-4").click();
    await facilitator.page.getByTestId("retro-roti-score-2").click();
    for (const person of [facilitator, participant]) {
      await expect(roti(person).getByTestId("retro-roti-average")).toHaveText(
        "Average 3.0 from 2 responses",
      );
    }
    await expect(participant.page.getByTestId("retro-roti-score-4")).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await expect(facilitator.page.getByTestId("retro-roti-score-2")).toHaveAttribute(
      "aria-pressed",
      "true",
    );

    // only a facilitator starts the next retro, from the same settings
    await expect(participant.page.getByTestId("retro-next")).toHaveCount(0);
    await facilitator.page.getByTestId("retro-next").click();
    await expect(facilitator.page.getByTestId("retro-next-name")).toHaveValue("e2e retro extras 8");
    await facilitator.page.getByTestId("retro-next-create").click();

    await expect(facilitator.page).not.toHaveURL(new RegExp(retro.id));
    await expect(facilitator.retroTitle).toHaveText("e2e retro extras 8");
  });
});
