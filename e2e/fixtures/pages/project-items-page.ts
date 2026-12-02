import { Locator, Page } from "@playwright/test";

export class ProjectItemsPage {
  readonly page: Page;
  readonly createButton: Locator;
  readonly dialog: Locator;
  readonly rows: Locator;
  readonly itemTitle: Locator;
  readonly settings: Locator;
  readonly modal: Locator;

  constructor(page: Page) {
    this.page = page;
    this.createButton = page.getByTestId("item-create");
    this.dialog = page.getByRole("dialog");
    this.rows = page.getByTestId("item-row");
    this.itemTitle = page.getByTestId("item-title");
    this.settings = page.getByTestId("item-settings");
    this.modal = page.getByTestId("item-modal");
  }

  async goto(projectId: string) {
    await this.page.goto(`/projects/${projectId}/items`);
  }

  row(title: string) {
    return this.rows.filter({ hasText: title });
  }

  async create(
    title: string,
    {
      type,
      status,
      parent,
      assignee,
    }: { type?: string; status?: string; parent?: string; assignee?: string } = {},
  ) {
    await this.createButton.click();
    await this.dialog.getByLabel("Title").fill(title);
    if (type) {
      await this.dialog.getByLabel("Type", { exact: true }).selectOption({ label: type });
    }
    if (status) {
      await this.dialog.getByLabel("Status", { exact: true }).selectOption({ label: status });
    }
    if (parent) {
      await this.dialog.getByRole("combobox", { name: "Parent" }).click();
      await this.dialog.getByRole("option", { name: parent }).click();
    }
    if (assignee) {
      await this.dialog.getByLabel(assignee).check();
    }
    await this.dialog.getByTestId("item-save").click();
    await this.dialog.waitFor({ state: "detached" });
  }

  // opens over the list, in the dialog
  async open(title: string) {
    await this.row(title).getByRole("link", { name: title }).click();
    await this.modal.getByTestId("item-title").waitFor();
  }

  // the item's own page, reached through the dialog
  async openPage(title: string) {
    await this.open(title);
    await this.modal.getByTestId("item-full-page").click();
    await this.page.getByTestId("item-modal").waitFor({ state: "detached" });
    await this.itemTitle.waitFor();
  }

  async closeModal() {
    await this.page.getByRole("button", { name: "Close modal" }).click();
    await this.page.getByTestId("item-modal").waitFor({ state: "detached" });
  }

  async gotoBoard(projectId: string) {
    await this.page.goto(`/projects/${projectId}/board`);
  }

  column(category: "todo" | "in_progress" | "done") {
    return this.page.getByTestId(`board-column-${category}`);
  }

  cards(category: "todo" | "in_progress" | "done") {
    return this.column(category).getByTestId("board-card");
  }

  // drag with the mouse in steps, as the board follows the pointer to find the drop point
  async dragCard(title: string, target: Locator) {
    const card = this.page.getByTestId("board-card").filter({ hasText: title });
    const from = (await card.boundingBox())!;
    const to = (await target.boundingBox())!;
    await this.page.mouse.move(from.x + 8, from.y + from.height / 2);
    await this.page.mouse.down();
    await this.page.mouse.move(from.x + 18, from.y + from.height / 2, { steps: 5 });
    await this.page.mouse.move(to.x + to.width / 2, to.y + 12, { steps: 25 });
    // the drop target settles after the cards have moved out of the way
    await this.page.waitForTimeout(400);
    const saved = this.page.waitForResponse((response) => response.url().endsWith("/move"));
    await this.page.mouse.up();
    await saved;
  }

  async createStatus(name: string) {
    await this.settings.getByTestId("item-statuses-create").click();
    await this.dialog.getByLabel("Name").fill(name);
    await this.dialog.getByTestId("item-lookup-save").click();
    await this.dialog.waitFor({ state: "detached" });
  }

  async delete() {
    await this.page.getByTestId("item-actions").click();
    await this.page.getByTestId("item-delete").click();
    await this.page.getByTestId("confirm-confirm").click();
  }
}
