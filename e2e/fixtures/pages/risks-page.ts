import { Locator, Page } from "@playwright/test";

export class RisksPage {
  readonly page: Page;
  readonly rows: Locator;
  readonly detail: Locator;

  constructor(page: Page) {
    this.page = page;
    this.rows = page.getByTestId("risk-row");
    this.detail = page.getByTestId("risk-detail");
  }

  async gotoTeam(teamId: string) {
    await this.page.goto(`/team/${teamId}/risks`);
  }

  async gotoOrganization(organizationId: string) {
    await this.page.goto(`/organization/${organizationId}/risks`);
  }

  async ownedHereOnly() {
    await this.page.getByText("Owned here only").click();
  }

  async add(risk: {
    title: string;
    likelihood: number;
    impact: number;
    ownerId?: string;
    mitigationPlan?: string;
    label?: string;
  }) {
    await this.page.getByTestId("risk-add").click();
    await this.page.locator("#riskTitle").fill(risk.title);
    await this.page.locator("#riskLikelihood").selectOption(String(risk.likelihood));
    await this.page.locator("#riskImpact").selectOption(String(risk.impact));
    if (risk.ownerId) {
      await this.page.locator("#riskOwner").selectOption(risk.ownerId);
    }
    if (risk.mitigationPlan) {
      await this.page.locator("#riskMitigationPlan").fill(risk.mitigationPlan);
    }
    if (risk.label) {
      await this.page.getByRole("checkbox", { name: risk.label }).check();
    }
    await this.page.getByTestId("risk-save").click();
  }

  async watch() {
    await this.page.getByTestId("risk-watch").click();
  }

  async addLabel(name: string) {
    await this.page.getByTestId("risk-labels").click();
    await this.page.locator("#riskLabelName").fill(name);
    await this.page.getByRole("button", { name: "Add label" }).click();
    const manager = this.page.getByTestId("risk-label-manager");
    await manager.getByRole("button", { name: `Edit ${name}` }).waitFor();
    await this.page.keyboard.press("Escape");
    await manager.waitFor({ state: "hidden" });
  }

  async filterLabel(name: string) {
    await this.page.locator("#riskLabelFilter").selectOption({ label: name });
  }

  /** the exported CSV */
  async export() {
    const download = this.page.waitForEvent("download");
    await this.page.getByTestId("risk-export").click();
    const stream = await (await download).createReadStream();
    let text = "";
    for await (const chunk of stream) {
      text += chunk;
    }

    return text;
  }

  async importFile(csv: string) {
    await this.page.getByTestId("risk-import").click();
    await this.page.locator('input[type="file"]').setInputFiles({
      name: "risks.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(csv),
    });
    await this.page.getByTestId("risk-import-confirm").click();
  }

  async show(state: "open" | "closed" | "all") {
    await this.page.locator("#riskState").selectOption(state);
  }

  async openRisk(title: string) {
    await this.row(title).getByRole("button", { name: title }).click();
  }

  get closeButton() {
    return this.page.getByTestId("risk-close");
  }

  async close() {
    await this.closeButton.click();
  }

  async reopen() {
    await this.page.getByTestId("risk-reopen").click();
  }

  async move(target: { kind: "organization" | "department" | "team" | "project"; id: string }) {
    await this.page.getByTestId("risk-move").click();
    await this.page.locator("#riskMoveTo").selectOption(`${target.kind}:${target.id}`);
    await this.page.getByTestId("risk-move-confirm").click();
  }

  async linkWork(title: string) {
    await this.page.getByTestId("risk-item-add").click();
    await this.page.getByTestId("risk-item-candidate").filter({ hasText: title }).click();
  }

  async delete() {
    await this.page.getByTestId("risk-delete").click();
    await this.page.getByTestId("confirm-confirm").click();
  }

  get comments() {
    return this.detail.getByTestId("risk-comments");
  }

  async comment(text: string) {
    await this.comments.getByTestId("comment-add").click();
    await this.comments.getByRole("textbox").fill(text);
    await this.comments.getByRole("button", { name: "Post comment" }).click();
  }

  cell(likelihood: number, impact: number) {
    return this.page.getByTestId(`risk-cell-${likelihood}-${impact}`);
  }

  row(title: string) {
    return this.rows.filter({ hasText: title });
  }

  async closeDialog() {
    // a saved risk opens once the request answers, Escape before that would miss it
    await this.detail.waitFor();
    await this.page.keyboard.press("Escape");
    await this.detail.waitFor({ state: "hidden" });
  }
}
