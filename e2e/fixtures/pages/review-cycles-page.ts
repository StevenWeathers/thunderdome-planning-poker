import { Locator, Page } from "@playwright/test";

export class ReviewCyclesPage {
  readonly page: Page;
  readonly cycles: Locator;
  readonly subjects: Locator;

  constructor(page: Page) {
    this.page = page;
    this.cycles = page.getByTestId("review-cycle");
    this.subjects = page.getByTestId("review-subject");
  }

  async goto(path: string) {
    await this.page.goto(`${path}/review-cycles`);
  }

  async create(name: string, starter: string, due: Record<string, string>) {
    await this.page.getByRole("button", { name: "New cycle" }).click();
    await this.page.getByLabel("Cycle name").fill(name);
    await this.page.getByLabel("Period start").fill("2027-01-01");
    await this.page.getByLabel("Period end").fill("2027-03-31");
    await this.page.getByLabel("Template").selectOption(`starter:${starter}`);
    for (const [type, date] of Object.entries(due)) {
      await this.page.getByRole("checkbox", { name: type }).check();
      await this.page.getByLabel(`Due date for ${type}`).fill(date);
    }
    await this.page.getByRole("button", { name: "Set up cycle" }).click();
  }

  async addHRReviewer(name: string) {
    await this.page.getByLabel("Choose a member").selectOption({ label: name });
    await this.page.getByRole("button", { name: "Add HR reviewer" }).click();
  }
}
