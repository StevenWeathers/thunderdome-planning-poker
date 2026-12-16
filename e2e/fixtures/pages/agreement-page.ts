import { Locator, Page } from "@playwright/test";

/** the working agreement of a team */
export class AgreementPage {
  readonly page: Page;
  readonly items: Locator;
  readonly titles: Locator;
  readonly save: Locator;
  readonly acknowledge: Locator;
  readonly acknowledgedCount: Locator;

  constructor(page: Page) {
    this.page = page;
    this.items = page.getByTestId("agreement-item");
    this.titles = page.getByTestId("agreement-title");
    this.save = page.getByTestId("agreement-save");
    this.acknowledge = page.getByTestId("agreement-acknowledge");
    this.acknowledgedCount = page.getByTestId("agreement-acknowledged-count");
  }

  async goto(teamId: string) {
    await this.page.goto(`/team/${teamId}/agreement`);
  }

  async startFromSet() {
    await this.page.getByTestId("agreement-start-set").click();
    await this.save.click();
  }
}
