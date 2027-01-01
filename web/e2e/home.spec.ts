import { expect, test, type Page } from "./test";
import { coursePaths, lessonSlugs, projectPaths } from "./lessons";

const fits = (page: Page) => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);

test("the home page is short, and leads to every lesson and step", async ({ page }) => {
  await page.goto("/");
  const cards = page.locator("main article a");
  await expect(cards).toHaveCount(4);
  const height = await page.evaluate(() => document.documentElement.scrollHeight / window.innerHeight);
  expect(height, "screens to scroll").toBeLessThan(4);
  expect(await fits(page)).toBe(true);

  const paths: (string | null)[] = [];
  for (const course of await cards.evaluateAll((links) => links.map((link) => link.getAttribute("href") ?? ""))) {
    await page.goto(course);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await page.locator("main details").evaluateAll((all) => all.forEach((section) => ((section as HTMLDetailsElement).open = true)));
    const links = page.locator("main li a");
    for (const link of await links.all()) await expect(link).toBeVisible();
    paths.push(...(await links.evaluateAll((all) => all.map((link) => link.getAttribute("href")))));
    expect(await fits(page), course).toBe(true);
  }
  expect(paths).toEqual([...lessonSlugs.map((slug) => `/lessons/${slug}`), ...projectPaths]);
});

test("nothing scrolls sideways on a very narrow screen", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 700 });
  for (const path of ["/", ...coursePaths]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    expect(await fits(page), path).toBe(true);
  }
});

test("a course page starts at its top, and going back keeps the place", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("link", { name: "Test a Go program" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Test a Go program" })).toBeFocused();
  expect(await page.evaluate(() => window.scrollY)).toBe(0);

  await page.goto("/lessons");
  await page.getByRole("link", { name: /^28 Testing/ }).click();
  await expect(page).toHaveURL("/lessons/testing");
  await expect(page.getByRole("heading", { level: 1 })).toBeFocused();
  await page.goBack();
  await expect(page.getByRole("link", { name: /^28 Testing/ })).toBeInViewport();
});

test("an unknown address leads back to the courses", async ({ page }) => {
  for (const address of ["/nope", "/lessons/nope", "/project/nope", "/web-app/nope", "/testing/nope"]) {
    await page.goto(address);
    await expect(page.getByRole("heading", { name: "Page not found" })).toBeVisible();
  }
  await page.getByRole("link", { name: "See all courses" }).click();
  await expect(page).toHaveURL("/");
});

test("lessons and steps follow each other", async ({ page }) => {
  await page.goto(`/lessons/${lessonSlugs[0]}`);
  const next = [...lessonSlugs.slice(1).map((slug) => `/lessons/${slug}`), ...projectPaths];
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
