import { Locator, Page } from "@playwright/test";

export class ProjectTraceabilityPage {
  readonly page: Page;
  readonly rows: Locator;
  readonly exportButton: Locator;

  constructor(page: Page) {
    this.page = page;
    this.rows = page.getByTestId("traceability-row");
    this.exportButton = page.getByTestId("traceability-export");
  }

  async goto(projectId: string) {
    await this.page.goto(`/projects/${projectId}/traceability`);
  }

  stat(name: "requirements" | "with-work" | "work-done" | "verified") {
    return this.page.getByTestId(`traceability-${name}`);
  }

  async view(name: "all" | "noWork" | "workNotDone" | "noRequirement") {
    await this.page.getByTestId(`traceability-view-${name}`).click();
  }
}
