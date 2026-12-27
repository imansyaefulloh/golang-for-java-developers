import { describe, expect, it } from "vitest";
import { allLessons, findLesson, loadLesson } from "./lessons";

describe("the lessons of the site", () => {
  it("start with lesson 1", () => {
    expect(allLessons[0]).toMatchObject({ number: 1, slug: "hello-go" });
  });

  it.each(allLessons.map(({ slug }) => slug))("%s loads and is well described", async (slug) => {
    const { explanation, code } = await loadLesson(slug);
    const words = /## How Go does it\n([\s\S]*?)\n## Watch/.exec(explanation)?.[1]?.replace(/```[\s\S]*?```/g, "").split(/\s+/).length ?? 0;
    expect(words).toBeGreaterThanOrEqual(150);
    expect(words).toBeLessThanOrEqual(400);
    const changes = /## Try this\n([\s\S]*)$/.exec(explanation)?.[1]?.match(/^\d\. /gm)?.length;
    expect(changes).toBeGreaterThanOrEqual(1);
    expect(changes).toBeLessThanOrEqual(3);
    expect(explanation, "tables are not supported").not.toMatch(/^\s*\|/m);
    for (const files of Object.values(code)) {
      expect(files.map(({ content }) => content).join("").split("\n").length).toBeLessThanOrEqual(65);
      // Longer lines don't fit next to each other on a laptop. A tab is four wide.
      for (const line of files.flatMap(({ content }) => content.split("\n"))) {
        expect(line.replaceAll("\t", "    ").length, line).toBeLessThanOrEqual(62);
      }
    }
  });

  it("knows which addresses exist", async () => {
    expect(findLesson("hello-go")?.number).toBe(1);
    expect(findLesson("nope")).toBeUndefined();
    await expect(loadLesson("nope")).rejects.toThrow("nope");
  });
});
