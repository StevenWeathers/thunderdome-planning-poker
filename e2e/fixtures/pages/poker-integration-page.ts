import { Locator, Page } from "@playwright/test";

/** importing stories from Jira into a game, and sending their estimates back */
export class PokerIntegrationPage {
  readonly page: Page;
  readonly importBtn: Locator;
  readonly connectionSelect: Locator;
  readonly searchField: Locator;
  readonly searchBtn: Locator;
  readonly importAllBtn: Locator;
  readonly estimatePanel: Locator;

  constructor(page: Page) {
    this.page = page;
    this.importBtn = page.getByRole("button", { name: "Import Stories" });
    this.connectionSelect = page.getByLabel("Select a Jira connection");
    this.searchField = page.getByLabel("Search", { exact: true });
    this.searchBtn = page.getByRole("button", { name: "Search", exact: true });
    this.importAllBtn = page.getByTestId("jira-import-all");
    this.estimatePanel = page.getByTestId("estimate-sync");
  }

  /** opens the import dialog and lists the issues matching a JQL search */
  async search(connectionId: string, jql = "order by created") {
    await this.importBtn.click();
    await this.connectionSelect.selectOption(connectionId);
    await this.searchField.fill(jql);
    await this.searchBtn.click();
  }

  async importAll(connectionId: string) {
    await this.search(connectionId);
    await this.importAllBtn.click();
    await this.page.getByText("All stories have been imported!").waitFor();
    await this.page.keyboard.press("Escape");
  }

  estimate(key: string) {
    return this.estimatePanel.getByTestId("estimate-story").filter({ hasText: key });
  }

  async sendEstimatesToggle() {
    return this.estimatePanel.getByRole("checkbox");
  }

  /** gives a story final points, which it has to be shown for */
  async point(storyName: string, points: string) {
    await this.page.getByTestId("plans-all").click();
    await this.page
      .getByTestId("plan")
      .filter({ hasText: storyName })
      .getByTestId("plan-activate")
      .click();
    await this.page.getByTestId("voting-finish").click();
    await this.page.locator("form[name=savePlanPoints] select").selectOption(points);
    await this.page.getByTestId("voting-save").click();
  }
}
