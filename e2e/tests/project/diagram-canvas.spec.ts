import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Diagram canvas", { tag: ["@project"] }, () => {
  test("is pointed at, colored and gridded for everyone, and can take the whole window", async ({
    page,
    testDatabase,
  }) => {
    const { seeder, pool } = testDatabase;
    const run = `c${uniqueSuffix()}`;
    const user = await seeder.createUser(`DC ${run}`, `canvas-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Canvas Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('CNV', $1, $2) RETURNING id`,
      [`Canvas ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    const diagrams = `/api/projects/${rows[0].id}/diagrams`;
    const node = {
      id: "a",
      type: "rectangle",
      x: 0,
      y: 0,
      w: 160,
      h: 80,
      text: "Gateway",
      color: "default",
    };
    const made = await page.request.post(diagrams, {
      data: { name: "Request flow", data: { nodes: [node], edges: [] } },
    });
    const path = `/projects/${rows[0].id}/diagrams/${(await made.json()).data.id}`;
    await page.goto(path);
    const other = await page.context().newPage();
    await other.goto(path);
    // a tab that connects before the other has is only heard of at its next heartbeat
    await expect(page.getByTestId("diagram-follow")).toBeVisible({ timeout: 15000 });

    await page.getByRole("button", { name: "Canvas background" }).click();
    await page.getByRole("button", { name: "Blue", exact: true }).click();
    await page.getByRole("combobox", { name: "Grid" }).selectOption("lines");
    await page.getByRole("button", { name: "Grid color: Green" }).click();
    await expect(other.getByTestId("diagram-surface")).toHaveCSS(
      "background-color",
      "rgb(234, 243, 255)",
    );
    await expect(other.getByTestId("diagram-grid-lines")).toHaveAttribute("stroke", "#86efac");
    await page.reload();
    await expect(page.getByTestId("diagram-surface")).toHaveCSS(
      "background-color",
      "rgb(234, 243, 255)",
    );
    await expect(page.getByTestId("diagram-grid-lines")).toHaveCount(1);

    // the trail shows on the other's canvas, and fades from it
    const inked = () =>
      other.getByTestId("diagram-surface").evaluate((surface) => {
        const canvas = surface.querySelector("canvas")!;
        const { data } = canvas.getContext("2d")!.getImageData(0, 0, canvas.width, canvas.height);
        return data.some((value, i) => i % 4 === 3 && value > 0);
      });
    await expect(page.getByTestId("diagram-follow")).toBeVisible();
    await page.getByRole("button", { name: "Laser pointer" }).click();
    const box = (await page.getByTestId("diagram-laser").boundingBox())!;
    await expect(async () => {
      await page.mouse.move(box.x + 100, box.y + 100);
      await page.mouse.down();
      await page.mouse.move(box.x + 300, box.y + 220, { steps: 20 });
      await page.mouse.up();
      expect(await inked()).toBe(true);
    }).toPass();
    await expect.poll(inked).toBe(false);
    await page.keyboard.press("Escape");

    await page.getByRole("button", { name: "Full screen", exact: true }).click();
    const workspace = page.getByTestId("diagram-workspace");
    await expect
      .poll(async () => (await workspace.boundingBox())!.height)
      .toBe(page.viewportSize()!.height);
    await expect(page.getByTestId("diagram-status")).toBeVisible();
    // dialogs still show above it
    await page.getByTestId("diagram-comments").click();
    await page.getByTestId("diagram-actions").click();
    await page.getByTestId("diagram-details").click();
    await expect(page.getByRole("dialog")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await page.getByTestId("diagram-canvas").focus();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("button", { name: "Full screen", exact: true })).toBeVisible();
    await other.close();
  });
});
