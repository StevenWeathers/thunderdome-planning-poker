import { Locator, Page } from "@playwright/test";
import { fakeRepository } from "@fixtures/fake-github";

/** importing stories from GitHub into a game */
export class PokerGitHubPage {
  readonly page: Page;
  readonly importBtn: Locator;
  readonly connectionSelect: Locator;
  readonly repositorySelect: Locator;
  readonly textField: Locator;
  readonly query: Locator;
  readonly searchBtn: Locator;
  readonly importAllBtn: Locator;
  readonly issues: Locator;

  constructor(page: Page) {
    this.page = page;
    this.importBtn = page.getByRole("button", { name: "Import Stories" });
    this.connectionSelect = page.getByLabel("Select a GitHub connection");
    this.repositorySelect = page.getByTestId("github-repository");
    this.textField = page.getByLabel("Words to find", { exact: true });
    this.query = page.getByTestId("github-query");
    this.searchBtn = page.getByTestId("github-search-submit");
    this.importAllBtn = page.getByTestId("github-import-all");
    this.issues = page.getByTestId("github-issue");
  }

  /** opens the import dialog at GitHub and chooses the connection, which lists its repositories */
  async open(connectionId: string) {
    await this.importBtn.click();
    await this.page.getByTestId("import-from-github").click();
    await this.connectionSelect.selectOption(connectionId);
    await this.repositorySelect
      .getByRole("option", { name: fakeRepository })
      .waitFor({ state: "attached" });
  }

  /** lists the open issues of the repository the fake GitHub has */
  async search(connectionId: string, includeImages = false) {
    await this.open(connectionId);
    if (includeImages) {
      await this.page.getByLabel("Include images").check();
    }
    await this.repositorySelect.selectOption(fakeRepository);
    await this.searchBtn.click();
  }

  async importAll(connectionId: string, includeImages = false) {
    await this.search(connectionId, includeImages);
    await this.importAllBtn.click();
    await this.page.getByText("All stories have been imported!").waitFor();
    await this.page.keyboard.press("Escape");
  }
}
