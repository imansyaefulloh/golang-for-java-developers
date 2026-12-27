import { describe, expect, it } from "vitest";
import { parseLessons } from "./lessonFiles";

const text = (header: string, body = "\n## The task\n\nA\n\n## How Go does it\n\nB\n\n## Watch out for\n\nC\n\n## Try this\n\nD\n") =>
  `---\n${header}\n---\n${body}`;
const header = (slug: string) => `title: "Hello: Go"\nslug: ${slug}\nsection: basics\nsummary: A summary.`;

function folder(name: string, slug: string, changes: Record<string, string | undefined> = {}) {
  const files: Record<string, string | undefined> = {
    "lesson.md": text(header(slug)),
    "java/Main.java": "java",
    "go/main.go": "go",
    "expected/java.txt": "out",
    "expected/go.txt": "out",
    ...changes,
  };
  return Object.entries(files).flatMap(([path, content]) => (content === undefined ? [] : [[`${name}/${path}`, content] as const]));
}

const parse = (...folders: ReturnType<typeof folder>[]) => parseLessons(new Map(folders.flat()));

describe("parseLessons", () => {
  it("reads a lesson", () => {
    const [lesson] = parse(folder("07-slices", "slices"));
    expect(lesson).toMatchObject({ number: 7, slug: "slices", title: "Hello: Go", section: "basics", summary: "A summary." });
    expect(lesson?.explanation).toMatch(/^## The task/);
    expect(lesson?.code).toEqual({ java: [{ path: "Main.java", content: "java" }], go: [{ path: "main.go", content: "go" }] });
  });

  it("sorts lessons by number, not by name", () => {
    const slugs = parse(folder("10-b", "b"), folder("09-c", "c"), folder("100-a", "a")).map(({ slug }) => slug);
    expect(slugs).toEqual(["c", "b", "a"]);
  });

  it("puts the main file first and the others in order", () => {
    const [lesson] = parse(folder("01-a", "a", { "go/store/b.go": "2", "go/account.go": "1" }));
    expect(lesson?.code.go.map(({ path }) => path)).toEqual(["main.go", "account.go", "store/b.go"]);
  });

  it("accepts comments in the header", () => {
    const [lesson] = parse(folder("01-a", "a", { "lesson.md": text(`${header("a")}\noutput: varies  # the order can change`) }));
    expect(lesson?.slug).toBe("a");
  });

  it("runs tests if the header says so", () => {
    const [run] = parse(folder("01-a", "a"));
    expect(run?.mode).toBe("run");
    const [lesson] = parse(
      folder("28-t", "t", {
        "lesson.md": text(`${header("t")}\nmode: test`),
        "java/Main.java": undefined,
        "java/PriceTest.java": "3",
        "java/Price.java": "2",
        "go/main.go": undefined,
        "go/price_test.go": "2",
        "go/price.go": "1",
      }),
    );
    expect(lesson?.mode).toBe("test");
    expect(lesson?.code.go.map(({ path }) => path)).toEqual(["price.go", "price_test.go"]);
    expect(lesson?.code.java.map(({ path }) => path)).toEqual(["Price.java", "PriceTest.java"]);
  });

  it.each([
    ["an unknown mode", { "lesson.md": text(`${header("a")}\nmode: fast`) }, 'mode is "fast"'],
    ["tests without a test file", { "lesson.md": text(`${header("a")}\nmode: test`) }, "java has no file with tests"],
    ["a missing program", { "go/main.go": undefined }, "go/main.go is missing"],
    ["a missing expected output", { "expected/java.txt": undefined }, "expected/java.txt is missing"],
    ["a missing text", { "lesson.md": undefined }, "lesson.md is missing"],
    ["an unknown file", { "notes.txt": "x" }, "notes.txt doesn't belong here"],
    ["a file that the runner refuses", { "go/Bad-Name.go": "x" }, "go/Bad-Name.go doesn't belong here"],
    ["no header", { "lesson.md": "## The task" }, "must start with a header"],
    ["an incomplete header", { "lesson.md": text(header("a").replace("summary: A summary.", "")) }, "the header has no summary"],
    ["an empty value", { "lesson.md": text(header("a").replace("A summary.", "")) }, "the header has no summary"],
    ["an unknown header", { "lesson.md": text(`${header("a")}\nlevel: 3`) }, 'the header has an unknown entry "level"'],
    ["an unknown section", { "lesson.md": text(header("a").replace("basics", "magic")) }, 'unknown section "magic"'],
    ["an unknown output", { "lesson.md": text(`${header("a")}\noutput: random`) }, 'output is "random"'],
    ["a bad slug", { "lesson.md": text(header("Not good")) }, 'the slug "Not good"'],
    ["a missing part", { "lesson.md": text(header("a"), "\n## The task\n\n## Try this\n") }, "must have these headings, in this order"],
  ])("names the lesson with %s", (_, changes, message) => {
    const read = () => parse(folder("03-broken", "a", changes));
    expect(read).toThrow(message);
    expect(read).toThrow("03-broken");
  });

  it("names both lessons that share a slug or a number", () => {
    expect(() => parse(folder("01-a", "same"), folder("02-b", "same"))).toThrow('02-b: the slug "same" is already used by 01-a');
    expect(() => parse(folder("01-a", "a"), folder("01-b", "b"))).toThrow("01-b: the number 1 is already used by 01-a");
  });

  it("refuses a folder without a number", () => {
    expect(() => parse(folder("hello", "a"))).toThrow("hello: the folder's name must look like 01-hello-go");
  });

  it("refuses to build a site without lessons", () => {
    expect(() => parse()).toThrow("no lessons");
  });
});
