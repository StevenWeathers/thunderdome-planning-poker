import { Locator, Page } from "@playwright/test";

/** importing stories from Jira into a game, and sending their estimates back */
export class PokerIntegrationPage {
  readonly page: Page;
  readonly importBtn: Locator;
  readonly connectionSelect: Locator;
  readonly projectSelect: Locator;
  readonly textField: Locator;
  readonly jql: Locator;
  readonly searchBtn: Locator;
  readonly importAllBtn: Locator;
  readonly estimatePanel: Locator;

  constructor(page: Page) {
    this.page = page;
    this.importBtn = page.getByRole("button", { name: "Import Stories" });
    this.connectionSelect = page.getByLabel("Select a Jira connection");
    this.projectSelect = page.getByLabel("Project", { exact: true });
    this.textField = page.getByLabel("Words to find, or issue keys and links");
    this.jql = page.getByTestId("jira-jql");
    this.searchBtn = page.getByTestId("jira-search-submit");
    this.importAllBtn = page.getByTestId("jira-import-all");
    this.estimatePanel = page.getByTestId("estimate-sync");
  }

  /** opens the import dialog at Jira and chooses the connection, which lists its projects */
  async open(connectionId: string) {
    await this.importBtn.click();
    await this.page.getByTestId("import-from-jira").click();
    await this.connectionSelect.selectOption(connectionId);
    await this.page.getByRole("option", { name: "Apples (ABC)" }).waitFor({ state: "attached" });
  }

  /** lists the issues of the project the fake Jira has, which is all of them */
  async search(connectionId: string, includeImages = false) {
    await this.open(connectionId);
    if (includeImages) {
      await this.page.getByLabel("Include images").check();
    }
    await this.projectSelect.selectOption("ABC");
    await this.searchBtn.click();
  }

  async importAll(connectionId: string, includeImages = false) {
    await this.search(connectionId, includeImages);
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
