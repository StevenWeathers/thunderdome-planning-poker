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
      await this.page.getByText(type, { exact: true }).click();
      await this.page.getByLabel(`Due date for ${type}`).fill(date);
    }
    await this.page.getByRole("button", { name: "Set up cycle" }).click();
  }

  answers() {
    return this.page.getByTestId("review-question").getByRole("textbox");
  }

  async saveDraft() {
    await this.page.getByRole("button", { name: "Save draft" }).click();
    await this.page.getByText("Draft saved").waitFor();
  }

  async submitReview() {
    await this.page.getByRole("button", { name: "Submit review" }).click();
    await this.page.getByRole("button", { name: "Submit now" }).click();
  }

  async namePeer(name: string) {
    const choose = this.page.getByLabel("Choose a person");
    const option = choose.locator("option", { hasText: name });
    await choose.selectOption((await option.getAttribute("value")) as string);
    await this.page.getByRole("button", { name: "Add peer" }).click();
  }

  async addHRReviewer(name: string) {
    await this.page.getByLabel("Choose a member").selectOption({ label: name });
    await this.page.getByRole("button", { name: "Add HR reviewer" }).click();
  }
}
