import { expect, test } from "@fixtures/user-sessions";
import { RetroPage } from "@fixtures/pages/retro-page";

test.describe("Retro page", { tag: ["@retro"] }, () => {
  let retro = { id: "", name: "e2e retro page tests" };
  let retroLeave = { id: "" };
  let retroCancelDelete = { id: "" };
  let retroDelete = { id: "" };
  let retroAdvancePhases = { id: "" };
  let retroPhaseBrainstorm = { id: "" };
  let retroPhaseGroup = { id: "" };
  let retroPhaseVote = { id: "" };
  let retroPhaseActionItem = { id: "" };
  let retroEditSettings = { id: "" };
  let retroNoTimer = { id: "" };

  test.beforeAll(async ({ registeredPage, verifiedPage, adminPage }) => {
    const commonRetro = {
      retroName: `${retro.name}`,
      maxVotes: 3,
      brainstormVisibility: "visible",
      retroFacilitators: [`${adminPage.user.email}`],
    };
    retro = await registeredPage.createRetro({ ...commonRetro });
    retroLeave = await verifiedPage.createRetro({ ...commonRetro });
    retroCancelDelete = await registeredPage.createRetro({
      ...commonRetro,
    });
    retroDelete = await registeredPage.createRetro({ ...commonRetro });
    retroAdvancePhases = await registeredPage.createRetro({
      ...commonRetro,
    });
    retroPhaseBrainstorm = await registeredPage.createRetro({
      ...commonRetro,
    });
    retroPhaseGroup = await registeredPage.createRetro({
      ...commonRetro,
    });
    retroPhaseVote = await registeredPage.createRetro({
      ...commonRetro,
    });
    retroPhaseActionItem = await registeredPage.createRetro({
      ...commonRetro,
    });
    retroNoTimer = await registeredPage.createRetro({
      ...commonRetro,
    });
    retroEditSettings = await registeredPage.createRetro({
      ...commonRetro,
    });
  });

  test(
    "unauthenticated user redirects to register",
    { tag: ["@unauthenticated"] },
    async ({ page }) => {
      const bp = new RetroPage(page);
      await bp.goto(retro.id);

      const title = bp.page.locator("h1");
      await expect(title).toHaveText("Register");
    },
  );

  test("guest user successfully loads", { tag: ["@guest"] }, async ({ guestPage }) => {
    const bp = new RetroPage(guestPage.page);
    await bp.goto(retro.id);

    await expect(bp.retroTitle).toHaveText(retro.name);
  });

  test(
    "registered user successfully loads",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const bp = new RetroPage(registeredPage.page);
      await bp.goto(retro.id);

      await expect(bp.retroTitle).toHaveText(retro.name);
    },
  );

  test("user can leave retro", async ({ registeredPage }) => {
    const bp = new RetroPage(registeredPage.page);
    await bp.goto(retroLeave.id);

    await bp.page.click('[data-testid="retro-settings"]');
    await bp.page.click('[data-testid="retro-leave"]');
    await expect(bp.page.locator("h1")).toHaveText("My Retrospectives");
  });

  test("delete retro confirmation cancel does not delete retro", async ({ registeredPage }) => {
    const bp = new RetroPage(registeredPage.page);
    await bp.goto(retroCancelDelete.id);

    await bp.page.click('[data-testid="retro-settings"]');
    await bp.retroDeleteBtn.click();
    await bp.retroDeleteCancelBtn.click();

    await expect(bp.retroTitle).toHaveText(retro.name);
  });

  test("delete retro confirmation confirm deletes retro and redirects to retros page", async ({
    registeredPage,
  }) => {
    const bp = new RetroPage(registeredPage.page);
    await bp.goto(retroDelete.id);

    await bp.page.click('[data-testid="retro-settings"]');
    await bp.retroDeleteBtn.click();
    await bp.retroDeleteConfirmBtn.click();

    await expect(bp.page.locator("h1")).toHaveText("My Retrospectives");
  });

  test("facilitator can advance phases", async ({ registeredPage }) => {
    const bp = new RetroPage(registeredPage.page);
    await bp.goto(retroAdvancePhases.id);

    await bp.retroNextPhaseBtn.click();
    await expect(bp.page.getByText("Add your comments below")).toBeVisible();

    await bp.retroNextPhaseBtn.click();
    await expect(bp.page.getByText("Drag and drop comments to group them together")).toBeVisible();

    await bp.retroNextPhaseBtn.click();
    await expect(bp.page.getByText("Vote for the groups you'd like to discuss most")).toBeVisible();

    await bp.retroNextPhaseBtn.click();
    await expect(
      bp.page.getByText("Talk through each group, starting with the most votes"),
    ).toBeVisible();

    await bp.retroNextPhaseBtn.click();
    await expect(
      bp.page.getByText("Add action items. Grouping and voting are now closed."),
    ).toBeVisible();

    await bp.retroNextPhaseBtn.click();
    await expect(bp.retroExportBtn).toBeVisible();
  });

  test("brainstorm phase can add items", async ({ registeredPage }) => {
    const bp = new RetroPage(registeredPage.page);
    await bp.goto(retroPhaseBrainstorm.id);
    const happyItem1 = "happy test item 1";
    const sadItem1 = "sad test item 1";
    const questionItem1 = "question test item 1";

    await bp.retroPhaseBrainstormBtn.click();

    await bp.retroWorkedWellInput.fill(happyItem1);
    await bp.retroWorkedWellInput.press("Enter");
    expect(await bp.page.getByText(happyItem1));

    await bp.retroNeedsImprovementInput.fill(sadItem1);
    await bp.retroNeedsImprovementInput.press("Enter");
    expect(await bp.page.getByText(sadItem1));

    await bp.retroQuestionInput.fill(questionItem1);
    await bp.retroQuestionInput.press("Enter");
    expect(await bp.page.getByText(questionItem1));
  });

  test("group phase can group items", async ({ registeredPage }) => {
    const bp = new RetroPage(registeredPage.page);
    await bp.goto(retroPhaseGroup.id);
    const firstGroupName = "Test Group #1";

    // @TODO replace this boilerplate with API calls in beforeAll
    const happyItem1 = "happy test item 1";
    const sadItem1 = "sad test item 1";
    const questionItem1 = "question test item 1";
    await bp.retroPhaseBrainstormBtn.click();
    await bp.retroWorkedWellInput.fill(happyItem1);
    await bp.retroWorkedWellInput.press("Enter");
    await bp.retroNeedsImprovementInput.fill(sadItem1);
    await bp.retroNeedsImprovementInput.press("Enter");
    await bp.retroQuestionInput.fill(questionItem1);
    await bp.retroQuestionInput.press("Enter");

    await bp.retroPhaseGroupBtn.click();

    const group1Input = await bp.retroGroupNameInput.first();
    await group1Input.focus();
    await group1Input.fill(firstGroupName);
    await bp.page.keyboard.press("Tab");
    expect(await bp.retroGroupNameInput.first().inputValue()).toEqual(firstGroupName);
  });

  test("action phase can add items", async ({ registeredPage }) => {
    const bp = new RetroPage(registeredPage.page);
    await bp.goto(retroPhaseActionItem.id);
    const actionItem1 = "action test item 1";
    const actionItem2 = "action test item 2";

    await bp.retroPhaseActionItemsBtn.click();

    await bp.retroActionItemInput.fill(actionItem1);
    await bp.retroActionItemInput.press("Enter");
    expect(await bp.page.getByText(actionItem1));

    await bp.retroActionItemInput.fill(actionItem2);
    await bp.retroActionItemInput.press("Enter");
    expect(await bp.page.getByText(actionItem2));
  });

  test("facilitator can edit retro settings with phase time limit", async ({ registeredPage }) => {
    const bp = new RetroPage(registeredPage.page);
    await bp.goto(retroEditSettings.id);

    // Open retro settings menu and click edit
    await bp.page.click('[data-testid="retro-settings"]');
    await bp.page.click('[data-testid="retro-edit"]');

    // Set phase time limit to 15 minutes
    await bp.page.fill("#phaseTimeLimitMin", "15");

    // Disable auto-advance to test timer without auto-advance
    await bp.page.uncheck("#phaseAutoAdvance");

    // Save the changes
    await bp.page.click('button[type="submit"]');

    // Advance to brainstorm phase to test timer visibility
    await bp.retroNextPhaseBtn.click();

    // Verify timer is visible when phaseTimeLimitMin > 0
    await expect(bp.page.locator('[data-testid="phase-timer"]')).toBeVisible();

    // Verify timer shows minutes and seconds
    await expect(bp.page.locator('[data-testid="phase-timer"]')).toContainText(/1[45]m\s*\d\ds/);

    // Add time, which takes the timer past the 15 minute limit
    await bp.page.click('[data-testid="phase-timer-add-5"]');
    await expect(bp.page.locator('[data-testid="phase-timer"]')).toContainText(/(19|20)m/);
  });

  test("timer does not show when phase time limit is 0", async ({ registeredPage }) => {
    const bp = new RetroPage(registeredPage.page);
    // a retro of its own: the test above leaves its in another phase, with its page still in it
    await bp.goto(retroNoTimer.id);

    // Open retro settings menu and click edit
    await bp.page.click('[data-testid="retro-settings"]');
    await bp.page.click('[data-testid="retro-edit"]');

    // Set phase time limit to 0 (no timer)
    await bp.page.fill("#phaseTimeLimitMin", "0");

    // Save the changes
    await bp.page.click('button[type="submit"]');

    // Advance to brainstorm phase
    await bp.retroNextPhaseBtn.click();

    // Verify timer is not visible when phaseTimeLimitMin = 0
    await expect(bp.page.locator('[data-testid="phase-timer"]')).not.toBeVisible();
  });
});
