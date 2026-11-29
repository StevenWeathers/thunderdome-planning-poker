import { Locator, Page } from "@playwright/test";

export class ProjectPage {
  readonly page: Page;
  readonly title: Locator;
  readonly description: Locator;
  readonly owners: Locator;
  readonly settingsLink: Locator;
  readonly keyField: Locator;
  readonly nameField: Locator;
  readonly descriptionField: Locator;
  readonly submitProjectButton: Locator;

  constructor(page: Page) {
    this.page = page;
    this.title = page.getByTestId("project-title");
    this.description = page.getByTestId("project-description");
    this.owners = page.getByTestId("project-owners");
    this.settingsLink = page.getByTestId("project-nav-item").filter({ hasText: "Settings" });
    this.keyField = page.locator("#projectKey");
    this.nameField = page.locator("#projectName");
    this.descriptionField = page.locator("#projectDescription");
    this.submitProjectButton = page.locator('form[name="createProject"] button[type="submit"]');
  }

  async goto(projectId: string) {
    await this.page.goto(`/projects/${projectId}`);
  }

  async gotoUsers(projectId: string) {
    await this.page.goto(`/projects/${projectId}/users`);
  }

  async createFromOwnerList(key: string, name: string) {
    await this.page.getByTestId("project-create").click();
    await this.keyField.fill(key);
    await this.nameField.fill(name);
    await this.submitProjectButton.click();
  }

  async addExistingGame(name: string) {
    await this.page.getByTestId("poker-add-existing").click();
    await this.page.getByLabel("Search by name").fill(name);
    await this.page
      .locator("li", { hasText: name })
      .getByRole("button", { name: "Add", exact: true })
      .click();
  }

  async addUserByEmail(email: string) {
    await this.page.getByTestId("user-add").click();
    await this.page.locator("#userRole").selectOption("MEMBER");
    await this.page.locator("#userEmail").fill(email);
    await this.page.getByTestId("useradd-confirm").click();
  }

  async deleteFromSettings() {
    await this.page.getByTestId("project-delete").click();
    await this.page.getByRole("dialog").getByRole("button", { name: "Remove Project" }).click();
  }

  async leave() {
    await this.page.getByTestId("project-leave").click();
    await this.page.getByRole("dialog").getByRole("button", { name: "Leave project" }).click();
  }
}
