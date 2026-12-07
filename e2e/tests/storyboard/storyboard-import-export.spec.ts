import { expect, test } from "@fixtures/user-sessions";
import { StoryboardPage } from "@fixtures/pages/storyboard-page";
import { seedStoryboard } from "@fixtures/storyboard-seed";

const stories = (bp: StoryboardPage) => bp.page.getByTestId("column-story");

test.describe("Storyboard import, export and story links", { tag: ["@storyboard"] }, () => {
  test("a facilitator imports a CSV file, which the others see, and nothing already there changes", async ({
    registeredPage,
    verifiedPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e import", ["Existing"]);
    const facilitator = new StoryboardPage(registeredPage.page);
    const guest = new StoryboardPage(verifiedPage.page);
    await facilitator.goto(id);
    await guest.goto(id);
    await expect(stories(guest)).toHaveCount(1);

    await facilitator.page.getByTestId("storyboard-settings").click();
    await facilitator.page.getByTestId("storyboard-import").click();
    await facilitator.page.getByTestId("import-file").setInputFiles({
      name: "stories.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(
        "Goal,Column,Story,Points,Closed,Link\n" +
          'Sign up,Start,"Imported one",3,false,https://example.com\n' +
          "Sign up,Start,Imported two,,true,javascript:alert(1)\n" +
          "Pay,Checkout,Imported three,,false,\n",
      ),
    });

    await expect(facilitator.page.getByTestId("import-summary")).toContainText(
      "Adds 3 stories, 1 goals, 1 columns",
    );
    await expect(facilitator.page.getByTestId("import-warnings")).toContainText(
      "Row 3: the link is not a web address",
    );
    await facilitator.page.getByTestId("import-run").click();

    await expect(stories(facilitator)).toHaveCount(4);
    await expect(stories(guest)).toHaveCount(4);
    await expect(facilitator.page.getByText("Existing")).toBeVisible();
    await expect(guest.page.getByText("Imported three")).toBeVisible();
  });

  test("a file with a row that has no name is refused with the row named", async ({
    registeredPage,
  }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e import errors", ["Existing"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await bp.page.getByTestId("storyboard-settings").click();
    await bp.page.getByTestId("storyboard-import").click();
    await bp.page.getByTestId("import-file").setInputFiles({
      name: "stories.csv",
      mimeType: "text/csv",
      buffer: Buffer.from("Goal,Column,Story\nG,C,Fine\nG,,Broken\n"),
    });

    await expect(bp.page.getByTestId("import-errors")).toContainText(
      "Row 3: the goal, column or story has no name",
    );
    await expect(bp.page.getByTestId("import-run")).toBeDisabled();
    const res = await registeredPage.page.request.get(`/api/storyboards/${id}`);
    expect(res.ok()).toBeTruthy();
    await expect(stories(bp)).toHaveCount(1);
  });

  test("only a facilitator can import", async ({ registeredPage, verifiedPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e import facilitator", ["Existing"]);

    const res = await verifiedPage.page.request.post(`/api/storyboards/${id}/import`, {
      data: { rows: [{ goal: "G", column: "C", story: "Sneaky" }] },
    });

    expect(res.status()).toBe(403);
  });

  test("the board is made into a PNG to download", async ({ registeredPage }) => {
    const { id } = await seedStoryboard(registeredPage, "e2e png", ["One", "Two"]);
    const bp = new StoryboardPage(registeredPage.page);
    await bp.goto(id);

    await bp.page.getByTestId("storyboard-settings").click();
    await bp.page.getByTestId("storyboard-export").click();
    await bp.page.getByTestId("export-png-make").click();

    await expect(bp.page.getByTestId("export-png-download")).toHaveAttribute("download", /\.png$/);
  });

  test("a link to a story opens it, once", async ({ registeredPage }) => {
    const { id, storyIds } = await seedStoryboard(registeredPage, "e2e story link", [
      "First",
      "Linked",
    ]);
    const bp = new StoryboardPage(registeredPage.page);

    await bp.page.goto(`/storyboard/${id}?story=${storyIds[1]}`);

    await expect(bp.page.getByRole("textbox", { name: "Story name" })).toHaveValue("Linked");
    expect(new URL(bp.page.url()).searchParams.has("story")).toBe(false);
    await bp.page.keyboard.press("Escape");
    await expect(bp.page.getByRole("textbox", { name: "Story name" })).toHaveCount(0);
  });
});
