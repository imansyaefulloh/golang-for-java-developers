import { expect, test, type Page } from "./test";
import { lessonSlugs } from "./lessons";

/** A language's panel. On small screens, it is chosen first. */
async function panel(page: Page, language: "Java" | "Go") {
  const choice = page.getByRole("group", { name: "Language to show" }).getByRole("button", { name: language });
  if (await choice.isVisible()) await choice.click();
  return page.getByRole("region", { name: language, exact: true });
}

test("open, edit, run, reset and finish a lesson", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("link", { name: "Start with lesson 1" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("1. Hello, Go: program structure and variables");

  await page.getByRole("button", { name: "Run both" }).click();
  await expect((await panel(page, "Go")).getByLabel("Program output")).toContainText("Dewi: 3 tickets for 36 euros");
  await expect((await panel(page, "Java")).getByLabel("Program output")).toContainText("Dewi: 3 tickets for 36 euros");

  // Edit, and find the edit again after a reload.
  let go = await panel(page, "Go");
  await go.getByText('"Moonlight Cinema"').dblclick();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.insertText('package main\n\nimport "fmt"\n\nfunc main() { fmt.Println("<b>edited</b>") }\n');
  await page.reload();
  go = await panel(page, "Go");
  await expect(go.getByRole("textbox")).toContainText("edited");
  await go.getByRole("button", { name: "Run Go" }).click();
  await expect(go.getByLabel("Program output")).toHaveText("<b>edited</b>");

  await go.getByRole("button", { name: "Reset Go" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Reset" }).click();
  await expect(go.getByRole("textbox")).toContainText("Moonlight Cinema");

  await page.getByRole("button", { name: "Mark as done" }).click();
  await page.getByRole("link", { name: "Home" }).click();
  await expect(page.getByRole("link", { name: "Continue with lesson 2" })).toBeVisible();
  await expect(page.getByText("1 of 28 lessons done")).toBeVisible();
  await page.getByRole("link", { name: "Learn the language" }).click();
  await expect(page.getByRole("link", { name: /1 Hello, Go.*Done/ })).toBeVisible();
});

const edited = [
  ["Go", 'package main\n\nfunc main() { print("edited") }\n'],
  ["Java", 'class Main { public static void main(String[] a) { System.out.print("edited"); } }\n'],
] as const;

// The testing lesson has no main program. Its tests call this function.
const editedForTests = [
  ["Go", 'package shipping\n\nfunc Cost(grams int) (int, error) {\n\tprint("edited")\n\treturn 0, nil\n}\n'],
  ["Java", 'class Shipping { static int cost(int grams) { System.out.print("edited"); return 0; } }\n'],
] as const;

for (const slug of lessonSlugs) {
  test(`both programs of ${slug} can be run, edited and reset`, async ({ page }, { project }) => {
    await page.goto(`/lessons/${slug}`);
    await page.getByRole("button", { name: "Run both" }).click();
    for (const language of ["Go", "Java"] as const) {
      await expect((await panel(page, language)).getByRole("status")).toHaveText(`${language}: Finished`);
    }
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), "nothing scrolls sideways").toBe(true);
    if (project.name === "desktop") {
      // Everything is on the screen at once.
      await expect(page.getByRole("region", { name: "Explanation" })).toBeInViewport();
      for (const name of ["Go", "Java"]) {
        const region = page.getByRole("region", { name, exact: true });
        await expect(region.getByRole("textbox")).toBeInViewport();
        await expect(region.getByLabel("Program output")).toBeInViewport();
      }
    }

    for (const [language, code] of slug === "testing" ? editedForTests : edited) {
      const region = await panel(page, language);
      const editor = region.getByRole("textbox");
      // The editor draws only the lines near the visible ones, so the beginning is compared.
      const beginning = async () => (await editor.innerText()).slice(0, 200);
      const original = await beginning();
      await editor.click();
      await page.keyboard.press("ControlOrMeta+a");
      await page.keyboard.insertText(code);
      await region.getByRole("button", { name: `Run ${language}` }).click();
      await expect(region.getByLabel("Program output")).toContainText("edited");
      await region.getByRole("button", { name: `Reset ${language}` }).click();
      await page.getByRole("alertdialog").getByRole("button", { name: "Reset" }).click();
      await expect.poll(beginning).toBe(original);
      expect(await page.evaluate(() => Object.keys(localStorage).filter((key) => key.startsWith("gfj:code:")))).toEqual([]);
    }
  });
}

const attempts = [
  { name: "a compile error", code: "x := 1", says: "Go: The program doesn't compile.", errors: "declared and not used: x" },
  { name: "a crash", code: 'panic("oh no")', says: "Go: The program failed with exit code 2.", errors: "panic: oh no" },
  { name: "a timeout", code: "for {}", says: /longer than 15 seconds/ },
  { name: "too much memory", code: "var all [][]byte; for { b := make([]byte, 50_000_000); for i := range b { b[i] = 1 }; all = append(all, b) }", says: /more memory than the 400 MB/ },
  { name: "too much output", code: 'for { println("again") }', says: /printed more than 64 KB/ },
];

for (const { name, code, says, errors } of attempts) {
  test(`explains ${name}`, async ({ page }, { project }) => {
    test.skip(project.name === "phone", "The same on every screen");
    await page.goto("/lessons/hello-go");
    const go = await panel(page, "Go");
    await go.getByRole("textbox").click();
    await page.keyboard.press("ControlOrMeta+a");
    await page.keyboard.insertText(`package main\n\nfunc main() { ${code} }\n`);
    await go.getByRole("button", { name: "Run Go" }).click();
    await expect(go.getByRole("status")).toHaveText(says);
    if (errors) await expect(go.getByLabel("Program output")).toContainText(errors);
  });
}

test("the links in the footer are only as wide as their text", async ({ page }) => {
  await page.goto("/lessons/types-and-zero-values");
  const footer = page.getByRole("navigation", { name: "Lessons before and after" });
  const width = async (name: RegExp) => {
    const link = footer.getByRole("link", { name });
    await expect(link).toBeVisible();
    return link.evaluate((element) => {
      const content = document.createRange();
      content.selectNodeContents(element);
      return { link: element.getBoundingClientRect().width, content: content.getBoundingClientRect().width };
    });
  };
  for (const name of [/^Previous/, /^Next/]) {
    const { link, content } = await width(name);
    expect(link - content, `${name} has empty space`).toBeLessThanOrEqual(20);
  }
  // The button stays in the middle, however long the titles are.
  const button = await footer.getByRole("button", { name: "Mark as done" }).boundingBox();
  const middle = (button?.x ?? 0) + (button?.width ?? 0) / 2;
  expect(Math.abs(middle - (page.viewportSize()?.width ?? 0) / 2)).toBeLessThanOrEqual(2);
});
