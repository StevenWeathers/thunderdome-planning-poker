import { expect, Locator, Page } from "@playwright/test";

export class ProjectWikiPage {
  readonly page: Page;
  readonly pages: Locator;
  readonly treeLinks: Locator;
  readonly addPageButton: Locator;
  readonly addSubpageButton: Locator;
  readonly editButton: Locator;
  readonly deleteButton: Locator;
  readonly saveButton: Locator;
  readonly titleField: Locator;
  readonly bodyField: Locator;
  readonly title: Locator;
  readonly body: Locator;

  constructor(page: Page) {
    this.page = page;
    this.pages = page.getByRole("navigation", { name: "Pages" });
    // the pages themselves, without the link to the trash under them
    this.treeLinks = this.pages.locator("li > a");
    this.addPageButton = page.getByTestId("wiki-add-page");
    this.addSubpageButton = page.getByTestId("wiki-add-subpage");
    this.editButton = page.getByTestId("wiki-edit");
    this.deleteButton = page.getByTestId("wiki-delete");
    this.saveButton = page.getByTestId("wiki-save");
    this.titleField = page.getByTestId("wiki-title");
    this.bodyField = page.getByRole("textbox", { name: "Page content" });
    this.title = page.getByTestId("wiki-page-title");
    this.body = page.getByTestId("wiki-body");
  }

  async goto(projectId: string, pageId?: string) {
    await this.page.goto(`/projects/${projectId}/wiki${pageId ? `/${pageId}` : ""}`);
  }

  // fills in the page being written and saves it
  async write(title: string, body: string) {
    await this.titleField.fill(title);
    await this.bodyField.click();
    await this.page.keyboard.type(body);
    await this.saveButton.click();
    await expect(this.title).toHaveText(title);
  }

  link(title: string) {
    return this.pages.getByRole("link", { name: title, exact: true });
  }
}
