import { Locator, Page } from "@playwright/test";

export class PokerGamePage {
  readonly page: Page;
  readonly pageTitle: Locator;
  readonly toggleSpectator: Locator;
  readonly userDemoteBtn: Locator;
  readonly pokerSettingsBtn: Locator;
  readonly gameDeleteBtn: Locator;
  readonly gameDeleteConfirmBtn: Locator;
  readonly gameDeleteCancelBtn: Locator;
  readonly addStoriesBtn: Locator;
  readonly editStoryBtn: Locator;
  readonly deleteStoryBtn: Locator;
  readonly activateStoryBtn: Locator;
  readonly abandonGameBtn: Locator;
  readonly viewStoryBtn: Locator;
  readonly storyName: Locator;
  readonly storyType: Locator;
  readonly storyNameField: Locator;
  readonly storyTypeField: Locator;
  readonly saveStoryBtn: Locator;
  readonly affinitySetup: Locator;
  readonly startSortingBtn: Locator;
  readonly startReviewBtn: Locator;
  readonly confirmEstimatesBtn: Locator;
  readonly asyncSetup: Locator;
  readonly asyncStories: Locator;
  readonly asyncSummary: Locator;
  readonly openVotingBtn: Locator;
  readonly closeVotingBtn: Locator;
  readonly savePointsBtn: Locator;
  readonly importStoriesBtn: Locator;
  readonly importDialog: Locator;

  constructor(page: Page) {
    this.pageTitle = page.locator("h2");
    this.toggleSpectator = page.locator('[data-testid="user-togglespectator"]');
    this.userDemoteBtn = page.locator(`[data-testid="user-demote"]`);
    this.pokerSettingsBtn = page.locator('[data-testid="poker-settings"]');
    this.gameDeleteBtn = page.locator('[data-testid="battle-delete"]');
    this.gameDeleteConfirmBtn = page.locator("data-testid=confirm-confirm");
    this.gameDeleteCancelBtn = page.locator("data-testid=confirm-cancel");
    this.addStoriesBtn = page.locator('[data-testid="plans-add"]');
    this.editStoryBtn = page.locator('[data-testid="plan-edit"]');
    this.deleteStoryBtn = page.locator('[data-testid="plan-delete"]');
    this.activateStoryBtn = page.locator('[data-testid="plan-activate"]');
    this.abandonGameBtn = page.locator('[data-testid="battle-abandon"]');
    this.viewStoryBtn = page.locator('[data-testid="plan-view"]');
    this.storyName = page.locator("data-testid=plan-name");
    this.storyType = page.locator("data-testid=plan-type");
    this.storyNameField = page.locator("input[name=planName]");
    this.storyTypeField = page.locator("select[name=planType]");
    this.saveStoryBtn = page.locator("data-testid=plan-save");

    this.affinitySetup = page.getByTestId("affinity-setup");
    this.startSortingBtn = page.getByTestId("affinity-start-sorting");
    this.startReviewBtn = page.getByTestId("affinity-start-review");
    this.confirmEstimatesBtn = page.getByTestId("affinity-confirm");

    this.asyncSetup = page.getByTestId("async-setup");
    this.asyncStories = page.getByTestId("async-stories");
    this.asyncSummary = page.getByTestId("async-summary");
    this.openVotingBtn = page.getByTestId("async-open");
    this.closeVotingBtn = page.getByTestId("async-close");
    this.savePointsBtn = page.getByTestId("async-save-points");
    this.importStoriesBtn = page.getByRole("button", { name: "Import Stories" });
    this.importDialog = page.getByRole("dialog");

    this.page = page;
  }

  async goto(id) {
    await this.page.goto(`/game/${id}`);
  }

  /** opens the import dialog at one of its sources, such as "game" or "csv" */
  async openImport(source: string) {
    await this.importStoriesBtn.click();
    await this.importDialog.getByTestId(`import-from-${source}`).click();
  }

  async addPlan(name) {
    await this.addStoriesBtn.click();
    await this.storyNameField.fill(name);
    await this.saveStoryBtn.click();
  }

  asyncStory(storyName: string) {
    return this.page.getByTestId("async-story").filter({ hasText: storyName });
  }

  asyncPoint(storyName: string, point: string) {
    return this.asyncStory(storyName).locator(`[data-point="${point}"]`);
  }

  asyncProgressFor(userId: string) {
    return this.page.locator(`[data-testid="async-progress-user"][data-userid="${userId}"]`);
  }

  // a card of an affinity game, wherever it is
  affinityCard(name: string): Locator {
    return this.page.locator(`[data-testid="affinity-card"][aria-label="${name}"]`);
  }

  // the column of an affinity game, the unsized pile when empty
  affinityColumn(column: string): Locator {
    return this.page.locator(`[data-testid="affinity-zone"][data-column="${column}"]`);
  }

  async moveAffinityCard(name: string, column: string) {
    await this.affinityCard(name).getByTestId("affinity-card-move").selectOption(column);
  }
}
