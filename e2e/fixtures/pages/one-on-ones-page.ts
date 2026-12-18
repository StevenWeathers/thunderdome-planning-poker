import { Locator, Page } from "@playwright/test";

export class OneOnOnesPage {
  readonly page: Page;
  readonly entries: Locator;
  readonly meeting: Locator;

  constructor(page: Page) {
    this.page = page;
    this.entries = page.getByTestId("one-on-one");
    this.meeting = page.getByTestId("one-on-one-meeting");
  }

  async goto() {
    await this.page.goto("/one-on-ones");
  }

  async start(organizationId: string, userId: string) {
    const organization = this.page.locator("#oneOnOneOrganization");
    await this.page.locator("#oneOnOnePerson").waitFor();
    if (await organization.isVisible()) await organization.selectOption(organizationId);
    await this.page.locator("#oneOnOnePerson").selectOption(userId);
    await this.page.getByTestId("one-on-one-start").click();
  }

  async addTopic(topic: string) {
    await this.meeting.getByLabel("New topic").fill(topic);
    await this.page.getByTestId("one-on-one-topic-add").click();
  }

  async addAction(action: string) {
    await this.meeting.getByLabel("New action").fill(action);
    await this.page.getByTestId("one-on-one-action-add").click();
  }

  async saveNote(note: string) {
    await this.meeting.getByLabel("My private note").fill(note);
    await this.page.getByTestId("one-on-one-note-save").click();
    await this.page.getByText("Note saved").waitFor();
  }
}
