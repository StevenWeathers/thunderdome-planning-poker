import { Locator, Page } from "@playwright/test";

/** the onboarding checklists and templates of a team */
export class OnboardingPage {
  readonly page: Page;
  readonly templates: Locator;
  readonly checklists: Locator;

  constructor(page: Page) {
    this.page = page;
    this.templates = page.getByTestId("onboarding-template");
    this.checklists = page.getByTestId("onboarding-checklist");
  }

  async goto(teamId: string) {
    await this.page.goto(`/team/${teamId}/onboarding`);
  }

  /** makes a template with the steps, each text with the days until it is due */
  async addTemplate(name: string, steps: { text: string; days?: number }[]) {
    await this.page.getByTestId("onboarding-template-add").click();
    await this.page.getByLabel("Name", { exact: true }).fill(name);
    for (const [index, step] of steps.entries()) {
      await this.page.getByTestId("onboarding-step-add").click();
      await this.page.getByLabel(`Step ${index + 1}`, { exact: true }).fill(step.text);
      if (step.days) {
        await this.page.getByLabel(`Days until step ${index + 1} is due`).fill(String(step.days));
      }
    }
    await this.page.getByTestId("onboarding-template-save").click();
  }
}
