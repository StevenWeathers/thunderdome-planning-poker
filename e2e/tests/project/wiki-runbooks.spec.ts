import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";
import { ProjectWikiPage } from "@fixtures/pages/project-wiki-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Wiki runbooks", { tag: ["@project"] }, () => {
  test("a runbook is made from the template, tied to a service and an incident, and followed without changing the page", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `r${uniqueSuffix()}`;
    const owner = await seeder.createUser(`runbooker ${run}`, `runbooker-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [owner.id]);
    const team = await seeder.createUserTeam(`Runbooks Team ${run}`, owner.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RUN', $1, $2) RETURNING id`,
      [`Runbooks ${run}`, team.id],
    );
    const projectId = rows[0].id;
    // the service the runbook is for, which the project works on
    const service = await pool.query(
      `INSERT INTO thunderdome.catalog_service (name, team_id) VALUES ('Checkout', $1) RETURNING id`,
      [team.id],
    );
    const serviceId = service.rows[0].id;
    await pool.query(
      `INSERT INTO thunderdome.catalog_service_project (service_id, project_id) VALUES ($1, $2)`,
      [serviceId, projectId],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(owner.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const wiki = new ProjectWikiPage(page);
    const title = `Restart checkout ${run}`;
    await wiki.goto(projectId);

    // the template has the sections of a runbook, and the page is made one when saved
    await page.getByTestId("wiki-template-select").selectOption({ label: "Runbook" });
    await expect(wiki.bodyField).toContainText("When to use");
    await expect(wiki.bodyField).toContainText("Rollback");
    await wiki.titleField.fill(title);
    await wiki.saveButton.click();
    await expect(wiki.title).toHaveText(title);
    await expect(page.getByTestId("wiki-runbook")).toContainText("Never tested");

    // its severity and the service it is for are properties of the runbook
    await page.getByTestId("wiki-runbook-edit").click();
    await page.getByTestId("wiki-runbook-severity-input").selectOption("sev2");
    await page.getByRole("checkbox", { name: "Checkout" }).check();
    await page.getByTestId("wiki-runbook-save").click();
    await expect(page.getByTestId("wiki-runbook-severity")).toContainText("SEV2");
    await expect(page.getByTestId("wiki-runbook-service")).toHaveText("Checkout");

    // steps are ticked off while following it, which is kept in the browser and not in the page
    const step = wiki.body.locator('li[role="checkbox"]').first();
    await expect(step).toHaveAttribute("aria-checked", "false");
    await step.click();
    await expect(step).toHaveAttribute("aria-checked", "true");
    await expect(page.getByTestId("wiki-runbook-progress")).toContainText("1 of 1 steps done");
    await page.reload();
    await expect(wiki.body.locator('li[role="checkbox"]').first()).toHaveAttribute(
      "aria-checked",
      "true",
    );
    await page.getByTestId("wiki-runbook-reset").click();
    await expect(wiki.body.locator('li[role="checkbox"]').first()).toHaveAttribute(
      "aria-checked",
      "false",
    );

    // it is tested, which the list shows, narrowed by service
    await page.getByTestId("wiki-runbook-tested-today").click();
    await expect(page.getByTestId("wiki-runbook-tested")).toContainText("Tested");
    await page.getByTestId("wiki-runbooks-link").click();
    await expect(page.getByTestId("wiki-runbook-row")).toContainText(title);
    await expect(page.getByTestId("wiki-runbook-row")).toContainText("Checkout");
    await page.getByTestId("wiki-runbook-filter-service").selectOption({ label: "Checkout" });
    await expect(page.getByTestId("wiki-runbook-row")).toHaveCount(1);
    await page.getByTestId("wiki-runbook-filter-service").selectOption("none");
    await expect(page.getByTestId("wiki-runbook-none")).toBeVisible();
    await page.getByTestId("wiki-runbook-filter-service").selectOption("");

    // the service lists it on its side
    await page.goto(`/team/${team.id}/services/${serviceId}`);
    await expect(page.getByTestId("service-related-wiki-pages")).toContainText(title);
    await expect(page.getByTestId("service-runbook-detail")).toContainText("SEV2");

    // an incident links the runbook used, which the runbook then lists
    const items = new ProjectItemsPage(page);
    await items.goto(projectId);
    await items.create("Checkout is down", { type: "Incident" });
    await items.openPage("Checkout is down");
    await page.getByTestId("incident-runbook-select").selectOption({ label: title });
    await expect(page.getByTestId("incident-runbook")).toContainText(title);
    await page.getByTestId("incident-runbook-link").click();
    await expect(wiki.title).toHaveText(title);
    await expect(page.getByTestId("wiki-runbook-incidents")).toContainText("Checkout is down");
  });
});
