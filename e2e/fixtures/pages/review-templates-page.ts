import { Locator, Page } from "@playwright/test";

export class ReviewTemplatesPage {
  readonly page: Page;
  readonly templates: Locator;
  readonly builder: Locator;

  constructor(page: Page) {
    this.page = page;
    this.templates = page.getByTestId("review-template");
    this.builder = page.getByTestId("review-template-builder");
  }

  async goto(path: string) {
    await this.page.goto(`${path}/review-templates`);
  }

  async startFrom(starter: string) {
    await this.page.getByTestId(`review-starter-${starter}`).click();
  }

  async saveAs(name: string) {
    await this.builder.getByLabel("Template name").fill(name);
    await this.page.getByTestId("review-template-save").click();
  }
}
