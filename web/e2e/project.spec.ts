import { steps } from "./lessons";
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

for (const { slug, runs } of steps) {
  test(`project step ${slug} works`, async ({ page }) => {
    await page.goto(`/project/${slug}`);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(/^Step \d\. /);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), "nothing scrolls sideways").toBe(true);
    if (!runs) return expect(page.getByRole("button", { name: /^Run/ })).toHaveCount(0);

    await page.getByRole("button", { name: "Run both" }).click();
    for (const language of ["Go", "Java"]) await expect(page.getByText(`${language}: Finished`)).toBeAttached();
  });
}
