import { expect, test } from "@fixtures/test-setup";

test.describe("2FA setup API", { tag: ["@api", "@user"] }, () => {
  test("setting up 2FA needs a signed in user", async ({ request }) => {
    expect((await request.post("/api/auth/mfa/setup/generate")).status()).toBe(401);
    expect((await request.post("/api/auth/mfa/setup/validate")).status()).toBe(401);
  });

  test(
    "an API key can't set up 2FA, as it would lock the owner out",
    { tag: "@registered" },
    async ({ registeredApiUser }) => {
      const { context } = registeredApiUser;

      expect((await context.post("auth/mfa/setup/generate")).status()).toBe(403);
      expect(
        (
          await context.post("auth/mfa/setup/validate", {
            data: { secret: "x", passcode: "123456", password: "x" },
          })
        ).status(),
      ).toBe(403);
    },
  );
});
