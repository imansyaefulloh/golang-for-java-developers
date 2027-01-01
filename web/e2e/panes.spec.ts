import { expect, test, type Page } from "./test";

const box = async (page: Page, name: "Explanation" | "Java" | "Go") => {
  const found = await page.getByRole("region", { name, exact: true }).boundingBox();
  if (!found) throw new Error(`${name} isn't visible`);
  return found;
};
const border = (page: Page, name: string) => page.getByRole("separator", { name });

async function drag(page: Page, name: string, x: number, y: number) {
  const from = await border(page, name).boundingBox();
  if (!from) throw new Error(`${name} isn't visible`);
  const start = { x: from.x + from.width / 2, y: from.y + from.height / 2 };
  await page.mouse.move(start.x, start.y);
  await page.mouse.down();
  await page.mouse.move(start.x + x, start.y + y, { steps: 5 });
  await page.mouse.up();
}

test("the borders between the panes can be dragged", async ({ page, isMobile }) => {
  await page.goto("/lessons/hello-go");
  await expect(page.getByRole("region", { name: "Go", exact: true }).getByRole("textbox")).toBeVisible();
  if (isMobile) { // Everything is below each other there.
    await expect(page.getByRole("separator")).toHaveCount(0);
    return;
  }
  const before = { text: await box(page, "Explanation"), java: await box(page, "Java"), go: await box(page, "Go") };

  await drag(page, "Width of the explanation", 200, 0);
  const text = await box(page, "Explanation");
  expect(text.width - before.text.width).toBeCloseTo(200, -1);
  await drag(page, "Width of Java", 100, 0);
  const java = await box(page, "Java");
  expect(java.width - (before.java.width - 100)).toBeCloseTo(100, -1);
  expect((await box(page, "Explanation")).width).toBeCloseTo(text.width, 0);

  // Both languages share the height of the output.
  const output = page.getByRole("heading", { name: "Output" });
  const top = (await output.first().boundingBox())?.y ?? 0;
  await drag(page, "Height of the Go output", 0, -100);
  for (const heading of await output.all()) expect((await heading.boundingBox())?.y).toBeCloseTo(top - 100, -1);

  // The next lesson and a reload keep the sizes.
  await page.getByRole("link", { name: /^Next/ }).click();
  await page.reload();
  expect((await box(page, "Explanation")).width).toBeCloseTo(text.width, 0);

  // Nothing can be dragged out of the window, not even in a smaller one.
  await drag(page, "Width of the explanation", 3000, 0);
  await page.setViewportSize({ width: 1024, height: 768 });
  for (const name of ["Explanation", "Java", "Go"] as const) expect((await box(page, name)).width, name).toBeGreaterThanOrEqual(250);
  const last = await box(page, "Go");
  expect(last.x + last.width).toBeLessThanOrEqual(1025);
  await page.setViewportSize({ width: 1440, height: 900 });
  await drag(page, "Width of the explanation", -3000, 0);
  expect((await box(page, "Explanation")).width).toBeGreaterThanOrEqual(250);

  for (const name of ["Width of the explanation", "Width of Java", "Height of the Go output"]) await border(page, name).dblclick();
  expect((await box(page, "Explanation")).width).toBeCloseTo(before.text.width, 0);
  expect((await box(page, "Go")).width).toBeCloseTo(before.go.width, 0);
});

test("the borders work with the keyboard", async ({ page, isMobile }) => {
  test.skip(isMobile, "There are no borders on small screens.");
  await page.goto("/lessons/hello-go");
  const text = border(page, "Width of the explanation");
  const width = (await box(page, "Explanation")).width;
  await text.press("ArrowRight");
  await expect(text).toHaveAttribute("aria-valuenow", "24");
  expect((await box(page, "Explanation")).width).toBeCloseTo(width + 16, 0);
  await text.press("ArrowLeft");
  expect((await box(page, "Explanation")).width).toBeCloseTo(width, 0);
  await text.press("Home");
  await expect(text).toHaveAttribute("aria-valuenow", "16");
  const output = border(page, "Height of the Java output");
  await output.press("ArrowUp");
  await expect(output).toHaveAttribute("aria-valuenow", "35");
});
