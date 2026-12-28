import { expect, test } from "@fixtures/test-setup";
import { LoginPage } from "@fixtures/pages/login-page";
import { uniqueSuffix } from "@fixtures/random";

// users seeded by createUser have this password
const password = "kentRules!";

const page1 = [
  '<mxCell id="v" value="Network" style="rounded=0;fillColor=#f5f5f5;" vertex="1" parent="1">',
  '<mxGeometry x="40" y="40" width="520" height="220" as="geometry"/></mxCell>',
  '<mxCell id="a" value="API" style="rounded=1;fillColor=#dae8fc;" vertex="1" parent="v">',
  '<mxGeometry x="40" y="80" width="140" height="70" as="geometry"/></mxCell>',
  '<mxCell id="d" value="Orders" style="shape=cylinder3;fillColor=#d5e8d4;" vertex="1" parent="v">',
  '<mxGeometry x="360" y="65" width="100" height="100" as="geometry"/></mxCell>',
  '<mxCell id="e" value="reads" style="edgeStyle=orthogonalEdgeStyle;" edge="1" parent="1" source="a" target="d">',
  '<mxGeometry relative="1" as="geometry"/></mxCell>',
].join("");

const model = (cells: string) =>
  `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>${cells}</root></mxGraphModel>`;

const file = `<mxfile><diagram name="Web">${model(page1)}</diagram><diagram name="Jobs">${model(
  '<mxCell id="j" value="Worker" vertex="1" parent="1"><mxGeometry width="140" height="70" as="geometry"/></mxCell>',
)}</diagram></mxfile>`;

test.describe("Diagram from draw.io", { tag: ["@project"] }, () => {
  test("makes a diagram of each page", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `d${uniqueSuffix()}`;
    const user = await seeder.createUser(`DD ${run}`, `drawio-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [user.id]);
    const team = await seeder.createUserTeam(`Drawio Team ${run}`, user.id);
    const { rows } = await pool.query(
      `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('DIO', $1, $2) RETURNING id`,
      [`Drawio ${run}`, team.id],
    );

    const login = new LoginPage(page);
    await login.goto();
    await login.login(user.email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");

    await page.goto(`/projects/${rows[0].id}/diagrams`);
    await page.getByTestId("diagram-import-open").click();
    await page.getByTestId("diagram-drawio-open").click();
    await page.getByTestId("diagram-drawio-file").setInputFiles({
      name: "Architecture.drawio",
      mimeType: "application/xml",
      buffer: Buffer.from(file),
    });
    await expect(page.getByTestId("diagram-drawio-preview")).toContainText(
      "Shapes: 3, connectors: 1",
    );
    await page.getByTestId("diagram-drawio-submit").click();

    await expect(page.getByText("Architecture - Web")).toBeVisible();
    await expect(page.getByText("Architecture - Jobs")).toBeVisible();
  });
});
