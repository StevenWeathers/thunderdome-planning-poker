import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { ProjectIncidentsPage } from "@fixtures/pages/project-incidents-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Project incidents", { tag: ["@project"] }, () => {
  test("tracks an incident from detection to a postmortem and reports on it", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `n${uniqueSuffix()}`;
    const user = await seeder.createUser(`IN ${run}`, `incidents-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const org = await seeder.createOrganization(`Incidents Org ${run}`, user.id);
    const team = await seeder.createOrgTeam(`Incidents Team ${run}`, org.id);
    await seeder.addUserToTeam(user.id, team.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('OPS', $1, $2) RETURNING id`,
      [`Ops ${run}`, team.id],
    );
    const projectId = rows[0].id;
    // the service the incident affects, which the project works on
    const service = await pool.query(
      `INSERT INTO thunderdome.catalog_service (name, team_id) VALUES ('Checkout', $1) RETURNING id`,
      [team.id],
    );
    await pool.query(
      `INSERT INTO thunderdome.catalog_service_project (service_id, project_id) VALUES ($1, $2)`,
      [service.rows[0].id, projectId],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Checkout is down", { type: "Incident" });

    // an incident is numbered with its own prefix and starts as being investigated
    await expect(items.row("Checkout is down")).toContainText("INC-1");
    await expect(items.row("Checkout is down")).toContainText("Investigating");

    await items.openPage("Checkout is down");
    const incident = page.getByTestId("item-incident");
    await expect(incident).toBeVisible();
    await expect(page.getByTestId("incident-time-to-resolve")).toHaveText("Open");

    await page.getByTestId("incident-severity").selectOption({ label: "SEV1 · Critical" });
    await expect(page.getByTestId("incident-severity")).toHaveValue("sev1");
    await incident.getByRole("checkbox", { name: "Checkout" }).check();
    await expect(incident.getByRole("checkbox", { name: "Checkout" })).toBeChecked();

    // the timeline keeps notes with the time they happened
    await page.getByTestId("incident-event-note").fill("Paged the on call");
    await page.getByTestId("incident-event-add").click();
    await expect(page.getByTestId("incident-event")).toContainText("Paged the on call");

    // moving the item to resolved resolves the incident
    const status = page.getByTestId("item-status");
    await status.selectOption({ label: "Resolved" });
    await expect(status.locator("option:checked")).toHaveText("Resolved");
    await expect(page.getByTestId("incident-time-to-resolve")).not.toHaveText("Open");

    // the postmortem is a wiki page made from the incident, linked both ways
    await page.getByTestId("incident-postmortem-create").click();
    const link = page.getByTestId("incident-postmortem-link");
    await expect(link).toHaveText("Postmortem: Checkout is down");
    await expect(page.getByTestId("item-wiki-pages")).toContainText("Postmortem: Checkout is down");

    // and its action items are work items
    await page.getByPlaceholder("Add a canary to checkout deploys").fill("Add a canary to deploys");
    await page.getByTestId("incident-action-add").click();
    await expect(page.getByTestId("incident-action")).toContainText("Add a canary to deploys");

    await link.click();
    await expect(
      page.getByRole("heading", { name: "Postmortem: Checkout is down" }).first(),
    ).toBeVisible();
    await expect(page.getByText("Paged the on call").first()).toBeVisible();
    await expect(page.getByText("blameless").first()).toBeVisible();

    const report = new ProjectIncidentsPage(page);
    await report.goto(projectId);
    await expect(report.stat("total")).toHaveText("1");
    await expect(report.stat("open")).toHaveText("0");
    await expect(report.severity("sev1")).toContainText("1");
    await expect(report.rows).toHaveCount(1);
    await expect(report.rows).toContainText("INC-1 Checkout is down");
    await expect(report.rows.getByRole("link", { name: /INC-1/ })).toBeVisible();
  });
});
