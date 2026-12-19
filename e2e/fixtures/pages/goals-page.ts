import { Locator, Page } from "@playwright/test";

export class GoalsPage {
  readonly page: Page;
  readonly goals: Locator;

  constructor(page: Page) {
    this.page = page;
    this.goals = page.getByTestId("personal-goal");
  }

  async goto(organizationId: string) {
    await this.page.goto("/goals");
    // the choice of organization is only there once they have loaded, and only with more than one
    await this.page.getByTestId("personal-goals").waitFor();
    const organization = this.page.locator("#goalOrganization");
    if (await organization.isVisible()) await organization.selectOption(organizationId);
  }

  async add(title: string) {
    await this.page.getByTestId("goal-add").click();
    await this.page.getByLabel("Goal", { exact: true }).fill(title);
    await this.page.getByTestId("goal-save").click();
  }

  async open(title: string) {
    await this.goals.getByRole("button", { name: title }).click();
  }

  async addKeyResult(title: string, target: string) {
    await this.page.getByTestId("goal-key-result-add").click();
    await this.page.getByLabel("Key result", { exact: true }).fill(title);
    await this.page.getByLabel("Target").fill(target);
    await this.page.getByTestId("key-result-save").click();
  }

  async checkIn(keyResult: string, value: string, note: string) {
    await this.page.getByTestId("goal-check-in").click();
    await this.page.getByRole("spinbutton", { name: keyResult }).fill(value);
    await this.page.getByLabel("What changed").fill(note);
    await this.page.getByTestId("objective-check-in-save").click();
  }
}
