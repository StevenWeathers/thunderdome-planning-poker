import { Locator, Page } from "@playwright/test";

export class TeamCheckinPage {
  readonly page: Page;
  readonly previousDay: Locator;
  readonly nextDay: Locator;
  readonly datePicker: Locator;

  constructor(page: Page) {
    this.page = page;
    this.previousDay = page.getByRole("button", { name: "Previous day" });
    this.nextDay = page.getByRole("button", { name: "Next day" });
    this.datePicker = page.locator("#checkindate");
  }

  async goto(id) {
    await this.page.goto(`/team/${id}/checkin`);
  }

  async gotoOrg(orgId, teamId) {
    await this.page.goto(`/organization/${orgId}/team/${teamId}/checkin`);
  }

  async gotoOrgDept(orgId, deptId, teamId) {
    await this.page.goto(`/organization/${orgId}/department/${deptId}/team/${teamId}/checkin`);
  }
}
