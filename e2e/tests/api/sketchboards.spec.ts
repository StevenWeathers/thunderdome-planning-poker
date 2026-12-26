import { expect, test } from "@fixtures/test-setup";

const element = {
  id: "a",
  type: "rect",
  x: 0,
  y: 0,
  w: 100,
  h: 60,
  angle: 0,
  z: 1,
  style: "sketchy",
};

test.describe("Sketchboards API", { tag: ["@api", "@sketchboard"] }, () => {
  test("creates, saves elements, renames and deletes", async ({ teamAdminApiUser }) => {
    const { context, user } = teamAdminApiUser;
    const team = await (
      await context.post(`users/${user.id}/teams`, { data: { name: "API sketch" } })
    ).json();
    const boards = `teams/${team.data.id}/sketchboards`;

    const made = await context.post(boards, { data: { name: "API board", description: "" } });
    expect(made.ok()).toBeTruthy();
    const id = (await made.json()).data.id;

    const saved = await context.patch(`${boards}/${id}/elements`, {
      data: { upsert: [element], remove: [] },
    });
    expect(saved.ok()).toBeTruthy();
    const read = await (await context.get(`${boards}/${id}`)).json();
    expect(read.data.elements).toMatchObject([{ id: "a", type: "rect" }]);

    const listed = await (await context.get(boards)).json();
    expect(listed.data).toContainEqual(expect.objectContaining({ id, elementCount: 1 }));

    for (const bad of [{ type: "video" }, { link: "javascript:alert(1)" }, { w: 1e9 }]) {
      const res = await context.patch(`${boards}/${id}/elements`, {
        data: { upsert: [{ ...element, ...bad }], remove: [] },
      });
      expect(res.status(), JSON.stringify(bad)).toBe(400);
    }
    expect(
      (await context.put(`${boards}/${id}/background`, { data: { background: "plaid" } })).status(),
    ).toBe(400);
    expect(
      (await context.put(`${boards}/${id}/background`, { data: { background: "gray" } })).ok(),
    ).toBeTruthy();
    expect(
      (await context.put(`${boards}/${id}`, { data: { name: "Renamed", description: "d" } })).ok(),
    ).toBeTruthy();
    expect((await context.delete(`${boards}/${id}`)).ok()).toBeTruthy();
    expect((await context.get(`${boards}/${id}`)).status()).toBe(404);
  });

  test("keeps other teams out", async ({ teamAdminApiUser, registeredApiUser }) => {
    const { context, user } = teamAdminApiUser;
    const team = await (
      await context.post(`users/${user.id}/teams`, { data: { name: "Private sketch" } })
    ).json();
    const boards = `teams/${team.data.id}/sketchboards`;
    const id = (
      await (await context.post(boards, { data: { name: "Ours", description: "" } })).json()
    ).data.id;

    for (const res of [
      await registeredApiUser.context.get(boards),
      await registeredApiUser.context.get(`${boards}/${id}`),
      await registeredApiUser.context.patch(`${boards}/${id}/elements`, {
        data: { upsert: [element], remove: [] },
      }),
      await registeredApiUser.context.delete(`${boards}/${id}`),
    ]) {
      expect(res.status()).toBe(403);
    }
  });
});

test.describe("Sketchboard organizing API", { tag: ["@api", "@sketchboard"] }, () => {
  test("keeps templates to admins and clones to where the person can draw", async ({
    teamAdminApiUser,
    registeredApiUser,
  }) => {
    const { context, user } = teamAdminApiUser;
    const team = await (
      await context.post(`users/${user.id}/teams`, { data: { name: "Organizing" } })
    ).json();
    const base = `teams/${team.data.id}`;
    const boards = `${base}/sketchboards`;
    const id = (
      await (await context.post(boards, { data: { name: "Ours", description: "" } })).json()
    ).data.id;

    for (const res of [
      await registeredApiUser.context.get(`${base}/sketchboard-labels`),
      await registeredApiUser.context.get(`${base}/sketchboard-templates`),
      await registeredApiUser.context.post(`${boards}/${id}/clone`, {
        data: { kind: "team", id: team.data.id },
      }),
    ]) {
      expect(res.status()).toBe(403);
    }

    const theirs = await (
      await registeredApiUser.context.post(`users/${registeredApiUser.user.id}/teams`, {
        data: { name: "Elsewhere" },
      })
    ).json();
    const refused = await context.post(`${boards}/${id}/clone`, {
      data: { kind: "team", id: theirs.data.id },
    });
    expect(refused.status()).toBe(400);

    const label = await context.post(`${base}/sketchboard-labels`, {
      data: { name: "A", color: "teal" },
    });
    expect(label.ok()).toBeTruthy();
    expect(
      (await context.post(`${base}/sketchboard-labels`, { data: { name: "a" } })).status(),
    ).toBe(409);
    expect(
      (
        await context.put(`${boards}/${id}/labels`, {
          data: { labelIds: [(await label.json()).data.id] },
        })
      ).ok(),
    ).toBeTruthy();
  });
});
