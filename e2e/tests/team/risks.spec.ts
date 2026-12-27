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

test.describe("Risk register and work items", { tag: ["@team", "@registered"] }, () => {
  test("a risk links the work that reduces it, which shows the risk", async ({
    registeredPage,
  }) => {
    const page = registeredPage.page;
    const team = await registeredPage.createTeam("E2E RISK WORK TEAM");
    const pool = setupDB();
    const project = await new ThunderdomeSeeder(pool).createTeamProject(
      "RSK",
      `Risk work ${Date.now()}`,
      team.id,
    );
    await pool.end();
    const options = await page.request.get(`/api/projects/${project.id}/item-options`);
    const typeId = (await options.json()).data.types[0].id;
    const made = await page.request.post(`/api/projects/${project.id}/items`, {
      data: { title: "Add a fallback provider", typeId },
    });
    const itemId = (await made.json()).data.id;

    const risks = new RisksPage(page);
    await risks.gotoTeam(team.id);
    await risks.add({ title: "Provider outage", likelihood: 4, impact: 4 });
    await risks.linkWork("Add a fallback provider");
    await expect(risks.detail.getByRole("link", { name: /Add a fallback provider/ })).toBeVisible();

    await page.goto(`/projects/${project.id}/items/${itemId}`);
    await expect(page.getByTestId("item-risks")).toContainText("Provider outage");
  });
});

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

test.describe("Risk discussion", { tag: ["@team", "@registered"] }, () => {
  test("a risk is commented on", async ({ registeredPage }) => {
    const team = await registeredPage.createTeam("E2E RISK TALK TEAM");
    const risks = new RisksPage(registeredPage.page);
    await risks.gotoTeam(team.id);
    await risks.add({ title: "Key person leaves", likelihood: 3, impact: 4 });
    await risks.comment("Who can cover?");
    await expect(risks.comments).toContainText("Who can cover?");

    await risks.closeDialog();
    await risks.openRisk("Key person leaves");
    await expect(risks.comments).toContainText("Who can cover?");
  });
});
