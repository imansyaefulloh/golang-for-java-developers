import { expect, test, type Page } from "./test";

/** Presses Tab until the element with this name has the focus. */
async function tabTo(page: Page, name: RegExp) {
  for (let i = 0; i < 60; i++) {
    await page.keyboard.press("Tab");
    const focused = page.locator(":focus");
    if ((await focused.count()) === 0) continue; // After the last element, the browser's own buttons follow.
    const label = (await focused.getAttribute("aria-label")) ?? (await focused.textContent()) ?? "";
    if (name.test(label.trim())) return;
    // The editor keeps the Tab key for itself until Escape is pressed.
    if ((await focused.getAttribute("role")) === "textbox") await page.keyboard.press("Escape");
  }
  throw new Error(`Tab never reached ${name}`);
}

test("a lesson works with only the keyboard", async ({ page }) => {
  await page.goto("/");
  await tabTo(page, /^Start with lesson 1/);
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { level: 1 })).toBeFocused();

  const go = page.getByRole("region", { name: "Go", exact: true });
  await tabTo(page, /^Go code, main\.go/);
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.type('package main\nfunc main() { println("typed")');
  await page.keyboard.press("ControlOrMeta+Enter");
  await expect(go.getByLabel("Program output")).toContainText("typed");

  await page.keyboard.press("Escape");
  await tabTo(page, /^Program output/);
  await tabTo(page, /^Mark as done/);
  await page.keyboard.press("Space");
  await expect(page.getByRole("button", { name: "Done", exact: true })).toBeFocused();

  await tabTo(page, /^Next/);
  await tabTo(page, /^Home/);
  await tabTo(page, /^Lessons/);
  await page.keyboard.press("Enter");
  await expect(page.getByRole("navigation", { name: "All lessons" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("button", { name: "Lessons" })).toBeFocused();

  await tabTo(page, /^Reset Go/);
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "Keep my changes" })).toBeFocused();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(go.getByRole("textbox")).toContainText("Moonlight Cinema");
  await expect(page.getByRole("button", { name: "Reset Go" })).toBeFocused();
});
