import { expect, test } from "@fixtures/integration-setup";
import { ConnectionsPage } from "@fixtures/pages/connections-page";

test.describe("Jira connections", { tag: ["@integration"] }, () => {
  test("adds, tests, allows updates to and deletes a connection", async ({
    page,
    member,
    fakeJira,
  }) => {
    const connections = new ConnectionsPage(page);
    await connections.goto();
    await expect(page.getByText("No connections yet")).toBeVisible();

    // a token Jira rejects isn't saved
    await connections.add(fakeJira.address, "wrong-token");
    await expect(page.getByText("The tool rejected the access token")).toBeVisible();
    await connections.token.fill(fakeJira.token);
    await connections.save.click();

    const row = connections.rows.first();
    await expect(row).toContainText("Connected");
    await expect(row.getByTestId("connection-access")).toHaveText("Read only");
    // the address is the name when none is given
    await expect(row.getByTestId("connection-name")).toContainText("127.0.0.1");

    await row.getByTestId("connection-test").click();
    await expect(page.getByText("Connected as J Doe")).toBeVisible();

    await row.getByTestId("connection-write").click();
    await expect(row.getByTestId("connection-access")).toHaveText("Can update issues");
    await row.getByTestId("connection-write").click();
    await expect(row.getByTestId("connection-access")).toHaveText("Read only");

    await row.getByTestId("connection-delete").click();
    await page.getByRole("button", { name: "Confirm Delete" }).click();
    await expect(page.getByText("No connections yet")).toBeVisible();
    // nothing is left of it
    const left = await page.request.get(`/api/users/${member.id}/connections`);
    expect((await left.json()).data).toEqual([]);
  });

  test("asks to reconnect once Jira rejects the token, and a new one restores it", async ({
    page,
    connection,
    fakeJira,
  }) => {
    const connections = new ConnectionsPage(page);
    await connections.goto();
    const row = connections.row(connection.name);
    await expect(row).toContainText("Connected");

    fakeJira.token = "rotated-token";
    await row.getByTestId("connection-test").click();
    await expect(page.getByText("The tool rejected the access token")).toBeVisible();
    await expect(row).toContainText("Reconnect needed");

    // replacing it with one Jira doesn't accept keeps things as they were
    await row.getByTestId("connection-replace").click();
    await connections.token.fill("still-wrong");
    await connections.save.click();
    await expect(page.getByText("The tool rejected the access token").nth(1)).toBeVisible();

    await connections.token.fill("rotated-token");
    await connections.save.click();
    await expect(row).toContainText("Connected");
    await expect(row).not.toContainText("Reconnect needed");
  });
});
