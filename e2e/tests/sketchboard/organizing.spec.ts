import { expect, test } from "@fixtures/test-setup";
import { createBoard, SketchboardPage, teamMember } from "@fixtures/pages/sketchboard-page";

test.describe("Sketchboard organizing", { tag: ["@sketchboard"] }, () => {
  let boards: Awaited<ReturnType<typeof teamMember>>;

  test.beforeEach(async ({ page, testDatabase }) => {
    boards = await teamMember(page, testDatabase);
    // a subscription, for where saving templates needs one
    await testDatabase.pool.query(
      `INSERT INTO thunderdome.subscription (user_id, team_id, customer_id, subscription_id, expires, type)
      VALUES ($1, $2, $3, $3, NOW() + INTERVAL '1 day', 'team')`,
      [boards.user.id, boards.team.id, boards.run],
    );
  });

  const card = (page, name: string) =>
    page.getByTestId("sketchboard-card").filter({ hasText: name });

  test("finds boards by writing, favorites and labels", async ({ page }) => {
    const id = await createBoard(page, boards.api, "Checkout");
    await createBoard(page, boards.api, "Onboarding");
    await page.request.patch(`${boards.api}/${id}/elements`, {
      data: {
        upsert: [
          {
            id: "a",
            type: "text",
            x: 0,
            y: 0,
            w: 100,
            h: 24,
            angle: 0,
            z: 1,
            style: "clean",
            text: "Pay by card",
          },
        ],
        remove: [],
      },
    });
    await page.goto(boards.route);

    await page.getByLabel("Search names and text").fill("by card");
    await expect(page.getByTestId("sketchboard-card")).toHaveCount(1);
    await expect(card(page, "Checkout")).toBeVisible();
    await page.getByLabel("Search names and text").fill("");
    await expect(page.getByTestId("sketchboard-card")).toHaveCount(2);

    await page.getByRole("button", { name: "Add Onboarding to favorites" }).click();
    // the board's own page says so too
    await page.locator("a", { hasText: /^Onboarding$/ }).click();
    await expect(page.getByTestId("sketchboard-favorite")).toHaveAttribute("aria-pressed", "true");
    await page.goBack();
    await page.getByLabel("Favorites only").check();
    await expect(page.getByTestId("sketchboard-card")).toHaveCount(1);
    await page.reload();
    await expect(
      page.getByRole("button", { name: "Remove Onboarding from favorites" }),
    ).toHaveAttribute("aria-pressed", "true");

    await page.getByTestId("sketchboard-labels").click();
    await page.getByRole("textbox", { name: "Add label" }).fill("Draft");
    await page.getByTestId("sketchboard-label-add").click();
    await expect(page.getByTestId("sketchboard-label-row")).toHaveCount(1);
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "Edit Checkout" }).click();
    await page.getByRole("checkbox", { name: "Draft" }).check();
    await page.getByTestId("sketchboard-save").click();
    await expect(card(page, "Checkout").getByTestId("diagram-label")).toHaveText("Draft");
    await page.getByRole("combobox", { name: "Labels" }).selectOption({ label: "Draft" });
    await expect(page.getByTestId("sketchboard-card")).toHaveCount(1);
  });

  test("starts boards from built in and saved templates", async ({ page }) => {
    await page.goto(boards.route);
    await page.getByTestId("sketchboard-create").click();
    await page.getByLabel("Sketchboard Name").fill("Flow");
    await page.getByLabel("Start from").selectOption({ label: "Flowchart" });
    await page.getByTestId("sketchboard-save").click();
    await expect(page.getByTestId("sketchboard-canvas")).toBeVisible();
    const flow = new SketchboardPage(page, `${boards.api}/${page.url().split("/").at(-1)}`);
    await expect.poll(async () => (await flow.stored()).elements?.length ?? 0).toBe(9);

    await page.getByTestId("sketchboard-actions").click();
    await page.getByTestId("sketchboard-save-template").click();
    await page.getByLabel("Template name").fill("Our flow");
    await page.getByTestId("sketchboard-template-save").click();
    await expect(page.getByTestId("notification-msg")).toContainText("Template saved.");

    await page.goto(boards.route);
    await page.getByTestId("sketchboard-create").click();
    await page.getByLabel("Sketchboard Name").fill("Copied flow");
    await page.getByLabel("Start from").selectOption({ label: "Our flow" });
    await page.getByTestId("sketchboard-save").click();
    await expect(page.getByTestId("sketchboard-canvas")).toBeVisible();
    const copy = new SketchboardPage(page, `${boards.api}/${page.url().split("/").at(-1)}`);
    await expect.poll(async () => (await copy.stored()).elements?.length ?? 0).toBe(9);

    await page.goto(boards.route);
    await page.getByTestId("sketchboard-templates").click();
    await page.getByTestId("sketchboard-template-delete").click();
    await page.getByTestId("confirm-confirm").click();
    await expect(page.getByTestId("sketchboard-template-row")).toHaveCount(0);
  });

  test("clones and moves boards, pictures and all", async ({ page, testDatabase }) => {
    const other = await testDatabase.seeder.createUserTeam(`Other ${boards.run}`, boards.user.id);
    const id = await createBoard(page, boards.api, "Screens");
    const uploaded = await page.request.post(`${boards.api}/${id}/images`, {
      headers: { "content-type": "image/png" },
      data: Buffer.from(
        "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhWMjYwAAAABJRU5ErkJggg==",
        "base64",
      ),
    });
    const image = (await uploaded.json()).data.id;
    await page.request.patch(`${boards.api}/${id}/elements`, {
      data: {
        upsert: [
          {
            id: "i",
            type: "image",
            x: 0,
            y: 0,
            w: 10,
            h: 10,
            angle: 0,
            z: 1,
            style: "clean",
            image,
          },
        ],
        remove: [],
      },
    });
    const otherApi = `/api/teams/${other.id}/sketchboards`;
    const stored = async (api: string) => (await (await page.request.get(api)).json()).data;

    await page.goto(boards.route);
    await page.getByRole("button", { name: "Clone Screens" }).click();
    await page.getByLabel("Destination").selectOption(other.id);
    await page.getByTestId("sketchboard-transfer").click();
    await expect(page.getByTestId("notification-msg")).toContainText("Sketchboard cloned.");
    const [copy] = await stored(otherApi);
    expect(copy.name).toBe("Copy of Screens");
    const [picture] = (await stored(`${otherApi}/${copy.id}`)).elements;
    expect(picture.image).not.toBe(image);
    expect(
      (await page.request.get(`${otherApi}/${copy.id}/images/${picture.image}`)).ok(),
    ).toBeTruthy();

    await page.getByRole("button", { name: "Move Screens" }).click();
    await page.getByLabel("Destination").selectOption(other.id);
    await page.getByTestId("sketchboard-transfer").click();
    await expect(page.getByTestId("sketchboards-none")).toBeVisible();
    expect((await stored(otherApi)).map((b) => b.name).sort()).toEqual([
      "Copy of Screens",
      "Screens",
    ]);
    const [moved] = (await stored(`${otherApi}/${id}`)).elements;
    expect((await page.request.get(`${otherApi}/${id}/images/${moved.image}`)).ok()).toBeTruthy();
  });
});
