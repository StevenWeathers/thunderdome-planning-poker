import { expect, test } from "@fixtures/user-sessions";
import { RisksPage } from "@fixtures/pages/risks-page";

test.describe("Risk register", { tag: ["@team", "@registered"] }, () => {
  test("a risk is scored, found through the heat map, closed and reopened, and deleted", async ({
    registeredPage,
  }) => {
    const team = await registeredPage.createTeam("E2E RISK TEAM");
    const risks = new RisksPage(registeredPage.page);
    await risks.gotoTeam(team.id);

    await risks.add({
      title: "Vendor slips",
      likelihood: 4,
      impact: 5,
      ownerId: registeredPage.user.id,
    });
    await expect(risks.detail).toContainText("High · 20");
    await risks.closeDialog();
    await risks.add({ title: "Office move", likelihood: 2, impact: 2 });
    await expect(risks.detail).toContainText("Low · 4");
    await risks.closeDialog();

    await expect(risks.rows).toHaveCount(2);
    await risks.cell(2, 2).click();
    await expect(risks.rows).toHaveCount(1);
    await risks.cell(2, 2).click();

    await risks.row("Vendor slips").getByRole("button", { name: "Vendor slips" }).click();
    await registeredPage.page.getByTestId("risk-close").click();
    await expect(risks.detail).toContainText("Closed by");
    await risks.closeDialog();
    await expect(risks.rows).toHaveCount(1);

    await registeredPage.page.locator("#riskState").selectOption("closed");
    await risks.row("Vendor slips").getByRole("button", { name: "Vendor slips" }).click();
    await registeredPage.page.getByTestId("risk-reopen").click();
    await expect(registeredPage.page.getByTestId("risk-close")).toBeVisible();
    await registeredPage.page.getByTestId("risk-delete").click();
    await registeredPage.page.getByTestId("confirm-confirm").click();
    await registeredPage.page.locator("#riskState").selectOption("all");
    await expect(risks.rows).toHaveCount(1);
  });
});
