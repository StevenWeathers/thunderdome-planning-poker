import { expect, test } from "@fixtures/user-sessions";

test.describe("Team digest", { tag: "@digest" }, () => {
  test.describe("Unauthenticated user", { tag: "@unauthenticated" }, () => {
    test("redirects to login", async ({ page }) => {
      await page.goto("/team/bbaf82ef-a2d3-4e9a-b824-5e56a03ac3aa/digest");

      await expect(page.locator('form[name="login"]')).toBeVisible();
    });
  });

  test.describe("Registered user", { tag: "@registered" }, () => {
    test("sees the team's check-ins in the digest", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E DIGEST TEAM");

      await page.goto(`/team/${team.id}/digest`);
      await expect(page.getByTestId("digest-view")).toBeVisible();
      await expect(page.getByTestId("digest-empty")).toBeVisible();

      const made = await page.request.post(`/api/teams/${team.id}/checkins`, {
        data: {
          checkinDate: new Date().toISOString().slice(0, 10),
          yesterday: "Reviewed the digest design",
          today: "Shipping the digest",
          blockers: "Waiting on a review",
          discuss: "",
          goalsMet: true,
        },
      });
      expect(made.status()).toBe(200);

      await page.reload();
      const checkin = page.getByTestId("digest-checkin");
      await expect(checkin).toContainText(registeredPage.user.name);
      await expect(checkin).toContainText("Waiting on a review");
      await expect(page.getByTestId("digest-checkin-summary")).toContainText(
        "1 check-ins, 1 with goals met, 1 with blockers",
      );
      await expect(page.getByTestId("digest-empty")).toHaveCount(0);

      await page.getByRole("button", { name: "Last week" }).click();
      await expect(checkin).toBeVisible();
    });

    test(
      "is open to the team's members only",
      { tag: "@api" },
      async ({ registeredPage, verifiedPage }) => {
        const team = await registeredPage.createTeam("E2E DIGEST PRIVATE TEAM");

        const own = await registeredPage.page.request.get(`/api/teams/${team.id}/digest`);
        expect(own.status()).toBe(200);
        expect((await own.json()).data.teamName).toBe("E2E DIGEST PRIVATE TEAM");
        expect(
          (
            await registeredPage.page.request.get(`/api/teams/${team.id}/digest?period=yearly`)
          ).status(),
        ).toBe(400);

        for (const path of ["digest", "digest/settings", "digest/me"]) {
          const outsider = await verifiedPage.page.request.get(`/api/teams/${team.id}/${path}`);
          expect(outsider.status()).toBe(403);
        }
        const schedule = await verifiedPage.page.request.put(
          `/api/teams/${team.id}/digest/settings`,
          {
            data: { enabled: true, weekdays: 2, sendHour: 9, timezone: "" },
          },
        );
        expect(schedule.status()).toBe(403);
      },
    );

    test("an admin schedules it and a member chooses how often", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E DIGEST SCHEDULE TEAM");
      await page.goto(`/team/${team.id}/digest`);

      // the email sections follow smtp.enabled, which CI leaves off
      const emailOn = await page.evaluate(() => (window as any).appConfig?.TeamDigests === true);
      if (!emailOn) {
        await expect(page.getByTestId("digest-schedule")).toHaveCount(0);
        await expect(page.getByTestId("digest-choice")).toHaveCount(0);
        const refused = await page.request.put(`/api/teams/${team.id}/digest/settings`, {
          data: { enabled: true, weekdays: 2, sendHour: 9, timezone: "" },
        });
        expect(refused.status()).toBe(400);
        return;
      }

      await page.getByLabel("Email this team a digest").check();
      await page.getByLabel("Sunday").check();
      await page.locator("#digest-hour").selectOption("9");
      const saved = page.waitForResponse(
        (res) => res.url().endsWith("/digest/settings") && res.request().method() === "PUT",
      );
      await page.getByTestId("digest-schedule-save").click();
      expect((await saved).ok()).toBeTruthy();

      const read = await page.request.get(`/api/teams/${team.id}/digest/settings`);
      expect((await read.json()).data).toMatchObject({ enabled: true, sendHour: 9, weekdays: 63 });

      await page.locator("#digest-frequency").selectOption("weekly");
      await expect
        .poll(
          async () =>
            (await (await page.request.get(`/api/teams/${team.id}/digest/me`)).json()).data
              .frequency,
        )
        .toBe("weekly");
    });
  });
});
