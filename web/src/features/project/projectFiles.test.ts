import { describe, expect, it } from "vitest";
import { parseSteps } from "./projectFiles";

const text = (body = "", header = "") => `---\ntitle: Setup\nslug: setup\nsummary: Start.\n${header}---\n\n## What you build\n\n## Build it\n\n${body}\n\n## Try it\n`;
const spring = "class A {\n    // region b\n    int b() {\n        return 1;\n    }\n    // endregion\n}\n";
const sources = new Map([
  ["url-shortener/main.go", "package main // final\n"],
  ["url-shortener/internal/link/code.go", "package link\n"],
  ["url-shortener-spring/src/main/java/A.java", spring],
]);
const parse = (files: Record<string, string>) => parseSteps(new Map(Object.entries(files)), sources, { app: "url-shortener", java: "url-shortener-spring" });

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

describe("a course whose files change", () => {
  const chapter = (slug: string, body: string, header = "section: one\n") => text(body, header).replace("slug: setup", `slug: ${slug}`);
  const parseCourse = (files: Record<string, string>) => parseSteps(new Map(Object.entries(files)), sources, { java: "url-shortener-spring", sections: ["one", "two"] });
  const whole = "```go file=main.go\n```";
  const change = "```go file=main.go change\n```";
  const first = { "01-a/step.md": chapter("a", whole), "01-a/files/main.go": "one\ntwo\n" };

  it("shows only the changes, and keeps the whole file for copying", () => {
    const [, second] = parseCourse({ ...first, "02-b/step.md": chapter("b", change, "section: two\n"), "02-b/files/main.go": "one\n2\n" });
    expect(second).toMatchObject({ section: "two", files: { "main.go": "one\n2\n" } });
    expect(second?.text).toContain("```go change=main.go\n one\n-two\n+2\n```");
  });

  it("compares with the last chapter that had the file", () => {
    const steps = parseCourse({ ...first, "02-b/step.md": chapter("b", ""), "03-c/step.md": chapter("c", change), "03-c/files/main.go": "one\n" });
    expect(steps[2]?.text).toContain("\n one\n-two\n```");
  });

  it("deletes files", () => {
    const deleting = { "02-b/step.md": chapter("b", "Delete `main.go`.", "section: one\ndeletes: main.go\n") };
    expect(() => parseCourse({ ...first, ...deleting, "03-c/step.md": chapter("c", change), "03-c/files/main.go": "one\n" })).toThrow("main.go is new");
  });

  it.each([
    ["changes of a new file", { "01-a/step.md": chapter("a", change), "01-a/files/main.go": "" }, "main.go is new"],
    ["a file that is only in the finished app", { "01-a/step.md": chapter("a", whole) }, "there is no file main.go"],
    ["a file without a change", { ...first, "02-b/step.md": chapter("b", whole), "02-b/files/main.go": "one\ntwo\n" }, "is the same as before"],
    ["an unknown section", { "01-a/step.md": chapter("a", "", "section: three\n") }, 'unknown section "three"'],
    ["no section", { "01-a/step.md": chapter("a", "", "") }, "the header has no section"],
    ["sections in the wrong order", { "01-a/step.md": chapter("a", "", "section: two\n"), "02-b/step.md": chapter("b", "") }, "must come before"],
    ["deleting a file that isn't there", { "01-a/step.md": chapter("a", "`x.go`", "section: one\ndeletes: x.go\n") }, "can't delete x.go"],
    ["deleting without saying so", { ...first, "02-b/step.md": chapter("b", "", "section: one\ndeletes: main.go\n") }, "doesn't say that main.go is deleted"],
  ])("refuses %s", (_, files, problem) => {
    expect(() => parseCourse(files as Record<string, string>)).toThrow(problem);
  });

  it("copies a folder, whose files can change later", () => {
    const copying = (body: string) => chapter("a", body, "section: one\ncopies: app-rescue/shop\n");
    const rescue = new Map([...sources, ["app-rescue/shop/main.go", "one\ntwo\n"], ["app-rescue/shop/x/schema.sql", "SQL\n"], ["app-rescue/README.md", "no"]]);
    const parse = (files: Record<string, string>) => parseSteps(new Map(Object.entries(files)), rescue, { java: "url-shortener-spring", sections: ["one", "two"] });
    const copied = { "01-a/step.md": copying("Copy `projects/app-rescue/shop`.") };
    const change = "```go file=shop/main.go change\n```";
    const steps = parse({ ...copied, "02-b/step.md": chapter("b", change), "02-b/files/shop/main.go": "one\n2\n" });
    expect(steps[1]?.text).toContain(" one\n-two\n+2\n");
    expect(() => parse({ ...copied, "02-b/step.md": chapter("b", "`shop/x/schema.sql`", "section: one\ndeletes: shop/x/schema.sql\n") })).not.toThrow();
    expect(() => parse({ "01-a/step.md": copying("Copy it.") })).toThrow("doesn't say that projects/app-rescue/shop is copied");
    expect(() => parseCourse(copied)).toThrow("there is no folder app-rescue/shop");
    expect(() => parse({ ...copied, "02-b/step.md": copying("Copy `projects/app-rescue/shop`.").replace("slug: a", "slug: b") })).toThrow("shop/main.go is already there");
  });

  it("shows the changes of a moved file", () => {
    const second = (info: string, header = "section: one\ndeletes: main.go\n") =>
      parseCourse({ ...first, "02-b/step.md": chapter("b", `Move \`main.go\`.\n\n\`\`\`go ${info}\n\`\`\``, header), "02-b/files/web/main.go": "one\n2\n" })[1];
    expect(second("file=web/main.go from=main.go change")).toMatchObject({ files: { "web/main.go": "one\n2\n" } });
    expect(second("file=web/main.go from=main.go change")?.text).toContain("```go change=web/main.go\n one\n-two\n+2\n```");
    expect(() => second("file=web/main.go from=gone.go change", "section: one\ndeletes: gone.go\n")).toThrow("gone.go is new");
    expect(() => second("file=web/main.go from=main.go change", "section: one\n")).toThrow("main.go was moved, so it must be deleted");
  });
});

