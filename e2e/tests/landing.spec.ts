import { expect, test } from "@playwright/test";

test.beforeEach(async ({ page }) => {
  await page.goto("/");
});

test("Landing Page", { tag: "@landing" }, async ({ page }) => {
  const title = page.locator("h1 + p");
  await expect(title).toHaveText(
    "Transform your agile ceremonies from time-wasters into team-builders. Get the tools that make planning poker, retrospectives, and story mapping actually work for remote and in-person teams.",
  );
});

test(
  "Teams landing page is public and linked from the landing page",
  { tag: "@landing" },
  async ({ page }) => {
    await page.getByTestId("landing-teams-link").getByRole("link").click();

    await expect(page).toHaveURL(/\/for-teams$/);
    await expect(
      page.getByRole("heading", {
        level: 1,
        name: "One Arena for Every Team in Your Organization",
      }),
    ).toBeVisible();
    await expect(page.getByRole("heading", { name: "Find the Right Person Fast" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Create Your Team" })).toHaveAttribute(
      "href",
      "/register",
    );
  },
);
