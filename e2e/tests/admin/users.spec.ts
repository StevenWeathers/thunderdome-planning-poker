import { expect, test } from "@fixtures/user-sessions";
import { AdminUsersPage } from "@fixtures/admin/users-page";

test.describe("The Admin Users Page", { tag: ["@administration", "@user"] }, () => {
  test.describe("Unauthenticated user", { tag: ["@unauthenticated"] }, () => {
    test("redirects to login", async ({ page }) => {
      const adminPage = new AdminUsersPage(page);

      await adminPage.goto();

      const loginForm = adminPage.page.locator('form[name="login"]');
      await expect(loginForm).toBeVisible();
    });
  });

  test.describe("Guest user", { tag: ["@guest"] }, () => {
    test("redirects to landing", async ({ guestPage }) => {
      const adminPage = new AdminUsersPage(guestPage.page);

      await adminPage.goto();

      const title = adminPage.page.locator("h1 + p");
      await expect(title).toHaveText(
        "Transform your agile ceremonies from time-wasters into team-builders. Get the tools that make Planning Poker, retrospectives, and story mapping actually work for remote and in-person teams.",
      );
    });
  });

  test.describe("Non Admin Registered User", { tag: ["@registered"] }, () => {
    test("redirects to landing", async ({ registeredPage }) => {
      const adminPage = new AdminUsersPage(registeredPage.page);

      await adminPage.goto();

      const title = adminPage.page.locator("h1 + p");
      await expect(title).toHaveText(
        "Transform your agile ceremonies from time-wasters into team-builders. Get the tools that make Planning Poker, retrospectives, and story mapping actually work for remote and in-person teams.",
      );
    });
  });

  test.describe("Admin User", { tag: ["@admin"] }, () => {
    test("loads Users page", async ({ adminPage }) => {
      const ap = new AdminUsersPage(adminPage.page);

      await ap.goto();

      const title = ap.page.locator('[data-testid="tablenav-title"]');
      await expect(title).toHaveText("Registered Users");
    });

    test("searches and filters, keeping both in the address", async ({ adminPage }) => {
      const page = adminPage.page;
      await page.goto("/admin/users?search=nobody-is-called-this&disabled=true");

      await expect(page.getByText("No users found")).toBeVisible();
      await page.getByRole("button", { name: "Clear search and filters" }).click();

      await expect(page).toHaveURL(/\/admin\/users$/);
      await page.getByRole("textbox", { name: "Name or email" }).fill("E2EADMIN");
      await page.keyboard.press("Enter");

      await expect(page).toHaveURL(/search=E2EADMIN/);
      await expect(page.locator("tbody tr").first()).toContainText(/e2eadmin/i);
    });
  });
});
