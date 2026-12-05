import { expect, test } from "@fixtures/user-sessions";
import { PokerGamePage } from "@fixtures/pages/poker-game-page";
import { uniqueSuffix } from "@fixtures/random";

const newGame = (name: string, plans: object[] = []) => ({
  name,
  pointValuesAllowed: ["1", "2", "3", "5", "8"],
  pointAverageRounding: "ceil",
  plans,
  autoFinishVoting: false,
});

test.describe("Poker story import", { tag: ["@poker"] }, () => {
  test("lists where stories come from and opens one at a time", async ({ registeredPage }) => {
    const game = await registeredPage.createPokerGame(newGame(`Import list ${uniqueSuffix()}`));
    const poker = new PokerGamePage(registeredPage.page);
    await poker.goto(game.id);

    await poker.importStoriesBtn.click();
    const dialog = poker.importDialog;
    await expect(dialog.getByRole("heading", { name: "From Thunderdome" })).toBeVisible();
    await expect(dialog.getByRole("heading", { name: "From a file" })).toBeVisible();
    await expect(dialog.getByRole("combobox")).toHaveCount(0);

    await dialog.getByTestId("import-from-game").click();
    await expect(dialog.getByRole("heading", { name: "Import from Game" })).toBeVisible();
    await expect(dialog.getByLabel("Choose a game to import from")).toBeVisible();
    await expect(dialog.getByTestId("import-from-csv")).toHaveCount(0);

    await dialog.getByTestId("import-back").click();
    await expect(dialog.getByTestId("import-from-game")).toBeFocused();
    await expect(dialog.getByLabel("Choose a game to import from")).toHaveCount(0);
  });

  test("imports a story from another game", async ({ registeredPage }) => {
    const story = `Shared story ${uniqueSuffix()}`;
    const from = await registeredPage.createPokerGame(
      newGame(`Import source ${uniqueSuffix()}`, [{ name: story, type: "Story" }]),
    );
    const game = await registeredPage.createPokerGame(newGame(`Import target ${uniqueSuffix()}`));
    const poker = new PokerGamePage(registeredPage.page);
    await poker.goto(game.id);

    await poker.openImport("game");
    await poker.importDialog
      .getByLabel("Choose a game to import from")
      .selectOption({ label: from.name });
    await poker.importDialog.getByText(story).waitFor();
    await poker.importDialog.getByRole("button", { name: "Import", exact: true }).click();
    await registeredPage.page.keyboard.press("Escape");

    await expect(poker.importDialog).toHaveCount(0);
    await expect(poker.storyName.filter({ hasText: story })).toBeVisible();
  });

  test("imports every story of a CSV file and closes", async ({ registeredPage }) => {
    const run = uniqueSuffix();
    const game = await registeredPage.createPokerGame(newGame(`Import csv ${run}`));
    const poker = new PokerGamePage(registeredPage.page);
    await poker.goto(game.id);

    await poker.openImport("csv");
    await expect(
      poker.importDialog.getByText("Type,Title,ReferenceId,Link,Description,AcceptanceCriteria"),
    ).toBeVisible();
    await poker.importDialog.locator("#csvimport").setInputFiles({
      name: "stories.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(`Story,Checkout ${run},ABC-1,,Pay,\nStory,Search ${run},ABC-2,,Find,\n`),
    });

    await expect(poker.importDialog).toHaveCount(0);
    await expect(poker.storyName.filter({ hasText: run })).toHaveCount(2);
  });
});
