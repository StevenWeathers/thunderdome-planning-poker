import { expect, test } from "@fixtures/test-setup";
import { createBoard, signIn, teamMember } from "@fixtures/pages/sketchboard-page";
import { uniqueSuffix } from "@fixtures/random";

test.describe("Sketchboards", { tag: ["@sketchboard"] }, () => {
  test("are created, renamed and deleted by a team", async ({ page, testDatabase }) => {
    const { route } = await teamMember(page, testDatabase);
    await page.goto(route);
    await expect(page.getByTestId("sketchboards-none")).toBeVisible();

    await page.getByTestId("sketchboard-create").click();
    await page.getByLabel("Sketchboard Name").fill("Release plan");
    await page.getByTestId("sketchboard-save").click();
    await expect(page.getByTestId("sketchboard-canvas")).toBeVisible();
    await expect(page.locator("h1")).toContainText("Release plan");

    await page.goto(route);
    await page.getByRole("button", { name: "Edit Release plan" }).click();
    await page.getByLabel("Sketchboard Name").fill("Sprint plan");
    await page.getByTestId("sketchboard-save").click();
    await expect(page.getByTestId("sketchboard-card")).toContainText("Sprint plan");

    await page.getByRole("button", { name: "Delete Sprint plan" }).click();
    await page.getByTestId("confirm-confirm").click();
    await expect(page.getByTestId("sketchboards-none")).toBeVisible();
  });

  test("belong to organizations, departments and projects too", async ({ page, testDatabase }) => {
    const { seeder } = testDatabase;
    const run = `sb${uniqueSuffix()}`;
    const user = await seeder.createUser(`Own ${run}`, `own-${run}@thunderdome.dev`);
    const org = await seeder.createOrganization(`Org ${run}`, user.id);
    const department = await seeder.createDepartment(`Dept ${run}`, org.id);
    await seeder.addUserToDept(user.id, department.id, "ADMIN");
    const project = await seeder.createOrganizationProject("SKB", `Project ${run}`, org.id);
    await signIn(page, user.email);

    for (const [api, route] of [
      [`/api/organizations/${org.id}`, `/organization/${org.id}`],
      [
        `/api/organizations/${org.id}/departments/${department.id}`,
        `/organization/${org.id}/department/${department.id}`,
      ],
      [`/api/projects/${project.id}`, `/projects/${project.id}`],
    ]) {
      const id = await createBoard(page, `${api}/sketchboards`, "Ideas");
      await page.goto(`${route}/sketchboards`);
      await expect(page.getByTestId("sketchboard-card")).toContainText("Ideas");
      await page.goto(`${route}/sketchboards/${id}`);
      await expect(page.getByTestId("sketchboard-canvas")).toBeVisible();
    }
  });

  test("can only be looked at by a project's viewers", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `sb${uniqueSuffix()}`;
    const owner = await seeder.createUser(`Lead ${run}`, `lead-${run}@thunderdome.dev`);
    const viewer = await seeder.createUser(`Look ${run}`, `look-${run}@thunderdome.dev`);
    const org = await seeder.createOrganization(`Org ${run}`, owner.id);
    await seeder.addUserToOrg(viewer.id, org.id);
    const project = await seeder.createOrganizationProject("SKV", `Project ${run}`, org.id);
    await pool.query(
      `INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, 'VIEWER')
      ON CONFLICT (project_id, user_id) DO UPDATE SET role = 'VIEWER'`,
      [project.id, viewer.id],
    );
    const api = `/api/projects/${project.id}/sketchboards`;
    await signIn(page, owner.email);
    const id = await createBoard(page, api, "Plans");

    await page.context().clearCookies();
    await page.evaluate(() => localStorage.clear());
    await signIn(page, viewer.email);
    await page.goto(`/projects/${project.id}/sketchboards`);
    await expect(page.getByTestId("sketchboard-card")).toContainText("Plans");
    await expect(page.getByTestId("sketchboard-create")).toHaveCount(0);

    await page.goto(`/projects/${project.id}/sketchboards/${id}`);
    await expect(page.getByTestId("sketchboard-state")).toHaveText("View only");
    await expect(page.getByRole("button", { name: "Rectangle", exact: true })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Laser pointer", exact: true })).toBeVisible();
    const refused = await page.request.patch(`${api}/${id}/elements`, {
      data: { upsert: [], remove: ["a"] },
    });
    expect(refused.status()).toBe(403);
  });
});
