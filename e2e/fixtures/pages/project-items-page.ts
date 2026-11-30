import { Locator, Page } from "@playwright/test";

export class ProjectItemsPage {
  readonly page: Page;
  readonly createButton: Locator;
  readonly dialog: Locator;
  readonly rows: Locator;
  readonly itemTitle: Locator;
  readonly settings: Locator;

  constructor(page: Page) {
    this.page = page;
    this.createButton = page.getByTestId("item-create");
    this.dialog = page.getByRole("dialog");
    this.rows = page.getByTestId("item-row");
    this.itemTitle = page.getByTestId("item-title");
    this.settings = page.getByTestId("item-settings");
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
      await this.dialog.getByLabel("Parent").selectOption({ label: parent });
    }
    if (assignee) {
      await this.dialog.getByLabel(assignee).check();
    }
    await this.dialog.getByTestId("item-save").click();
    await this.dialog.waitFor({ state: "detached" });
  }

  async open(title: string) {
    await this.row(title).getByRole("link", { name: title }).click();
  }

  async createStatus(name: string) {
    await this.settings.getByTestId("item-statuses-create").click();
    await this.dialog.getByLabel("Name").fill(name);
    await this.dialog.getByTestId("item-lookup-save").click();
    await this.dialog.waitFor({ state: "detached" });
  }

  async delete() {
    await this.page.getByTestId("item-delete").click();
    await this.page.getByTestId("confirm-confirm").click();
  }
}
