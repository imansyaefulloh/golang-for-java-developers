import { chapters, steps, testingChapters } from "./lessons";
import { expect, test } from "./test";

test("a step's files can be copied, and Spring opened, with the keyboard", async ({ page, context }, { project }) => {
  test.skip(project.name !== "desktop");
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto("/project/postgresql");
  await page.getByRole("button", { name: "Copy internal/postgres/schema.sql" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.getByText("Copied", { exact: true })).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toMatch(/^CREATE TABLE IF NOT EXISTS links/);

  const spring = page.getByRole("group", { name: "Spring: JdbcLinkStore.java" });
  await expect(spring).toBeHidden();
  await page.locator("summary").focus();
  await page.keyboard.press("Enter");
  await expect(spring).toBeVisible();
});

test("a chapter's changed file can be copied whole", async ({ page, context }, { project }) => {
  test.skip(project.name !== "desktop");
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto("/web-app/headers");
  await page.getByRole("button", { name: "Copy whole file: main.go" }).click();
  await expect(page.getByText("Copied", { exact: true })).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toMatch(/^package main\n/);
});

test("the solution of a bug hunt opens with the keyboard", async ({ page }) => {
  await page.goto("/testing/coverage");
  await expect(page.getByRole("heading", { level: 2, name: "Bug hunt" })).toBeVisible();
  const solution = page.getByRole("group", { name: "Our solution: delivery_test.go" });
  await expect(solution).toBeHidden();
  await page.locator("summary", { hasText: "Our solution" }).focus();
  await page.keyboard.press("Enter");
  await expect(solution).toBeVisible();
  await expect(solution).toContainText("func TestDays");
});

test("a chapter with programs fills the window, and doesn't scroll as a whole", async ({ page }, { project }) => {
  test.skip(project.name !== "desktop");
  await page.goto("/web-app/own-routing");
  await expect(page.getByRole("group", { name: "Changes in main.go" })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollHeight - window.innerHeight)).toBe(0);
});

const all = [...steps.map((step) => ({ ...step, path: `/project/${step.slug}`, word: "Step" })), ...chapters.map((chapter) => ({ ...chapter, path: `/web-app/${chapter.slug}`, word: "Chapter" })), ...testingChapters.map((chapter) => ({ ...chapter, path: `/testing/${chapter.slug}`, word: "Chapter" }))];

for (const { path, runs, word } of all) {
  test(`${path} works`, async ({ page }) => {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(new RegExp(`^${word} \\d+\\. `));
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), "nothing scrolls sideways").toBe(true);
    if (!runs) return expect(page.getByRole("button", { name: /^Run/ })).toHaveCount(0);

    await page.getByRole("button", { name: "Run both" }).click();
    for (const language of ["Go", "Java"]) await expect(page.getByText(`${language}: Finished`)).toBeAttached();
  });
}
