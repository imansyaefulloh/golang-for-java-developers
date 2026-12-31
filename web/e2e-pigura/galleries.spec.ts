import { randomUUID } from "node:crypto";
import { deflateSync, crc32 } from "node:zlib";
import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

/** A PNG file in one color, so that the tests need no photos of anybody. */
function png(red: number, green: number, blue: number, size = 40) {
  const chunk = (type: string, data: Buffer) => {
    const body = Buffer.concat([Buffer.from(type), data]);
    const length = Buffer.alloc(4);
    const sum = Buffer.alloc(4);
    length.writeUInt32BE(data.length);
    sum.writeUInt32BE(crc32(body));
    return Buffer.concat([length, body, sum]);
  };
  const header = Buffer.alloc(13);
  header.writeUInt32BE(size, 0);
  header.writeUInt32BE(size, 4);
  header.set([8, 2], 8); // 8 bits for each of red, green and blue
  const row = Buffer.from([0, ...Array.from({ length: size }, () => [red, green, blue]).flat()]);
  const pixels = deflateSync(Buffer.concat(Array.from({ length: size }, () => row)));
  return Buffer.concat([Buffer.from("\x89PNG\r\n\x1a\n", "latin1"), chunk("IHDR", header), chunk("IDAT", pixels), chunk("IEND", Buffer.alloc(0))]);
}

async function signUp(page: Page) {
  await page.goto("/sign-up");
  await page.getByLabel("Email address").fill(`${randomUUID()}@mail.example`);
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign up" }).click();
  await expect(page.getByRole("heading", { name: "Your account" })).toBeVisible();
}

/** Creates a private gallery, and returns the address of its page. */
async function createGallery(page: Page, title: string) {
  await page.goto("/galleries/new");
  await page.getByLabel("Title").fill(title);
  await page.getByRole("button", { name: "Create the gallery" }).click();
  await expect(page.getByRole("status")).toHaveText("Your gallery is ready.");
  return new URL(page.url()).pathname.replace("/edit", "");
}

async function expectAccessible(page: Page) {
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations).toEqual([]);
}

test("a gallery from the first photo to the end", async ({ page, browser }) => {
  await signUp(page);
  await expectAccessible(page);
  const title = `Sea ${randomUUID()}`;
  await page.goto("/galleries/new");
  await expectAccessible(page);
  const gallery = await createGallery(page, title);

  await page.getByLabel("Add photos").setInputFiles([
    { name: "boat.png", mimeType: "image/png", buffer: png(200, 60, 40) },
    { name: "harbor.png", mimeType: "image/png", buffer: png(20, 90, 140) },
  ]);
  await page.getByRole("button", { name: "Upload" }).click();
  await expect(page.getByRole("status")).toHaveText("Your photos are saved.");
  await expect(page.getByRole("img")).toHaveCount(2);
  await expectAccessible(page);

  // It is private, until its owner publishes it.
  const context = await browser.newContext();
  const stranger = await context.newPage();
  expect((await stranger.goto(gallery))?.status()).toBe(404);
  const photo = (await page.getByRole("img").first().getAttribute("src")) ?? "";
  expect((await stranger.request.get(photo)).status()).toBe(404);
  await page.getByLabel("Everybody may see this gallery").check();
  await page.getByRole("button", { name: "Save" }).click();
  await stranger.goto("/galleries");
  await stranger.getByRole("link", { name: title }).click();
  await expect(stranger.getByRole("img")).toHaveCount(2);
  for (const image of await stranger.getByRole("img").all()) {
    await image.scrollIntoViewIfNeeded();
    await expect.poll(() => image.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBe(40);
  }
  await expect(stranger.getByRole("link", { name: "Edit" })).toBeHidden();
  await expectAccessible(stranger);

  await page.getByRole("button", { name: "Delete photo 1" }).click();
  await expect(page.getByRole("status")).toHaveText("The photo is deleted.");
  await expect(page.getByRole("img")).toHaveCount(1);
  expect((await stranger.request.get(photo)).status()).toBe(404);

  await page.getByRole("link", { name: "Delete the gallery" }).click();
  await expectAccessible(page);
  await page.getByRole("button", { name: "Delete the gallery" }).click();
  await expect(page.getByRole("status")).toHaveText("Your gallery is deleted.");
  await expect(page.getByText("You have no galleries yet.")).toBeVisible();
  expect((await stranger.goto(gallery))?.status()).toBe(404);
  await context.close();
});

test("files that aren't photos", async ({ page }) => {
  await signUp(page);
  await createGallery(page, "Tricks");
  const script = Buffer.from("<!doctype html><script>alert(1)</script>");
  await page.getByLabel("Add photos").setInputFiles([
    { name: "boat.png", mimeType: "image/png", buffer: png(200, 60, 40) },
    { name: "harbor.jpg", mimeType: "image/jpeg", buffer: script },
  ]);
  await page.getByRole("button", { name: "Upload" }).click();
  await expect(page.getByText("“harbor.jpg” isn't a photo.")).toBeVisible();
  await expect(page.getByRole("img")).toHaveCount(0);
  await expectAccessible(page);

  // 25 MB. The browser sends all of it, and then shows the answer.
  const huge = Buffer.concat([png(0, 0, 0), Buffer.alloc(25 << 20)]);
  await page.getByLabel("Add photos").setInputFiles({ name: "huge.png", mimeType: "image/png", buffer: huge });
  await page.getByRole("button", { name: "Upload" }).click();
  await expect(page.getByText("“huge.png” is larger than 20 MB.")).toBeVisible();
});

test("the gallery of somebody else", async ({ page, browser }) => {
  await signUp(page);
  const gallery = await createGallery(page, "Diary");
  const other = await browser.newPage();
  await signUp(other);
  for (const path of [gallery, `${gallery}/edit`, `${gallery}/delete`]) {
    expect((await other.goto(path))?.status()).toBe(404);
  }
  await other.goto("/");
  for (const path of [gallery, `${gallery}/delete`, `${gallery}/photos`]) {
    expect((await other.request.post(path, { form: { title: "Mine now" } })).status()).toBe(404);
  }
  await page.goto("/account/galleries");
  await expect(page.getByRole("link", { name: "Diary" })).toBeVisible();
  await other.close();
});

test("photos from the web, but not from our network", async ({ page }) => {
  await signUp(page);
  await createGallery(page, "Web");
  const addresses = page.getByLabel("Or take photos from the web");
  for (const address of ["http://localhost:4000/static/icon.svg", "http://169.254.169.254/", "file:///etc/passwd"]) {
    await addresses.fill(address);
    await page.getByRole("button", { name: "Import" }).click();
    await expect(page.getByText(`We can't load “${address}”. No photo was saved.`)).toBeVisible();
    await expect(addresses).toHaveValue(address);
  }
  await expectAccessible(page);
});
