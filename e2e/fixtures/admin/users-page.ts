import { Locator, Page } from "@playwright/test";

export class AdminUsersPage {
  readonly page: Page;
  readonly searchField: Locator;
  readonly clearFiltersButton: Locator;
  readonly emptyMessage: Locator;
  readonly rows: Locator;

  constructor(page: Page) {
    this.page = page;
    this.searchField = page.getByRole("textbox", { name: "Name or email" });
    this.clearFiltersButton = page.getByRole("button", {
      name: "Clear search and filters",
    });
    this.emptyMessage = page.getByText("No users found");
    this.rows = page.locator("tbody tr");
  }

  async goto(query = "") {
    await this.page.goto(`/admin/users${query}`);
  }

  async search(term: string) {
    await this.searchField.fill(term);
    await this.searchField.press("Enter");
  }
}
