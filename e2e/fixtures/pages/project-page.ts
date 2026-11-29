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
  readonly createButton: Locator;
  readonly publicCheckbox: Locator;
  readonly publicCheckboxLabel: Locator;
  readonly teamNames: Locator;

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
    this.createButton = page.getByTestId("project-create");
    this.publicCheckbox = page.locator("#projectIsPublic");
    // the input itself is visually hidden, people click its label
    this.publicCheckboxLabel = page.locator('label[for="projectIsPublic"]');
    this.teamNames = page.getByTestId("project-team-name");
  }

  async goto(projectId: string) {
    await this.page.goto(`/projects/${projectId}`);
  }

  async gotoUsers(projectId: string) {
    await this.page.goto(`/projects/${projectId}/users`);
  }

  // a project's row on an organization, department or team list
  row(name: string) {
    return this.page.locator("tbody tr", { hasText: name });
  }

  async createFromOwnerList(key: string, name: string, { isPublic = false } = {}) {
    await this.createButton.click();
    await this.keyField.fill(key);
    await this.nameField.fill(name);
    if (isPublic) {
      await this.publicCheckboxLabel.click();
    }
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

  async addTeam(name: string) {
    await this.page.getByTestId("project-team-add").click();
    const dialog = this.page.getByRole("dialog");
    await dialog.locator("li", { hasText: name }).getByRole("button", { name: "Add" }).click();
    await dialog.locator("li", { hasText: name }).waitFor({ state: "detached" });
    await this.page.keyboard.press("Escape");
  }

  async removeTeam(name: string) {
    await this.page
      .getByTestId("project-teams")
      .locator("li", { hasText: name })
      .getByRole("button", { name: "Remove" })
      .click();
    await this.page.getByRole("dialog").getByRole("button", { name: "Remove team" }).click();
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
