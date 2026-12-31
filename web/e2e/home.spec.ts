import { expect, test } from "./test";
import { chapters, lessonSlugs, steps } from "./lessons";

test("the home page leads to every lesson and step", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator("main li a")).toHaveCount(lessonSlugs.length + steps.length + chapters.length);
  for (const section of await page.locator("main summary").all()) await section.click();
  for (const link of await page.locator("main li a").all()) await expect(link).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
});

test("an unknown address leads back to the lessons", async ({ page }) => {
  for (const address of ["/nope", "/lessons/nope", "/project/nope", "/web-app/nope"]) {
    await page.goto(address);
    await expect(page.getByRole("heading", { name: "Page not found" })).toBeVisible();
  }
  await page.getByRole("link", { name: "See all lessons" }).click();
  await expect(page).toHaveURL("/");
});

test("lessons and steps follow each other", async ({ page }) => {
  await page.goto(`/lessons/${lessonSlugs[0]}`);
  const next = [...lessonSlugs.slice(1).map((slug) => `/lessons/${slug}`), ...steps.map(({ slug }) => `/project/${slug}`), ...chapters.map(({ slug }) => `/web-app/${slug}`)];
  for (const path of next) {
    await page.getByRole("link", { name: /^Next/ }).click();
    await expect(page).toHaveURL(path);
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

test("the home page loads neither the editor nor any lesson", async ({ page }) => {
  const scripts: string[] = [];
  page.on("request", (request) => {
    if (request.resourceType() === "script") scripts.push(new URL(request.url()).pathname);
  });
  await page.goto("/", { waitUntil: "networkidle" });
  const atStart = scripts.length;
  expect(atStart).toBeGreaterThan(0);
  for (const script of scripts) {
    expect(await (await page.request.get(script)).text(), script).not.toMatch(/cm-editor|Moonlight Cinema/);
  }

  await page.getByRole("link", { name: "Start with lesson 1" }).click();
  await expect(page.getByRole("region", { name: "Go", exact: true }).getByRole("textbox")).toBeVisible();
  expect(scripts.length, "the lesson page and its lesson follow later").toBeGreaterThan(atStart);
});
