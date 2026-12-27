import { expect, test } from "@fixtures/user-sessions";
import { setupDB } from "@fixtures/db/setup";
import { ThunderdomeSeeder } from "@fixtures/db/seeder";
import { RisksPage } from "@fixtures/pages/risks-page";

test.describe(
  "Risk register across an organization",
  { tag: ["@organization", "@registered"] },
  () => {
    test("a team's risk rolls up to the organization, and is moved there", async ({
      registeredPage,
    }) => {
      const pool = setupDB();
      const seeder = new ThunderdomeSeeder(pool);
      const { id: orgId } = await seeder.createOrganization(
        `E2E RISK ORG ${Date.now()}`,
        registeredPage.user.id,
      );
      const { id: teamId } = await seeder.createOrgTeam("E2E RISK ORG TEAM", orgId);
      await pool.end();

      const risks = new RisksPage(registeredPage.page);
      await risks.gotoTeam(teamId);
      await risks.add({ title: "Licence lapses", likelihood: 3, impact: 3 });
      await risks.closeDialog();

      await risks.gotoOrganization(orgId);
      await expect(
        risks.row("Licence lapses").getByRole("link", { name: "E2E RISK ORG TEAM" }),
      ).toBeVisible();
      await risks.ownedHereOnly();
      await expect(risks.rows).toHaveCount(0);

      await risks.gotoTeam(teamId);
      await risks.openRisk("Licence lapses");
      await risks.move({ kind: "organization", id: orgId });
      await expect(risks.rows).toHaveCount(0);

      await risks.gotoOrganization(orgId);
      await expect(risks.row("Licence lapses")).toBeVisible();
      await expect(risks.row("Licence lapses").getByRole("link")).toHaveCount(0);
    });
  },
);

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

    await risks.openRisk("Vendor slips");
    await risks.close();
    await expect(risks.detail).toContainText("Closed by");
    await risks.closeDialog();
    await expect(risks.rows).toHaveCount(1);

    await risks.show("closed");
    await risks.openRisk("Vendor slips");
    await risks.reopen();
    await expect(risks.closeButton).toBeVisible();
    await risks.delete();
    await risks.show("all");
    await expect(risks.rows).toHaveCount(1);
  });
});
