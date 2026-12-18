import { Locator, Page } from "@playwright/test";

export class PrivateFeedbackPage {
  readonly page: Page;
  readonly form: Locator;
  readonly entries: Locator;
  readonly requests: Locator;

  constructor(page: Page) {
    this.page = page;
    this.form = page.getByTestId("private-feedback-form");
    this.entries = page.getByTestId("private-feedback-entry");
    this.requests = page.getByTestId("private-feedback-request");
  }

  async goto(query = "") {
    await this.page.goto(`/private-feedback${query}`);
  }

  async ask(userId: string, about: string) {
    await this.form.getByRole("button", { name: "Ask for feedback" }).click();
    await this.form.getByLabel("Ask", { exact: true }).selectOption(userId);
    await this.form.locator("textarea").fill(about);
    await this.form.getByTestId("private-feedback-submit").click();
  }

  async send(message: string) {
    await this.form.locator("textarea").fill(message);
    await this.form.getByTestId("private-feedback-submit").click();
  }

  async show(tab: "Received" | "Sent") {
    await this.page.getByRole("button", { name: tab, exact: true }).click();
  }
}
