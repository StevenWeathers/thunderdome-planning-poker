import { expect, test } from "@fixtures/test-setup";

test.describe("Connections API", { tag: ["@api", "@integration"] }, () => {
  test("refuses API keys, which can't reach a person's connections", async ({
    registeredApiUser,
  }) => {
    const { context, user } = registeredApiUser;

    for (const endpoint of [`users/${user.id}/connections`, "integration-providers"]) {
      const response = await context.get(endpoint);
      expect(response.status()).toBe(403);
      expect((await response.json()).error).toBe("API_KEY_NOT_ALLOWED");
    }

    const created = await context.post(`users/${user.id}/connections`, {
      data: {
        provider: "jira_data_center",
        address: "http://127.0.0.1:1",
        token: "token",
      },
    });
    expect(created.status()).toBe(403);
  });
});
