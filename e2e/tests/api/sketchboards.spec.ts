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
