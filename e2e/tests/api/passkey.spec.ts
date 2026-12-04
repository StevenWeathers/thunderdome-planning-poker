import { expect, test } from "@fixtures/test-setup";

test.describe("Passkey API", { tag: ["@api", "@user"] }, () => {
  test("anyone can start a login, which asks for a verified user", async ({ request }) => {
    const res = await request.post("/api/auth/passkey/login/begin");
    expect(res.status()).toBe(200);

    const { challengeId, options } = (await res.json()).data;
    expect(challengeId).toBeTruthy();
    expect(options.publicKey.challenge).toBeTruthy();
    expect(options.publicKey.userVerification).toBe("required");
  });

  test("a passkey that wasn't registered doesn't log in", async ({ request }) => {
    const begin = await (await request.post("/api/auth/passkey/login/begin")).json();

    const res = await request.post("/api/auth/passkey/login/finish", {
      data: { challengeId: begin.data.challengeId, credential: { id: "unknown" } },
    });
    expect(res.status()).toBe(401);
  });

  test("managing passkeys needs a signed in user", async ({ request }) => {
    expect((await request.get("/api/auth/passkeys")).status()).toBe(401);
    expect((await request.post("/api/auth/passkeys/register/begin")).status()).toBe(401);
  });

  test(
    "an API key can't manage passkeys, as they are a way to log in",
    { tag: "@registered" },
    async ({ registeredApiUser }) => {
      const { context } = registeredApiUser;

      expect((await context.get("auth/passkeys")).status()).toBe(403);
      expect((await context.post("auth/passkeys/register/begin")).status()).toBe(403);
      expect(
        (await context.delete("auth/passkeys/3b8e2a52-3a53-4d7e-bf5c-0f6c5f0e9a11")).status(),
      ).toBe(403);
    },
  );
});
