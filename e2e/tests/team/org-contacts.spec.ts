import { expect, test } from "@fixtures/user-sessions";

test.describe("Organization contact details", { tag: "@organization" }, () => {
  test.describe("Registered user", { tag: "@registered" }, () => {
    test("adds a field, fills in details and loads them from a file", async ({
      registeredPage,
    }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E CONTACTS ORGANIZATION");

      await page.goto(`/organization/${org.id}/directory`);
      await page.getByTestId("contact-fields-open").click();
      const newField = page.getByTestId("contact-field-new");
      await newField.getByLabel("Field name").fill("Desk");
      await page.getByTestId("contact-field-add").click();
      await expect(page.getByTestId("contact-field")).toHaveCount(7);
      await page.keyboard.press("Escape");

      await page.getByTestId("directory-edit-contacts").click();
      const form = page.getByTestId("member-contacts-form");
      await form.getByLabel("Work email").fill("lead@work.example.com");
      await form.getByLabel("External ID").fill("E2E-1");
      await page.getByTestId("member-contacts-save").click();
      await expect(form).toBeHidden();
      await expect(page.getByTestId("directory-contacts")).toContainText("lead@work.example.com");

      await page.goto(`/organization/${org.id}/reporting`);
      await page.getByRole("button", { name: "Import CSV" }).click();
      const dialog = page.getByTestId("org-reporting-import");
      await dialog.getByLabel("CSV file").setInputFiles({
        name: "contacts.csv",
        mimeType: "text/csv",
        buffer: Buffer.from("External ID,Desk\ne2e-1,4B\n"),
      });
      await page.getByTestId("org-reporting-import-save").click();
      await expect(dialog).toBeHidden();

      await page.goto(`/organization/${org.id}/directory`);
      await expect(page.getByTestId("directory-contacts")).toContainText("4B");
    });

    test("adds an about field and fills it in on the profile", async ({ registeredPage }) => {
      const page = registeredPage.page;
      const org = await registeredPage.createOrg("E2E ABOUT ORGANIZATION");

      await page.goto(`/organization/${org.id}/directory`);
      await page.getByTestId("contact-fields-open").click();
      const newField = page.getByTestId("contact-field-new");
      await newField.getByLabel("Field name").fill("Languages spoken");
      await newField.getByLabel("Shown under").selectOption("about");
      await page.getByTestId("contact-field-add").click();
      await expect(page.getByTestId("contact-field")).toHaveCount(7);
      await page.keyboard.press("Escape");

      await page.goto(`/organization/${org.id}/people/${registeredPage.user.id}`);
      await page.getByTestId("member-profile-edit-about").click();
      const form = page.getByTestId("member-contacts-form");
      await form.getByLabel("Languages spoken").fill("English, Welsh");
      await page.getByTestId("member-contacts-save").click();
      await expect(form).toBeHidden();
      await expect(page.getByTestId("member-profile-about")).toContainText("English, Welsh");
    });
  });
});
