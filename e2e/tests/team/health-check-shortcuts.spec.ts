import { expect, test } from "@fixtures/user-sessions";
import { HealthChecksPage } from "@fixtures/pages/health-checks-page";

test.describe(
  "Team Health Check keyboard shortcuts",
  { tag: ["@healthcheck", "@registered"] },
  () => {
    test("a health check is answered and its results read from the keyboard", async ({
      registeredPage,
    }) => {
      const team = await registeredPage.createTeam("E2E KEYBOARD HEALTH TEAM");
      const healthChecks = new HealthChecksPage(registeredPage.page);
      const page = healthChecks.page;
      await healthChecks.goto(team.id);
      await healthChecks.create("E2E Keyboard Health");

      const questions = page.locator("fieldset[data-healthcheck-stop]");
      await expect(questions.first()).toBeVisible();
      const count = await questions.count();

      // J moves to each question in turn, and 1 rates it
      for (let i = 0; i < count; i++) {
        await page.keyboard.press("j");
        await expect(questions.nth(i)).toBeFocused();
        await page.keyboard.press("1");
        await expect(questions.nth(i).getByRole("radio", { name: "Good" })).toBeChecked();
      }

      // M comments, Escape returns to the question
      await page.keyboard.press("m");
      const comment = questions.last().getByRole("textbox");
      await expect(comment).toBeFocused();
      await page.keyboard.type("Keyboard only");
      await page.keyboard.press("Escape");
      await expect(questions.last()).toBeFocused();

      await page.keyboard.press("?");
      const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
      await expect(help).toContainText("Rate the question: Needs work");
      await page.keyboard.press("Escape");
      await expect(help).toHaveCount(0);
      // focus comes back a moment after the dialog goes, and Ctrl+Enter is the form's own
      await expect(questions.last()).toBeFocused();

      await page.keyboard.press("Control+Enter");
      await expect(page.getByTestId("health-check-response-count")).toHaveText("Responses: 1");

      await healthChecks.close();
      await expect(page.getByText("fewer than 3 people responded")).toBeVisible();
      await page.keyboard.press("?");
      await expect(help).toBeVisible();
      await expect(help).not.toContainText("Submit your response");
    });
  },
);
