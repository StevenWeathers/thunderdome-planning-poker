import { expect, test } from "@fixtures/user-sessions";
import { setupDB } from "@fixtures/db/setup";
import { ThunderdomeSeeder } from "@fixtures/db/seeder";
import { RisksPage } from "@fixtures/pages/risks-page";
import { RetroPage } from "@fixtures/pages/retro-page";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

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

test.describe("Risk watching", { tag: ["@team", "@registered"] }, () => {
  test("someone watching a risk is told of comments on it", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const team = await registeredPage.createTeam("E2E RISK WATCH TEAM");
    const pool = setupDB();
    await new ThunderdomeSeeder(pool).addUserToTeam(verifiedPage.user.id, team.id);
    await pool.end();

    const author = new RisksPage(registeredPage.page);
    await author.gotoTeam(team.id);
    await author.add({ title: "Data centre floods", likelihood: 2, impact: 5 });
    await author.closeDialog();

    const watcher = new RisksPage(verifiedPage.page);
    await watcher.gotoTeam(team.id);
    await watcher.openRisk("Data centre floods");
    await watcher.watch();
    await expect(verifiedPage.page.getByRole("button", { name: "Stop watching" })).toBeVisible();
    await watcher.closeDialog();

    await author.openRisk("Data centre floods");
    await author.comment("Sandbags ordered");
    await expect(author.comments).toContainText("Sandbags ordered");

    await verifiedPage.page.reload();
    await verifiedPage.page.getByTestId("user-notifications").click();
    await expect(verifiedPage.page.getByRole("dialog", { name: "Notifications" })).toContainText(
      "commented on the risk Data centre floods",
    );
  });
});

test.describe("Risk labels and files", { tag: ["@team", "@registered"] }, () => {
  test("risks are labelled, filtered, exported and imported", async ({ registeredPage }) => {
    const team = await registeredPage.createTeam("E2E RISK LABEL TEAM");
    const risks = new RisksPage(registeredPage.page);
    await risks.gotoTeam(team.id);
    await risks.addLabel("Supplier");
    await risks.add({ title: "Vendor folds", likelihood: 3, impact: 4, label: "Supplier" });
    await risks.closeDialog();
    await risks.add({ title: "Lease ends", likelihood: 2, impact: 2 });
    await risks.closeDialog();

    await risks.filterLabel("Supplier");
    await expect(risks.rows).toHaveCount(1);
    await expect(risks.cell(2, 2)).toHaveText("");
    await risks.filterLabel("All labels");

    const exported = await risks.export();
    expect(exported).toContain("Vendor folds");
    expect(exported).toContain("Supplier");

    await risks.importFile(
      "Title,Likelihood,Impact,Labels\nKey rotation,4,4,Supplier\nNo rating,,1,\n",
    );
    await expect(registeredPage.page.getByText("1 risk imported.")).toBeVisible();
    await expect(registeredPage.page.getByTestId("risk-import-error")).toContainText("Likelihood");
    await registeredPage.page.keyboard.press("Escape");
    await expect(risks.row("Key rotation")).toContainText("Supplier");
  });
});

test.describe("Risks from sessions", { tag: ["@team", "@registered"] }, () => {
  test("a retro item becomes a risk that links back", async ({ registeredPage }) => {
    const page = registeredPage.page;
    const team = await registeredPage.createTeam("E2E RISK RETRO TEAM");
    const retro = await registeredPage.createRetro({
      retroName: "e2e risk retro",
      maxVotes: 3,
      brainstormVisibility: "visible",
    });
    const session = new RetroPage(page);
    await session.goto(retro.id);
    await session.retroPhaseBrainstormBtn.click();
    await session.retroNeedsImprovementInput.fill("Builds are flaky");
    await session.retroNeedsImprovementInput.press("Enter");

    await page.getByTestId("item-create-risk").click();
    await page.locator("#riskFromItemRegister").selectOption(`team:${team.id}`);
    await page.getByTestId("risk-from-item-save").click();
    await expect(page.locator("#riskFromItemRegister")).toBeHidden();

    const risks = new RisksPage(page);
    await risks.gotoTeam(team.id);
    await risks.openRisk("Builds are flaky");
    await expect(page.getByTestId("risk-origin").getByRole("link")).toHaveText("e2e risk retro");
  });

  test("a storyboard story becomes a risk whose link opens the story", async ({
    registeredPage,
  }) => {
    const page = registeredPage.page;
    const team = await registeredPage.createTeam("E2E RISK STORY TEAM");
    const { id } = await seedStoryboard(registeredPage, "e2e risk board", ["Card payments"]);
    await new StoryboardPage(page).goto(id);
    await page.getByTestId("column-story").click();
    await page.getByTestId("item-create-risk").click();
    await expect(page.locator("#riskFromItemTitle")).toHaveValue("Card payments");
    await page.locator("#riskFromItemRegister").selectOption(`team:${team.id}`);
    await page.getByTestId("risk-from-item-save").click();
    await expect(page.locator("#riskFromItemRegister")).toBeHidden();

    const risks = new RisksPage(page);
    await risks.gotoTeam(team.id);
    await risks.openRisk("Card payments");
    await page.getByTestId("risk-origin").getByRole("link").click();
    await expect(page).toHaveURL(new RegExp(`/storyboard/${id}`));
    await expect(page.getByTestId("item-create-risk")).toBeVisible();
  });
});
