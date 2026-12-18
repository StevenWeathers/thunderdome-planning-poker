import { Page } from "@playwright/test";

export class CompetenciesPage {
  constructor(readonly page: Page) {}

  async goto(organizationId: string) {
    await this.page.goto("/competencies");
    await this.page.getByRole("heading", { level: 2 }).first().waitFor();
    const organization = this.page.locator("#competencyOrganization");
    if (await organization.isVisible()) await organization.selectOption(organizationId);
  }

  async add(name: string, levels: string[]) {
    await this.page.getByTestId("competency-add").click();
    await this.page.getByLabel("Name", { exact: true }).fill(name);
    for (const [i, level] of levels.entries()) {
      await this.page.getByLabel(`Level ${i + 1}`, { exact: true }).fill(level);
    }
    await this.page.getByRole("button", { name: "Save", exact: true }).click();
    await this.page.getByTestId("competency").filter({ hasText: name }).waitFor();
  }

  async chooseRole(roleId: string) {
    await this.page.locator("#competencyRole").selectOption(roleId);
  }

  async expectLevel(competency: string, level: number) {
    await this.page.getByLabel(`Level: ${competency}`).selectOption(String(level));
    await this.page.getByTestId("role-expectations-save").click();
    await this.page.getByText("Role expectations saved").waitFor();
  }
}
