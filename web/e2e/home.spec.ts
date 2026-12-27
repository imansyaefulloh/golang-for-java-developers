import { expect, test } from "./test";
import { lessonSlugs } from "./lessons";

test("the home page leads to every lesson", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("main").getByRole("listitem")).toHaveCount(lessonSlugs.length);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
});

test("an unknown address leads back to the lessons", async ({ page }) => {
  for (const address of ["/nope", "/lessons/nope"]) {
    await page.goto(address);
    await expect(page.getByRole("heading", { name: "Page not found" })).toBeVisible();
  }
  await page.getByRole("link", { name: "See all lessons" }).click();
  await expect(page).toHaveURL("/");
});

test("lessons follow each other", async ({ page }) => {
  await page.goto(`/lessons/${lessonSlugs[0]}`);
  for (const slug of lessonSlugs.slice(1)) {
    await page.getByRole("link", { name: /^Next/ }).click();
    await expect(page).toHaveURL(`/lessons/${slug}`);
    await expect(page.getByRole("heading", { level: 1 })).toBeFocused();
  }
  await expect(page.getByRole("link", { name: /^Next/ })).toHaveCount(0);
});

test("the theme follows the system until the visitor chooses", async ({ page }) => {
  const theme = () => page.locator("html").getAttribute("data-theme");
  await page.emulateMedia({ colorScheme: "dark" });
  await page.goto("/");
  expect(await theme()).toBe("dark");
  await page.getByRole("button", { name: "Switch to the light theme" }).click();
  await page.reload();
  expect(await theme()).toBe("light");
});
