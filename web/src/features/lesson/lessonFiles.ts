import { languages, sections, type Language, type Lesson, type Mode, type SectionId, type SourceFile } from "./lessonTypes.ts";

const headings = ["The task", "How Go does it", "Watch out for", "Try this"];
const mainFiles: Record<Language, string> = { java: "Main.java", go: "main.go" };

/** The same rules as in server/internal/job/job.go. */
const sourcePaths: Record<Language, RegExp> = {
  java: /^([a-z][a-z0-9]*\/)?[A-Z][A-Za-z0-9_]*\.java$/,
  go: /^([a-z][a-z0-9]*\/)?[a-z][a-z0-9_]*\.go$/,
};

const testFiles: Record<Language, RegExp> = { java: /^[A-Za-z0-9_]+Test\.java$/, go: /^[a-z0-9_]+_test\.go$/ };

/**
 * Turns the files of all lessons into lessons, sorted by their number. The keys
 * are paths such as "01-hello-go/lesson.md". Every mistake is an error that
 * names the lesson, because it stops the build.
 */
export function parseLessons(files: ReadonlyMap<string, string>): Lesson[] {
  const folders = new Map<string, Map<string, string>>();
  for (const [path, content] of files) {
    const [folder = "", ...rest] = path.split("/");
    if (!folders.has(folder)) folders.set(folder, new Map());
    folders.get(folder)?.set(rest.join("/"), content);
  }
  if (folders.size === 0) throw new Error("There are no lessons");

  const slugs = new Map<string, string>();
  const numbers = new Map<number, string>();
  const lessons = [...folders].sort().map(([folder, contents]) => {
    const fail = (problem: string): never => {
      throw new Error(`Lesson ${folder}: ${problem}`);
    };
    const lesson = parseLesson(folder, contents, fail);

    const sameSlug = slugs.get(lesson.slug);
    if (sameSlug) fail(`the slug "${lesson.slug}" is already used by ${sameSlug}`);
    slugs.set(lesson.slug, folder);
    const sameNumber = numbers.get(lesson.number);
    if (sameNumber) fail(`the number ${lesson.number} is already used by ${sameNumber}`);
    numbers.set(lesson.number, folder);
    return lesson;
  });
  return lessons.sort((a, b) => a.number - b.number);
}

export type Fail = (problem: string) => never;

function parseLesson(folder: string, files: ReadonlyMap<string, string>, fail: Fail): Lesson {
  const number = Number(/^(\d+)-[a-z0-9-]+$/.exec(folder)?.[1]);
  if (!number) fail("the folder's name must look like 01-hello-go");

  const text = files.get("lesson.md") ?? fail("lesson.md is missing");
  files = new Map([...files].filter(([path]) => path !== "lesson.md"));
  const { values, body: explanation } = parseText(text, { title: "", slug: "", section: "", summary: "", output: "fixed", mode: "run" }, fail);
  const info = checkInfo(values, fail);
  checkHeadings(explanation, headings, fail);
  return { number, ...info, explanation: explanation.trim(), code: parseCode(files, info.mode, fail) };
}

/** Reads both programs and checks that nothing is missing. */
export function parseCode(files: ReadonlyMap<string, string>, mode: Mode, fail: Fail): Record<Language, SourceFile[]> {
  const code: Record<Language, SourceFile[]> = { java: [], go: [] };
  for (const [path, content] of files) {
    if (path === "expected/java.txt" || path === "expected/go.txt") continue;
    const language = languages.find((l) => path.startsWith(`${l}/`));
    const source = language && path.slice(language.length + 1);
    if (!source || !sourcePaths[language].test(source)) return fail(`${path} doesn't belong here`);
    code[language].push({ path: source, content });
  }
  for (const language of languages) {
    if (mode === "run" && !files.has(`${language}/${mainFiles[language]}`)) fail(`${language}/${mainFiles[language]} is missing`);
    if (mode === "test" && !code[language].some(({ path }) => testFiles[language].test(path))) fail(`${language} has no file with tests`);
    if (!files.has(`expected/${language}.txt`)) fail(`expected/${language}.txt is missing`);
    const isMain = (file: SourceFile) => (file.path === mainFiles[language] ? 0 : 1);
    code[language].sort((a, b) => isMain(a) - isMain(b) || (a.path < b.path ? -1 : 1));
  }
  return code;
}

export function checkHeadings(text: string, wanted: string[], fail: Fail) {
  const found = [...text.replace(/^```[\s\S]*?^```/gm, "").matchAll(/^## (.*)$/gm)].map((match) => match[1]);
  if (found.join() !== wanted.join()) fail(`the text must have these headings, in this order: ${wanted.join(", ")}`);
}

/** Splits a text into its header's values and the rest. The defaults name all entries that are allowed. */
export function parseText(text: string, defaults: Record<string, string>, fail: Fail) {
  const [, header = "", body = ""] = /^---\n([\s\S]*?)\n---\n([\s\S]*)$/.exec(text) ?? fail("the text must start with a header between --- lines");
  const values = { ...defaults };
  for (const line of header.split("\n").filter((l) => l.trim() !== "")) {
    const [, key = "", value = ""] = /^([a-z]+):(.*?)(\s+#.*)?$/.exec(line) ?? fail(`can't read the header line "${line}"`);
    if (!(key in values)) fail(`the header has an unknown entry "${key}"`);
    values[key] = value.trim().replace(/^"(.*)"$/, "$1");
  }
  for (const [key, value] of Object.entries(values)) if (!value) fail(`the header has no ${key}`);
  if (!/^[a-z0-9]+(-[a-z0-9]+)*$/.test(values.slug ?? "")) fail(`the slug "${values.slug}" must look like hello-go`);
  return { values, body };
}

function checkInfo(values: Record<string, string>, fail: Fail) {
  const { title = "", slug = "", section = "", summary = "", output, mode } = values;
  if (!(section in sections)) fail(`unknown section "${section}"`);
  if (output !== "fixed" && output !== "varies") fail(`output is "${output}", but must be fixed or varies`);
  if (mode !== "run" && mode !== "test") fail(`mode is "${mode}", but must be run or test`);
  return { title, slug, summary, section: section as SectionId, mode: mode as Mode };
}
