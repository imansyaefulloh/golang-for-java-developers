import { describe, expect, it } from "vitest";
import { loadStep, projects } from "./steps";

const chapters = (["web-app", "testing"] as const).flatMap((project) => projects[project].map(({ slug }) => ({ project, slug })));

describe("the chapters of the courses", () => {
  it("has chapters in every project", () => {
    for (const [name, steps] of Object.entries(projects)) expect(steps, name).not.toHaveLength(0);
  });

  it.each(chapters)("$project/$slug fits the page and the reader", async ({ project, slug }) => {
    const { text: whole, program } = await loadStep(project, slug);
    const [text = ""] = whole.split("\n\n## Bug hunt\n"); // A hunt comes after the chapter itself.
    expect(whole, "tables are not supported").not.toMatch(/^\s*\|/m);
    expect(text, "ends with a link to the documentation").toMatch(/\nRead more: \[.+\]\(https:\/\/\S+\)\.$/);
    for (const file of Object.values(program?.code ?? {}).flat()) {
      // Longer lines don't fit next to each other on a laptop. A tab is four wide.
      for (const line of file.content.split("\n")) expect(line.replaceAll("\t", "    ").length, line).toBeLessThanOrEqual(62);
    }
  });
});
