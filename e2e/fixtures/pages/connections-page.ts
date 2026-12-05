import { Locator, Page } from "@playwright/test";

/** the Connections section of the profile page's External Connections tab */
export class ConnectionsPage {
  readonly page: Page;
  readonly addBtn: Locator;
  readonly tool: Locator;
  readonly address: Locator;
  readonly token: Locator;
  readonly allowUpdates: Locator;
  readonly save: Locator;
  readonly rows: Locator;

  constructor(page: Page) {
    this.page = page;
    this.addBtn = page.getByTestId("connection-add");
    this.tool = page.getByLabel("Tool");
    this.address = page.getByLabel("Address");
    this.token = page.getByLabel("Access token");
    this.allowUpdates = page.getByText("Allow Thunderdome to update issues");
    this.save = page.getByTestId("connection-save");
    this.rows = page.getByTestId("connection");
  }

  async goto() {
    await this.page.goto("/profile?tab=connections");
  }

  row(name: string) {
    return this.rows.filter({ hasText: name });
  }

  /** adds a connection to a Jira Data Center, or to the tool given, through the form */
  async add(address: string, token: string, allowWrite = false, tool = "jira_data_center") {
    await this.addBtn.click();
    await this.tool.selectOption(tool);
    await this.address.fill(address);
    await this.token.fill(token);
    if (allowWrite) {
      await this.allowUpdates.click();
    }
    await this.save.click();
  }

  /** adds a connection through the API, as the signed in user */
  async createViaApi(
    userId: string,
    address: string,
    token: string,
    allowWrite: boolean,
    provider = "jira_data_center",
  ) {
    const res = await this.page.request.post(`/api/users/${userId}/connections`, {
      data: {
        provider,
        name: provider === "github" ? "Fake GitHub" : "Fake Jira",
        address,
        token,
        allowWrite,
      },
    });
    if (!res.ok()) {
      throw new Error(`creating the connection failed: ${res.status()} ${await res.text()}`);
    }

    return (await res.json()).data as { id: string; name: string };
  }
}
