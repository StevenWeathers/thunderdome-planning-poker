import { Page } from "@playwright/test";

export class GrowthPage {
  constructor(readonly page: Page) {}

  async goto(organizationId: string) {
    await this.page.goto("/growth");
    await this.page.getByRole("heading", { level: 2 }).first().waitFor();
    const organization = this.page.locator("#growthOrganization");
    if (await organization.isVisible()) await organization.selectOption(organizationId);
  }

  async choosePerson(userId: string) {
    await this.page.locator("#growthPerson").selectOption(userId);
  }

  async rate(label: string, level: number) {
    const saved = this.page.waitForResponse((r) => r.url().includes("/growth/ratings"));
    await this.page.getByLabel(label).selectOption(String(level));
    await saved;
  }

  async addAction(title: string) {
    await this.page.getByLabel("New action").fill(title);
    await this.page.getByTestId("growth-action-add").click();
  }
}
