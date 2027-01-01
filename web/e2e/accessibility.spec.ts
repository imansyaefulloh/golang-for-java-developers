import AxeBuilder from "@axe-core/playwright";
import { coursePaths, lessonSlugs, projectPaths } from "./lessons";
import { expect, test, type Page } from "./test";

/** What breaks WCAG 2.2 AA on the page as it is now. */
async function violations(page: Page) {
  const { violations } = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa", "best-practice"]).analyze();
  return violations.map(({ id, nodes }) => ({ id, where: nodes.map(({ target }) => target.join(" ")) }));
}

for (const colorScheme of ["light", "dark"] as const) {
  for (const width of [375, 768, 1440]) {
    test.describe(`${colorScheme}, ${width} px`, () => {
      test.use({ colorScheme, viewport: { width, height: 900 }, reducedMotion: "reduce" });

      test("the home page is accessible", async ({ page }) => {
        await page.goto("/");
        await page.evaluate(() => localStorage.setItem("gfj:progress", '{"done":["hello-go"]}'));
        await page.reload();
        await expect(page.getByText("1 of 28 lessons done")).toBeVisible();
        expect(await violations(page)).toEqual([]);
      });

      test("the course pages are accessible", async ({ page }) => {
        await page.goto("/");
        await page.evaluate(() => localStorage.setItem("gfj:progress", '{"done":["hello-go","project/setup","web-app/first-page","testing/check-by-hand"]}'));
        for (const path of coursePaths) {
          await page.goto(path);
          await page.locator("main details").evaluateAll((all) => all.forEach((section) => ((section as HTMLDetailsElement).open = true)));
          await expect(page.getByText("Done", { exact: true })).toBeVisible();
          expect(await violations(page), path).toEqual([]);
        }
      });

      test("a lesson is accessible", async ({ page }) => {
        await page.goto("/lessons/errors-instead-of-exceptions");
        const go = page.getByRole("region", { name: "Go", exact: true });
        await expect(go.getByRole("textbox")).toBeVisible();
        expect(await violations(page)).toEqual([]);

        // With output, errors and an edit.
        await go.getByRole("textbox").click();
        await page.keyboard.press("ControlOrMeta+a");
        await page.keyboard.insertText('package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println(1) // one\n\tpanic("oh")\n}\n');
        await go.getByRole("button", { name: "Run Go" }).click();
        await expect(go.getByText("Errors", { exact: true })).toBeVisible();
        expect(await violations(page)).toEqual([]);

        await go.getByRole("button", { name: "Reset Go" }).click();
        await expect(page.getByRole("alertdialog")).toBeVisible();
        expect(await violations(page)).toEqual([]);
        await page.keyboard.press("Escape");

        await page.getByRole("button", { name: "Lessons" }).click();
        await expect(page.getByRole("navigation", { name: "All lessons" })).toBeVisible();
        expect(await violations(page)).toEqual([]);
      });
    });
  }
}

for (const slug of lessonSlugs) {
  test(`${slug} is accessible in both themes`, async ({ page }) => {
    for (const colorScheme of ["light", "dark"] as const) {
      await page.emulateMedia({ colorScheme, reducedMotion: "reduce" });
      await page.goto(`/lessons/${slug}`);
      await expect(page.locator("html")).toHaveAttribute("data-theme", colorScheme);
      await expect(page.getByRole("region", { name: "Go", exact: true }).getByRole("textbox")).toBeVisible();
      expect(await violations(page)).toEqual([]);
    }
  });
}

for (const path of projectPaths) {
  test(`${path} is accessible in both themes`, async ({ page }) => {
    for (const colorScheme of ["light", "dark"] as const) {
      for (const width of [375, 1440]) {
        await page.setViewportSize({ width, height: 900 });
        await page.emulateMedia({ colorScheme, reducedMotion: "reduce" });
        await page.goto(path);
        await expect(page.getByRole("heading", { level: 2, name: "Build it" })).toBeAttached();
        for (const summary of await page.locator("summary").all()) await summary.click();
        // The bar at the bottom covers different code on every page. Axe would measure only the visible part of a button behind it.
        await page.locator(".sticky.bottom-0").evaluateAll((bars) => bars.forEach((bar) => ((bar as HTMLElement).style.position = "static")));
        expect(await violations(page)).toEqual([]);
      }
    }
  });
}

for (const [id, name] of Object.entries({ gruvbox: "Gruvbox", "monokai-pro": "Monokai Pro", material: "Material Theme", dracula: "Dracula" })) {
  test(`the scheme ${name} is accessible in both themes`, async ({ page }) => {
    for (const colorScheme of ["light", "dark"] as const) {
      await page.emulateMedia({ colorScheme, reducedMotion: "reduce" });
      await page.goto("/");
      await page.getByRole("button", { name: "Color scheme" }).click();
      await page.getByRole("menuitemradio", { name }).click();
      await expect(page.locator("html")).toHaveAttribute("data-scheme", id);
      expect(await violations(page)).toEqual([]);

      // It is still there on the other pages.
      await page.goto("/web-app/strange-names");
      await expect(page.locator("html")).toHaveAttribute("data-scheme", id);
      await expect(page.getByRole("region", { name: "Go", exact: true }).getByRole("textbox")).toBeVisible();
      expect(await violations(page)).toEqual([]);
    }
  });
}
