import { Locator, Page } from "@playwright/test";

type ProfileTab = "profile" | "directory" | "notifications" | "connections" | "security";

export class ProfilePage {
  readonly page: Page;
  readonly details: Locator;
  readonly editButton: Locator;

  constructor(page: Page) {
    this.page = page;
    this.details = page.getByTestId("profile-details");
    this.editButton = page.getByTestId("profile-edit");
  }

  /** opens the profile, on the tab given */
  async goto(tab: ProfileTab = "profile") {
    await this.page.goto(tab === "profile" ? "/profile" : `/profile?tab=${tab}`);
  }

  tab(tab: ProfileTab) {
    return this.page.getByTestId(`profile-tab-${tab}`);
  }

  /** opens the form that changes the profile details */
  async edit() {
    await this.editButton.click();
  }
}
