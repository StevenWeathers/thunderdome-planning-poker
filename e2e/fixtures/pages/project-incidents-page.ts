import { Locator, Page } from "@playwright/test";

export class ProjectIncidentsPage {
  readonly page: Page;
  readonly rows: Locator;

  constructor(page: Page) {
    this.page = page;
    this.rows = page.getByTestId("incidents-row");
  }

  async goto(projectId: string) {
    await this.page.goto(`/projects/${projectId}/incidents`);
  }

  stat(name: "total" | "open" | "mttd" | "mttr") {
    return this.page.getByTestId(`incidents-${name}`);
  }

  severity(name: "sev1" | "sev2" | "sev3" | "sev4") {
    return this.page.getByTestId(`incidents-severity-${name}`);
  }
}
