import { expect, test, nodeAUrl, nodeBUrl } from "./fixtures";
import { RegisterPage } from "@fixtures/pages/register-page";
import { PokerGamePage } from "@fixtures/pages/poker-game-page";
import { uniqueSuffix } from "@fixtures/random";

test.describe("Removing a user across two instances", { tag: ["@cluster"] }, () => {
  test("disabling someone on one instance closes their sockets on the other", async ({
    registeredPage,
    browser,
    playwright,
  }) => {
    const game = await registeredPage.createPokerGame({
      name: "e2e cluster revoke",
      pointValuesAllowed: ["1", "2", "3"],
      pointAverageRounding: "ceil",
      plans: [],
      autoFinishVoting: false,
    });

    // a guest of their own, as a disabled user stays disabled, who joins the game from the first instance
    const context = await browser.newContext({ baseURL: nodeAUrl });
    const page = await context.newPage();
    const sockets: { closed: boolean }[] = [];
    page.on("websocket", (ws) => {
      const socket = { closed: false };
      sockets.push(socket);
      ws.on("close", () => (socket.closed = true));
    });
    await new PokerGamePage(page).goto(game.id);
    await new RegisterPage(page).createGuestUser(`E2E Cluster Guest ${uniqueSuffix()}`);
    await expect.poll(() => sockets.length).toBeGreaterThan(0);
    expect(sockets[0].closed).toBe(false);
    const guestId = (await (await page.request.get("/api/auth/user")).json()).data.id as string;

    // the administrator acts on the second instance, which isn't where the guest is connected
    const adminApi = await playwright.request.newContext({
      baseURL: nodeBUrl,
      storageState: "storage/adminStorageState.json",
    });
    const disabled = await adminApi.patch(`/api/admin/users/${guestId}/disable`);
    expect(disabled.ok()).toBeTruthy();

    await expect.poll(() => sockets[0].closed, { timeout: 15 * 1000 }).toBe(true);

    await adminApi.dispose();
    await context.close();
  });
});
