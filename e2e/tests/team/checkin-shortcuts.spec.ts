import { expect, test } from "@fixtures/user-sessions";
import { TeamCheckinPage } from "@fixtures/pages/checkin-page";

test.describe("Team Checkin keyboard shortcuts", { tag: ["@checkin", "@registered"] }, () => {
  test("a day's check-in is written and read from the keyboard", async ({ registeredPage }) => {
    const team = await registeredPage.createTeam("E2E KEYBOARD CHECKIN TEAM");
    const page = registeredPage.page;
    await new TeamCheckinPage(page).goto(team.id);
    // not the gauges' popovers, which open under a pointer left where a dialog was closed
    const dialog = page.locator('[role="dialog"]:not([data-popover])');
    const checkin = page.getByTestId("checkin");
    // the keys are offered once the day is known
    await expect(page.getByTestId("check-in")).toBeEnabled();

    // C checks in, and Ctrl+Enter saves from inside the editor
    await page.keyboard.press("c");
    await dialog.getByRole("textbox", { name: "Today I will..." }).click();
    await page.keyboard.type("Ship the shortcuts");
    await page.keyboard.press("Control+Enter");
    await expect(dialog).toHaveCount(0);
    await expect(checkin).toHaveCount(1);

    // J moves to it, Enter closes and opens it
    await page.keyboard.press("j");
    await expect(checkin).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(checkin.getByTestId("checkin-today")).toHaveCount(0);
    await page.keyboard.press("Enter");
    await expect(checkin.getByTestId("checkin-today")).toContainText("Ship the shortcuts");

    // M comments on it
    await page.keyboard.press("m");
    const comment = dialog.getByRole("textbox", { name: "Comment" });
    await expect(comment).toBeFocused();
    await page.keyboard.type("Nice one");
    await dialog.getByRole("button", { name: "Post comment" }).click();
    await expect(dialog.getByTestId("comment")).toContainText("Nice one");
    await dialog.getByRole("button", { name: "Close modal" }).click();
    await expect(dialog).toHaveCount(0);

    // C again edits the check-in already made
    await page.keyboard.press("c");
    await expect(dialog).toContainText("Update your progress");
    await dialog.getByRole("button", { name: "Close modal" }).click();
    await expect(dialog).toHaveCount(0);

    // [ goes back a day, ] and T return
    await page.keyboard.press("[");
    await expect(checkin).toHaveCount(0);
    await page.keyboard.press("]");
    await expect(checkin).toHaveCount(1);
    await page.keyboard.press("[");
    await expect(checkin).toHaveCount(0);
    await page.keyboard.press("t");
    await expect(checkin).toHaveCount(1);

    // B leaves only what needs discussion
    await page.keyboard.press("b");
    await expect(checkin).toHaveCount(0);
    await page.keyboard.press("b");
    await expect(checkin).toHaveCount(1);

    // U opens kudos, P starts a parking lot item
    await page.keyboard.press("u");
    await expect(page.getByRole("dialog", { name: "Team kudos" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);
    await page.keyboard.press("p");
    const title = page.getByTestId("parking-lot-new-title");
    await expect(title).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(title).not.toBeFocused();

    await page.keyboard.press("?");
    const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
    await expect(help).toContainText("Save the check-in");
    await expect(help).toContainText("Add a parking lot item");
  });
});
