import { Locator, Page } from "@playwright/test";

export class ProjectImportPage {
  readonly page: Page;
  readonly mapping: Locator;
  readonly progress: Locator;
  readonly report: Locator;
  readonly preview: Locator;
  readonly previewButton: Locator;
  readonly runButton: Locator;
  readonly findings: Locator;

  constructor(page: Page) {
    this.page = page;
    this.mapping = page.getByTestId("import-mapping");
    this.progress = page.getByTestId("import-progress");
    this.report = page.getByTestId("import-report");
    this.preview = page.getByTestId("import-preview");
    this.previewButton = page.getByTestId("import-preview-button");
    this.runButton = page.getByTestId("import-run");
    this.findings = page.getByTestId("import-findings");
  }

  async goto(projectId: string) {
    await this.page.goto(`/projects/${projectId}/import`);
  }

  /** from the projects of a team, makes a project that takes its key and name from a Jira project */
  async createFromJira(
    organizationId: string,
    teamId: string,
    connectionId: string,
    jiraProject = "ABC",
  ) {
    await this.page.goto(`/organization/${organizationId}/team/${teamId}/projects`);
    await this.page.getByTestId("project-create").click();
    const dialog = this.page.getByRole("dialog");
    await dialog.getByText("Import the issues of a Jira project into it").click();
    await dialog.getByLabel("Connection", { exact: true }).selectOption(connectionId);
    await dialog
      .getByRole("option", { name: `Apples (${jiraProject})` })
      .waitFor({ state: "attached" });
    await dialog.getByLabel("Jira project", { exact: true }).selectOption(jiraProject);

    return dialog;
  }

  /** chooses the connection and the Jira project, then has the issues read */
  async read(connectionId: string, jiraProject = "ABC") {
    await this.page.locator("#import-connection").selectOption(connectionId);
    await this.page
      .getByRole("option", { name: `Apples (${jiraProject})` })
      .waitFor({ state: "attached" });
    await this.page.getByLabel("Jira project").selectOption(jiraProject);
    await this.page.getByTestId("import-read").click();
    await this.mapping.waitFor();
  }

  /** chooses GitHub as the source, then the connection and the repository, and has the issues read */
  async readGitHub(connectionId: string, repository = "acme/widgets") {
    await this.page.getByLabel("GitHub connection").check();
    await this.page.locator("#import-connection").selectOption(connectionId);
    await this.page
      .getByRole("option", { name: repository, exact: true })
      .waitFor({ state: "attached" });
    await this.page.getByLabel("GitHub repository", { exact: true }).selectOption(repository);
    await this.page.getByTestId("import-read").click();
    await this.mapping.waitFor();
  }

  /** chooses a file as the source, such as "CSV file", and has its issues read */
  async readFile(source: string, file: { name: string; mimeType: string; buffer: Buffer }) {
    await this.page.getByTestId("import-sources").getByLabel(source, { exact: true }).check();
    await this.page.getByTestId("import-file-input").setInputFiles(file);
    await this.page.getByTestId("import-file-read").click();
    await this.mapping.waitFor();
  }

  /** saves the suggested match and has it previewed, then runs the import */
  async run() {
    await this.previewButton.click();
    await this.preview.waitFor();
    await this.runButton.click();
    await this.report.waitFor({ timeout: 30_000 });
  }

  typeSelect(jiraName: string) {
    return this.page.getByTestId(`map-type-${jiraName}`);
  }

  statusSelect(jiraName: string) {
    return this.page.getByTestId(`map-status-${jiraName}`);
  }

  prioritySelect(jiraName: string) {
    return this.page.getByTestId(`map-priority-${jiraName}`);
  }

  personSelect(jiraKey: string) {
    return this.page.getByTestId(`map-person-${jiraKey}`);
  }
}
