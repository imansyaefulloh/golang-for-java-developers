import { describe, expect, it } from "vitest";
import { loadStep, projects } from "./steps";

describe("the chapters of the web app", () => {
  it.each(projects["web-app"].map(({ slug }) => slug))("%s fits the page and the reader", async (slug) => {
    const { text, program } = await loadStep("web-app", slug);
    expect(text, "tables are not supported").not.toMatch(/^\s*\|/m);
    expect(text, "ends with a link to the documentation").toMatch(/\nRead more: \[.+\]\(https:\/\/\S+\)\.$/);
    for (const file of Object.values(program?.code ?? {}).flat()) {
      // Longer lines don't fit next to each other on a laptop. A tab is four wide.
      for (const line of file.content.split("\n")) expect(line.replaceAll("\t", "    ").length, line).toBeLessThanOrEqual(62);
    }
  });
});
