import { expect, test } from "@fixtures/user-sessions";

test.describe("Left navigation", { tag: ["@team", "@navigation"] }, () => {
  test(
    "moves between sections, names the team, and remembers a collapsed section",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E NAV TEAM");

      await page.goto(`/team/${team.id}`);
      await expect(page.getByTestId("nav-scope-name")).toHaveText("E2E NAV TEAM");

      const nav = page.getByTestId("team-nav");
      await expect(nav.getByRole("button", { name: "Overview" })).toBeVisible();
      await expect(nav.getByRole("button", { name: "People" })).toBeVisible();

      // the page the user is on is marked
      await expect(nav.getByRole("link", { name: "Team", exact: true })).toHaveAttribute(
        "aria-current",
        "page",
      );

      await nav.getByRole("link", { name: "Users" }).click();
      await expect(page).toHaveURL(new RegExp(`/team/${team.id}/users$`));
      await expect(nav.getByRole("link", { name: "Users" })).toHaveAttribute(
        "aria-current",
        "page",
      );

      // a collapsed section stays collapsed after a reload, except for the page the user is on
      await nav.getByRole("button", { name: "Settings" }).click();
      await expect(nav.getByRole("link", { name: "Settings" })).toHaveCount(0);
      await page.reload();
      await expect(nav.getByRole("button", { name: "Settings" })).toHaveAttribute(
        "aria-expanded",
        "false",
      );
      await expect(nav.getByRole("link", { name: "Settings" })).toHaveCount(0);
    },
  );

  test(
    "shrinks to a rail of icons on a large screen",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E NAV RAIL TEAM");

      await page.setViewportSize({ width: 1280, height: 800 });
      await page.goto(`/team/${team.id}`);
      await page.getByRole("button", { name: "Collapse navigation" }).click();

      await expect(page.getByTestId("nav-scope-name")).toHaveCount(0);
      await expect(
        page.getByTestId("team-nav").getByRole("link", { name: "Users" }),
      ).toHaveAttribute("title", "Users");
    },
  );

  test(
    "opens as a drawer on a small screen",
    { tag: ["@registered"] },
    async ({ registeredPage }) => {
      const page = registeredPage.page;
      const team = await registeredPage.createTeam("E2E NAV DRAWER TEAM");

      await page.setViewportSize({ width: 390, height: 800 });
      await page.goto(`/team/${team.id}`);

      await expect(page.getByRole("dialog")).toHaveCount(0);
      await page.getByRole("button", { name: "Open navigation menu" }).click();

      const drawer = page.getByRole("dialog", { name: "Navigation" });
      await expect(drawer).toBeVisible();
      await drawer.getByRole("link", { name: "Users" }).click();

      await expect(page).toHaveURL(new RegExp(`/team/${team.id}/users$`));
      await expect(page.getByRole("dialog")).toHaveCount(0);

      await page.getByRole("button", { name: "Open navigation menu" }).click();
      await page.keyboard.press("Escape");
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
  );
});
