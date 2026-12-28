import { readFile } from "node:fs/promises";

import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

test.describe("Diagram from Mermaid and to SQL", { tag: ["@project"] }, () => {
  test("draws a data model and writes it as SQL", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `m${uniqueSuffix()}`;
    const user = await seeder.createUser(`DM ${run}`, `mermaid-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Mermaid Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('MMD', $1, $2) RETURNING id`,
      [`Mermaid ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/projects/${rows[0].id}/diagrams`);
    await page.getByTestId("diagram-import-open").click();
    await page.getByTestId("diagram-mermaid-open").click();
    await page
      .getByTestId("diagram-mermaid-text")
      .fill(
        [
          "erDiagram",
          "  customers ||--o{ orders : places",
          "  customers {",
          "    uuid id PK",
          "  }",
          "  orders {",
          "    int id PK",
          "    uuid customers_id FK",
          "  }",
        ].join("\n"),
      );
    await page.getByTestId("diagram-mermaid-submit").click();
    await expect(page.getByTestId("diagram-mermaid-preview")).toContainText("Shapes to add: 2");
    await page.getByTestId("diagram-mermaid-submit").click();
    await expect(page.getByTestId("diagram-actions")).toBeVisible();

    await page.getByTestId("diagram-actions").click();
    await page.getByTestId("diagram-mermaid-add").click();
    await page.getByTestId("diagram-mermaid-text").fill("flowchart LR\n  api[API] --> orders");
    await page.getByTestId("diagram-mermaid-submit").click();
    await expect(page.getByTestId("diagram-mermaid-preview")).toContainText("Shapes to add: 1");
    await page.getByTestId("diagram-mermaid-submit").click();
    await expect(page.getByTestId("diagram-mermaid")).toHaveCount(0);

    await page.getByTestId("diagram-actions").click();
    await page.getByTestId("diagram-ddl-export").click();
    await page.getByTestId("diagram-ddl-submit").click();
    // the one column marked FK is the key of the one connector
    await expect(page.getByTestId("diagram-ddl-script")).toHaveValue(
      /ALTER TABLE "orders" ADD FOREIGN KEY \("customers_id"\) REFERENCES "customers" \("id"\);/,
    );
    const downloading = page.waitForEvent("download");
    await page.getByTestId("diagram-ddl-submit").click();
    const download = await downloading;
    expect(download.suggestedFilename()).toBe("Mermaid diagram.sql");
    expect(await readFile(await download.path(), "utf8")).toContain('CREATE TABLE "customers"');
  });
});
