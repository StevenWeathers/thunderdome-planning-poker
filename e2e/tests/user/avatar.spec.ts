import { deflateSync } from "node:zlib";
import { expect, test } from "@fixtures/test-setup";
import type { Page } from "@playwright/test";
import { LoginPage } from "@fixtures/pages/login-page";
import { ProfilePage } from "@fixtures/pages/profile-page";

// users seeded by createUser have this password
const password = "kentRules!";

const crcTable = Array.from({ length: 256 }, (_, n) => {
  let c = n;
  for (let k = 0; k < 8; k++) {
    c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
  }
  return c >>> 0;
});

const crc32 = (data: Buffer) => {
  let crc = 0xffffffff;
  for (const byte of data) {
    crc = crcTable[(crc ^ byte) & 0xff] ^ (crc >>> 8);
  }
  return (crc ^ 0xffffffff) >>> 0;
};

const chunk = (type: string, data: Buffer) => {
  const body = Buffer.concat([Buffer.from(type, "ascii"), data]);
  const length = Buffer.alloc(4);
  length.writeUInt32BE(data.length);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(body));
  return Buffer.concat([length, body, crc]);
};

// a plain square PNG, made here so that no binary file has to be kept
const squarePng = (size: number) => {
  const header = Buffer.alloc(13);
  header.writeUInt32BE(size, 0);
  header.writeUInt32BE(size, 4);
  header[8] = 8; // bit depth
  header[9] = 2; // RGB
  const row = Buffer.concat([Buffer.from([0]), Buffer.alloc(size * 3, 0x4a)]);
  const pixels = Buffer.concat(Array.from({ length: size }, () => row));
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    chunk("IDAT", deflateSync(pixels)),
    chunk("IEND", Buffer.alloc(0)),
  ]);
};

// the server only takes avatar uploads when feature.user_avatar_uploads is on, as the app is run in CI
test.describe("User avatar upload", { tag: ["@user"] }, () => {
  const signIn = async (page: Page, email: string) => {
    const login = new LoginPage(page);
    await login.goto();
    await login.login(email, password);
    await expect(page.locator("h1")).toContainText("Welcome back");
  };

  const avatarOf = async (pool: any, id: string): Promise<string> => {
    const { rows } = await pool.query("SELECT avatar FROM thunderdome.users WHERE id = $1", [id]);
    return rows[0].avatar;
  };

  test("a picture is uploaded, served, replaced and removed", async ({ page, testDatabase }) => {
    const { seeder, pool } = testDatabase;
    const run = `t${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
    const person = await seeder.createUser(`Avatar ${run}`, `avatar-${run}@thunderdome.dev`);
    await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [person.id]);

    await signIn(page, person.email);
    const profile = new ProfilePage(page);
    await profile.goto();
    // the picture is changed from the profile form, and is saved straight away
    await profile.edit();

    const upload = page.getByTestId("avatar-upload-button");
    await expect(upload).toContainText("Upload a picture");
    await expect(page.getByTestId("avatar-remove-button")).toHaveCount(0);

    // something that isn't a picture is refused and nothing is kept
    await page.getByTestId("avatar-file").setInputFiles({
      name: "avatar.png",
      mimeType: "image/png",
      buffer: Buffer.from("this is not a picture"),
    });
    await expect(page.getByTestId("notification-msg").first()).toContainText(
      "Only PNG, JPEG, GIF and WebP pictures can be used.",
    );
    expect(await avatarOf(pool, person.id)).not.toMatch(/^upload-/);

    await page.getByTestId("avatar-file").setInputFiles({
      name: "avatar.png",
      mimeType: "image/png",
      buffer: squarePng(64),
    });
    await expect(upload).toContainText("Replace picture");
    await expect(page.getByTestId("avatar-remove-button")).toBeVisible();
    expect(await avatarOf(pool, person.id)).toMatch(/^upload-/);

    // it is served back as a picture
    const served = await page.request.get(`/api/users/${person.id}/avatar`);
    expect(served.status()).toBe(200);
    expect(served.headers()["content-type"]).toContain("image/");

    // it is kept after a reload, and a new one replaces it
    await page.reload();
    await profile.edit();
    await expect(upload).toContainText("Replace picture");
    const first = await avatarOf(pool, person.id);
    await page.getByTestId("avatar-file").setInputFiles({
      name: "avatar.png",
      mimeType: "image/png",
      buffer: squarePng(96),
    });
    await expect.poll(() => avatarOf(pool, person.id)).not.toBe(first);
    expect(await avatarOf(pool, person.id)).toMatch(/^upload-/);

    // removing it asks first, and brings back the avatar that was there before
    await page.getByTestId("avatar-remove-button").click();
    await page.getByTestId("confirm-cancel").click();
    expect(await avatarOf(pool, person.id)).toMatch(/^upload-/);

    await page.getByTestId("avatar-remove-button").click();
    await page.getByTestId("confirm-confirm").click();
    await expect(upload).toContainText("Upload a picture");
    await expect(page.getByTestId("avatar-remove-button")).toHaveCount(0);
    expect(await avatarOf(pool, person.id)).not.toMatch(/^upload-/);
  });
});
