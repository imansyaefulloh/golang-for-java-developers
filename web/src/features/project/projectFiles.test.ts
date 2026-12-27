import { describe, expect, it } from "vitest";
import { parseSteps } from "./projectFiles";

const text = (body = "", header = "") => `---\ntitle: Setup\nslug: setup\nsummary: Start.\n${header}---\n\n## What you build\n\n## Build it\n\n${body}\n\n## Try it\n`;
const spring = "class A {\n    // region b\n    int b() {\n        return 1;\n    }\n    // endregion\n}\n";
const sources = new Map([
  ["url-shortener/main.go", "package main // final\n"],
  ["url-shortener/internal/link/code.go", "package link\n"],
  ["url-shortener-spring/src/main/java/A.java", spring],
]);
const parse = (files: Record<string, string>) => parseSteps(new Map(Object.entries(files)), sources);

describe("parseSteps", () => {
  it("puts files into the text, as they are after the step", () => {
    const [step] = parse({
      "01-setup/step.md": text("```go file=main.go\n```\n\n```go file=internal/link/code.go\n```"),
      "01-setup/files/main.go": "package main // early\n",
    });
    expect(step).toMatchObject({ number: 1, slug: "setup", title: "Setup", summary: "Start." });
    expect(step?.text).toContain("```go file=main.go\npackage main // early\n```");
    expect(step?.text).toContain("```go file=internal/link/code.go\npackage link\n```");
    expect(step?.program).toBeUndefined();
  });

  it("shows a part of the Spring code without its indentation, or all of it without marks", () => {
    const [step] = parse({ "01-setup/step.md": text("```java spring=A.java region=b\n```\n\n```java spring=A.java\n```") });
    expect(step?.text).toContain("region=b\nint b() {\n    return 1;\n}\n```");
    expect(step?.text).toContain("spring=A.java\nclass A {\n    int b() {\n        return 1;\n    }\n}\n```");
  });

  it("finds the programs of a step", () => {
    const [step] = parse({
      "01-setup/step.md": text(),
      "01-setup/go/main.go": "package main\n",
      "01-setup/java/Main.java": "class Main {}\n",
      "01-setup/expected/go.txt": "",
      "01-setup/expected/java.txt": "",
    });
    expect(step?.program).toMatchObject({ mode: "run", code: { go: [{ path: "main.go" }], java: [{ path: "Main.java" }] } });
  });

  it.each([
    ["an unknown file", { "01-setup/step.md": text("```go file=gone.go\n```") }, "there is no file gone.go"],
    ["an unknown region", { "01-setup/step.md": text("```java spring=A.java region=gone\n```") }, "A.java has no region gone"],
    ["code in the text instead of the file", { "01-setup/step.md": text("```go file=main.go\npackage x\n```") }, "must be empty"],
    ["a file that isn't shown", { "01-setup/step.md": text(), "01-setup/files/a.go": "" }, "files/a.go isn't shown"],
    ["missing headings", { "01-setup/step.md": "---\ntitle: a\nslug: a\nsummary: a\n---\n" }, "must have these headings"],
    ["a gap in the numbers", { "02-setup/step.md": text() }, "must start with the step's number, 1"],
    ["one program only", { "01-setup/step.md": text(), "01-setup/go/main.go": "", "01-setup/expected/go.txt": "" }, "java/Main.java is missing"],
  ])("refuses %s", (_, files, problem) => {
    expect(() => parse(files as Record<string, string>)).toThrow(problem);
  });
});
