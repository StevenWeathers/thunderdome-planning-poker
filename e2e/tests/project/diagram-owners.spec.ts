import { expect, test } from "@fixtures/test-setup";
import { diagramProject, signIn } from "@fixtures/pages/diagram-page";

test.describe("Diagrams of a team", { tag: ["@project"] }, () => {
  test("are drawn by its members, and moved into a project", async ({ page, testDatabase }) => {
    const { ann, projectId } = await diagramProject(testDatabase);
    const { rows } = await testDatabase.pool.query(
      "SELECT team_id, name FROM thunderdome.project WHERE id = $1",
      [projectId],
    );
    const teamId = rows[0].team_id as string;
    await signIn(page, ann.email);

    await page.goto(`/team/${teamId}/diagrams`);
    await page.getByTestId("diagram-create").click();
    await expect(page).toHaveURL(new RegExp(`/team/${teamId}/diagrams/[0-9a-f-]{36}$`));
    await expect(page.getByTestId("diagram-status")).toHaveText("Saved");
    const diagramId = page.url().split("/").pop()!;
    await page.getByTestId("diagram-name").fill("Team context");
    await page.getByTestId("diagram-name").blur();
    await expect(page.getByTestId("diagram-status")).toHaveText("Saved");

    // a link by its ID alone finds it wherever it is
    await page.goto(`/diagrams/${diagramId}`);
    await expect(page).toHaveURL(new RegExp(`/team/${teamId}/diagrams/${diagramId}$`));
    await expect(page.getByTestId("diagram-name")).toHaveValue("Team context");

    await page.goto(`/team/${teamId}/diagrams`);
    await page.getByRole("button", { name: "Move Team context" }).click();
    await page.getByTestId("diagram-transfer-target").selectOption(projectId);
    await page.getByTestId("diagram-transfer-submit").click();
    await expect(page.getByTestId("diagram-row")).toHaveCount(0);

    await page.goto(`/diagrams/${diagramId}`);
    await expect(page).toHaveURL(new RegExp(`/projects/${projectId}/diagrams/${diagramId}$`));
  });
});