describe("a course with bug hunts", () => {
  const solution = "```go solution=01-one/price_test.go\n```";
  const hunt = (body: string) => `\n## Bug hunt\n\n${body}\n`;
  const good = hunt(`Test the price.\n\n\`\`\`bash\ngo run ./hunt 1\n\`\`\`\n\n${solution}`);
  const chapter = (slug: string, end = "", section = "one") => text("", `section: ${section}\n`).replace("slug: setup", `slug: ${slug}`) + end;
  const withHunts = new Map([...sources, ["resi-workshop/_solutions/01-one/price_test.go", "package price\n"], ["resi-workshop/_solutions/02-two/price_test.go", "package price\n"]]);
  const parseHunts = (files: Record<string, string>) => parseSteps(new Map(Object.entries(files)), withHunts, { java: "url-shortener-spring", sections: ["one", "two"], hunts: "resi-workshop" });

  it("ends a section with a hunt, and shows our solution", () => {
    const steps = parseHunts({ "01-a/step.md": chapter("a"), "02-b/step.md": chapter("b", good) });
    expect(steps[1]?.text).toContain("```go solution=01-one/price_test.go\npackage price\n```");
  });

  it("shows Java code that isn't Spring", () => {
    const [step] = parseHunts({ "01-a/step.md": chapter("a", good).replace("## Try it", "```java java=A.java region=b\n```\n\n## Try it") });
    expect(step?.text).toContain("```java java=A.java region=b\nint b() {");
  });

  it.each([
    ["a section without a hunt", { "01-a/step.md": chapter("a") }, 'Project step 01-a: the last chapter of the section "one" needs a bug hunt'],
    ["an earlier section without a hunt", { "01-a/step.md": chapter("a"), "02-b/step.md": chapter("b", "", "two") }, 'Project step 01-a: the last chapter of the section "one"'],
    ["a hunt in the middle of a section", { "01-a/step.md": chapter("a", good), "02-b/step.md": chapter("b", good) }, "only the last chapter of a section has a bug hunt"],
    ["a hunt without a solution", { "01-a/step.md": chapter("a", hunt("```bash\ngo run ./hunt 1\n```")) }, "must show a solution from _solutions/01-"],
    ["the solution of another hunt", { "01-a/step.md": chapter("a", good.replace("01-one", "02-two")) }, "must show a solution from _solutions/01-"],
    ["a solution that isn't there", { "01-a/step.md": chapter("a", good.replace("price_test", "gone_test")) }, "there is no solution 01-one/gone_test.go"],
    ["the command of another hunt", { "01-a/step.md": chapter("a", good.replace("hunt 1", "hunt 11")) }, "must name the command go run ./hunt 1"],
  ])("refuses %s", (_, files, problem) => {
    expect(() => parseHunts(files as Record<string, string>)).toThrow(problem);
  });

  it("refuses a hunt in a project without hunts", () => {
    expect(() => parse({ "01-setup/step.md": text() + good })).toThrow("must have these headings");
  });
});
