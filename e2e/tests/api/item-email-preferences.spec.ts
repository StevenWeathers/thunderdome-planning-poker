import { expect, test } from "@fixtures/test-setup";

test.describe("Work item email preferences API", { tag: ["@api", "@user", "@registered"] }, () => {
  test("defaults to everything, and saves what the user chooses", async ({ registeredApiUser }) => {
    const { context, user } = registeredApiUser;
    const endpoint = `users/${user.id}/notifications/email-preferences`;

    const initial = await context.get(endpoint);
    expect(initial.status()).toBe(200);
    expect((await initial.json()).data).toEqual({
      assigned: true,
      mentioned: true,
      watched: true,
      replies: true,
      roadmaps: true,
      wiki: true,
      wikiAutoWatch: true,
      retros: true,
      sprintReviews: true,
      digests: true,
    });

    const chosen = {
      assigned: false,
      mentioned: true,
      watched: false,
      replies: true,
      roadmaps: false,
      wiki: false,
      wikiAutoWatch: false,
      retros: false,
      sprintReviews: false,
      digests: false,
    };
    const saved = await context.put(endpoint, { data: chosen });
    expect(saved.status()).toBe(200);

    const after = await context.get(endpoint);
    expect((await after.json()).data).toEqual(chosen);

    // a client that doesn't know the roadmaps, wiki, retros, Sprint Reviews or digests choices leaves them on
    const older = await context.put(endpoint, {
      data: { assigned: true, mentioned: true, watched: true, replies: true },
    });
    expect((await older.json()).data).toMatchObject({
      roadmaps: true,
      wiki: true,
      wikiAutoWatch: true,
      retros: true,
      sprintReviews: true,
      digests: true,
    });

    // leave the user as found, as the others share it
    await context.put(endpoint, {
      data: {
        assigned: true,
        mentioned: true,
        watched: true,
        replies: true,
        roadmaps: true,
        wiki: true,
        wikiAutoWatch: true,
        retros: true,
        sprintReviews: true,
        digests: true,
      },
    });
  });

  test("refuses to read or change another user's preferences", async ({
    registeredApiUser,
    adminApiUser,
  }) => {
    const endpoint = `users/${adminApiUser.user.id}/notifications/email-preferences`;

    expect((await registeredApiUser.context.get(endpoint)).status()).toBe(403);
    expect(
      (
        await registeredApiUser.context.put(endpoint, {
          data: { assigned: false, mentioned: false, watched: false, replies: false },
        })
      ).status(),
    ).toBe(403);
  });
});
