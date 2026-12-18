import { Locator, Page } from "@playwright/test";

export class ShoutoutsPage {
  readonly page: Page;
  readonly form: Locator;
  readonly entries: Locator;

  constructor(page: Page) {
    this.page = page;
    this.form = page.getByTestId("shoutout-form");
    this.entries = page.getByTestId("shoutout-entry");
  }

  async goto() {
    await this.page.goto("/shoutouts");
  }

  async gotoOrganization(organizationId: string) {
    await this.page.goto(`/organization/${organizationId}/shoutouts`);
  }

  async gotoTeam(teamId: string) {
    await this.page.goto(`/team/${teamId}/shoutouts`);
  }

  async give(recipientId: string, message: string) {
    await this.form.getByTestId("shoutout-recipient").selectOption(recipientId);
    await this.form.locator("textarea").fill(message);
    await this.form.getByTestId("shoutout-give").click();
  }

  entry(message: string) {
    return this.entries.filter({ hasText: message });
  }
}
