import { expect, Locator, Page } from "@playwright/test";

export class ProjectWikiPage {
  readonly page: Page;
  readonly pages: Locator;
  readonly treeLinks: Locator;
  readonly addPageButton: Locator;
  readonly addSubpageButton: Locator;
  readonly editButton: Locator;
  readonly deleteButton: Locator;
  readonly cloneButton: Locator;
  readonly moveToButton: Locator;
  readonly organizeMenu: Locator;
  readonly moreMenu: Locator;
  readonly importExportMenu: Locator;
  readonly transferButton: Locator;
  readonly exportPageLink: Locator;
  readonly exportPageNotionLink: Locator;
  readonly exportPageConfluenceLink: Locator;
  readonly exportPageSiteLink: Locator;
  readonly saveButton: Locator;
  readonly titleField: Locator;
  readonly bodyField: Locator;
  readonly title: Locator;
  readonly body: Locator;
  readonly changes: Locator;
  readonly printView: Locator;

  constructor(page: Page) {
    this.page = page;
    this.pages = page.getByRole("navigation", { name: "Pages" });
    // the pages of the tree itself, not the pinned, recent or favorite ones listed above it
    this.treeLinks = this.pages.getByTestId("wiki-tree-page");
    this.addPageButton = page.getByTestId("wiki-add-page");
    this.addSubpageButton = page.getByTestId("wiki-add-subpage");
    this.editButton = page.getByTestId("wiki-edit");
    this.deleteButton = page.getByTestId("wiki-delete");
    this.cloneButton = page.getByTestId("wiki-clone");
    this.moveToButton = page.getByTestId("wiki-move-to");
    this.organizeMenu = page.getByTestId("wiki-organize");
    this.moreMenu = page.getByTestId("wiki-more");
    this.importExportMenu = page.getByTestId("wiki-import-export");
    this.transferButton = page.getByTestId("wiki-transfer");
    this.exportPageLink = page.getByTestId("wiki-export-page");
    this.exportPageNotionLink = page.getByTestId("wiki-export-page-notion");
    this.exportPageConfluenceLink = page.getByTestId("wiki-export-page-confluence");
    this.exportPageSiteLink = page.getByTestId("wiki-export-page-site");
    this.saveButton = page.getByTestId("wiki-save");
    this.titleField = page.getByTestId("wiki-title");
    this.bodyField = page.getByRole("textbox", { name: "Page content" });
    this.title = page.getByTestId("wiki-page-title");
    this.body = page.getByTestId("wiki-body");
    this.changes = page.getByTestId("wiki-change");
    this.printView = page.getByTestId("wiki-print");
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

  // clones the page being read, with those below it when asked, and waits for the copy to open
  async clone(title: string, withChildren = false) {
    await this.organizeMenu.click();
    await this.cloneButton.click();
    await this.page.getByLabel("Title of the copy").fill(title);
    if (withChildren) {
      await this.page.getByText("Also clone the pages below it").click();
    }
    await this.page.getByTestId("wiki-clone-submit").click();
    await expect(this.title).toHaveText(title);
  }

  // moves the page being read, and those below it, under another, or to the top without a title
  async moveTo(title?: string) {
    await this.organizeMenu.click();
    await this.moveToButton.click();
    const places = this.page.getByTestId("wiki-move-places");
    if (title) {
      await places.getByRole("button", { name: title, exact: true }).click();
    } else {
      await this.page.getByTestId("wiki-move-top").click();
    }
    await expect(places).toHaveCount(0);
  }

  // sends the page being read to the wiki of another owner, and waits for it to open there
  async transferTo(owner: string, move = false) {
    await this.organizeMenu.click();
    await this.transferButton.click();
    await this.page.getByTestId("wiki-transfer-target").filter({ hasText: owner }).click();
    await expect(this.page.getByTestId("wiki-transfer-places")).toBeVisible();
    if (move) {
      await this.page.getByTestId("wiki-transfer-move").check();
    }
    await this.page.getByTestId("wiki-transfer-submit").click();
  }

  link(title: string) {
    // not the copies of a page listed as pinned or recent above the tree
    return this.pages
      .locator(
        "xpath=.//a[not(ancestor::*[@data-testid='wiki-recent' or @data-testid='wiki-pinned'])]",
      )
      .and(this.page.getByRole("link", { name: title, exact: true }));
  }
}
