import { describe, expect, it } from "vitest";
import { simpleLines } from "@/features/lesson/simpleColors";
import { blockInfo } from "./projectFiles";
import { loadStep, projects } from "./steps";

/** Only the output of programs and files without a format are plain. */
const plain = ["", "text"];
const withParser = ["go", "java", "html"];

/** The language of each file that isn't named after it. */
const languages: Record<string, string> = {
  sh: "bash", "post-receive": "bash", crontab: "crontab", Dockerfile: "dockerfile", template: "nginx", sha256: "checksums", example: "properties",
  gitignore: "gitignore", dockerignore: "gitignore", yml: "yaml", svg: "html", txt: "text",
};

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

  const all = (["project", "web-app", "testing"] as const).flatMap((project) => projects[project].map(({ slug }) => ({ project, slug })));

  it.each(all)("$project/$slug has colors in its code", async ({ project, slug }) => {
    const { text: whole } = await loadStep(project, slug);
    for (const [, indent = "", language = "", info = "", code = ""] of whole.matchAll(/^( *)```(\S*) ?(.*)\n([^]*?)^ *```$/gm)) {
      const { file, change = file } = blockInfo(info);
      const ending = change?.split(/[/.]/).at(-1) ?? "";
      // A recorded page is a .txt file, but contains HTML.
      if (change && !(ending === "txt" && language === "html")) expect(language, change).toBe(languages[ending] ?? ending);
      if (plain.includes(language) || withParser.includes(language)) continue;
      // Blocks in a list are indented, and the changes of a file have a mark before each line.
      const lines = code.split("\n").map((line) => (info.startsWith("change=") ? line.slice(1) : line.slice(indent.length)));
      expect(simpleLines(lines.join("\n"), language)?.flat().some(({ className }) => className), `colors in a ${language} block:\n${code}`).toBe(true);
    }
  });
});
