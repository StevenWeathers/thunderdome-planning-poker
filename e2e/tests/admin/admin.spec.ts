import { expect, test } from "@fixtures/user-sessions";
import { AdminPage } from "@fixtures/admin/admin-page";

test.describe("Admin page", { tag: ["@administration"] }, () => {
  test.describe("Unauthenticated user", { tag: ["@unauthenticated"] }, () => {
    test("redirects to login", async ({ page }) => {
      const adminPage = new AdminPage(page);

      await adminPage.goto();

      const loginForm = adminPage.page.locator('form[name="login"]');
      await expect(loginForm).toBeVisible();
    });
  });

  test.describe("Guest user", { tag: ["@guest"] }, () => {
    test("redirects to landing", async ({ guestPage }) => {
      const adminPage = new AdminPage(guestPage.page);

      await adminPage.goto();

      const title = adminPage.page.locator("h1 + p");
      await expect(title).toHaveText(
        "Transform your agile ceremonies from time-wasters into team-builders. Get the tools that make Planning Poker, retrospectives, Sprint Reviews, and story mapping actually work for remote and in-person teams.",
      );
    });
  });

  test.describe("Non Admin Registered User", { tag: ["@registered"] }, () => {
    test("redirects to landing", async ({ registeredPage }) => {
      const adminPage = new AdminPage(registeredPage.page);

      await adminPage.goto();

      const title = adminPage.page.locator("h1 + p");
      await expect(title).toHaveText(
        "Transform your agile ceremonies from time-wasters into team-builders. Get the tools that make Planning Poker, retrospectives, Sprint Reviews, and story mapping actually work for remote and in-person teams.",
      );
    });
  });

  test.describe("Admin User", { tag: ["@admin"] }, () => {
    test("loads admin page", async ({ adminPage }) => {
      const ap = new AdminPage(adminPage.page);

      await ap.goto();

      // admin nav items are present, grouped by section
      const nav = ap.page.locator('[data-testid="admin-nav-item"]');
      for (const label of [
        "Admin",
        "Statistics",
        "Support Tickets",
        "Alerts",
        "Projects",
        "Planning Poker",
        "Retrospectives",
        "Story Mapping",
        "Organizations",
        "Organization SSO",
        "Teams",
        "Users",
        "API Keys",
      ]) {
        await expect(nav.filter({ hasText: new RegExp(`^\\s*${label}\\s*$`) })).toHaveCount(1);
      }
    });

    test("leads with what needs attention", async ({ adminPage }) => {
      const ap = new AdminPage(adminPage.page);

      await ap.goto();

      await expect(ap.page.getByRole("heading", { name: "Needs attention" })).toBeVisible();
      await expect(ap.page.getByTestId("headline-active")).toBeVisible();
      await expect(ap.page.getByTestId("headline-teamCount")).toBeVisible();
    });

    test("shows the project, knowledge and planning stats", async ({ adminPage }) => {
      await adminPage.page.goto("/admin/statistics");

      await adminPage.page.getByRole("button", { name: "Projects", exact: true }).click();
      for (const title of ["Knowledge", "Planning", "Last 30 Days"]) {
        await expect(
          adminPage.page
            .locator("#statistics-projects")
            .getByRole("heading", { name: title, exact: true }),
        ).toBeVisible();
      }
      await expect(adminPage.page.getByText("Wiki Pages", { exact: true })).toBeVisible();
    });
  });
});
