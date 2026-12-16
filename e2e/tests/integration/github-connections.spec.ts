import { expect, test } from "@fixtures/integration-setup";
import { ConnectionsPage } from "@fixtures/pages/connections-page";

test.describe("GitHub connections", { tag: ["@integration"] }, () => {
  test("adds, tests and deletes a connection to GitHub Enterprise Server", async ({
    page,
    member,
    fakeGitHub,
  }) => {
    const connections = new ConnectionsPage(page);
    await connections.goto();
    await expect(page.getByText("No connections yet")).toBeVisible();

    // the address is that of github.com until another is typed
    await connections.addBtn.click();
    await expect(connections.allowUpdates).toBeVisible();
    await connections.tool.selectOption("github");
    await expect(connections.address).toHaveValue("https://github.com");
    await connections.address.fill(fakeGitHub.address);
    await connections.token.fill("wrong-token");
    await connections.save.click();
    // a token GitHub rejects isn't saved
    await expect(page.getByText("The tool rejected the access token")).toBeVisible();
    await connections.token.fill(fakeGitHub.token);
    await connections.save.click();

    const row = connections.rows.first();
    await expect(row).toContainText("Connected");
    await expect(row).toContainText("GitHub");
    await expect(row.getByTestId("connection-name")).toContainText("127.0.0.1");

    // what GitHub saw is the token, from the API of the site
    const verified = fakeGitHub.sent("GET", "/api/v3/user");
    expect(verified.at(-1)?.authorization).toBe(`Bearer ${fakeGitHub.token}`);

    // it only reads until updates are allowed, which sending estimates needs
    await expect(row.getByTestId("connection-access")).toHaveText("Read only");
    await row.getByTestId("connection-write").click();
    await expect(row.getByTestId("connection-access")).toHaveText("Can update issues");
    await row.getByTestId("connection-write").click();
    await expect(row.getByTestId("connection-access")).toHaveText("Read only");

    await row.getByTestId("connection-test").click();
    await expect(page.getByText("Connected as octo")).toBeVisible();

    await row.getByTestId("connection-delete").click();
    await page.getByRole("button", { name: "Confirm Delete" }).click();
    await expect(page.getByText("No connections yet")).toBeVisible();
    const left = await page.request.get(`/api/users/${member.id}/connections`);
    expect((await left.json()).data).toEqual([]);
  });

  test("asks to reconnect once GitHub rejects the token", async ({
    page,
    githubConnection,
    fakeGitHub,
  }) => {
    const connections = new ConnectionsPage(page);
    await connections.goto();
    const row = connections.row(githubConnection.name);
    await expect(row).toContainText("Connected");

    fakeGitHub.token = "ghp_rotated";
    await row.getByTestId("connection-test").click();
    await expect(page.getByText("The tool rejected the access token")).toBeVisible();
    await expect(row).toContainText("Reconnect needed");

    await row.getByTestId("connection-replace").click();
    await connections.token.fill("ghp_rotated");
    await connections.save.click();
    await expect(row).toContainText("Connected");
    await expect(row).not.toContainText("Reconnect needed");
  });

  test("allows updates, which sending estimates needs", async ({ page, member, fakeGitHub }) => {
    const created = await page.request.post(`/api/users/${member.id}/connections`, {
      data: {
        provider: "github",
        name: "Writes",
        address: fakeGitHub.address,
        token: fakeGitHub.token,
        allowWrite: true,
      },
    });
    expect(created.ok()).toBe(true);
    expect((await created.json()).data.access).toBe("write");
  });

  test("refuses an address that isn't one", async ({ page, member }) => {
    const refused = await page.request.post(`/api/users/${member.id}/connections`, {
      data: { provider: "github", name: "Nowhere", address: "not an address", token: "x" },
    });
    expect(refused.ok()).toBe(false);
    const left = await page.request.get(`/api/users/${member.id}/connections`);
    expect((await left.json()).data).toEqual([]);
  });
});
