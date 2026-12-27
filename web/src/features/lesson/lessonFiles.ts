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

type Fail = (problem: string) => never;

function parseLesson(folder: string, files: ReadonlyMap<string, string>, fail: Fail): Lesson {
  const number = Number(/^(\d+)-[a-z0-9-]+$/.exec(folder)?.[1]);
  if (!number) fail("the folder's name must look like 01-hello-go");

  const text = files.get("lesson.md") ?? fail("lesson.md is missing");
  const code: Record<Language, SourceFile[]> = { java: [], go: [] };
  for (const [path, content] of files) {
    if (path === "lesson.md" || path === "expected/java.txt" || path === "expected/go.txt") continue;
    const language = languages.find((l) => path.startsWith(`${l}/`));
    const source = language && path.slice(language.length + 1);
    if (!source || !sourcePaths[language].test(source)) return fail(`${path} doesn't belong here`);
    code[language].push({ path: source, content });
  }
  const [, header, explanation = ""] = /^---\n([\s\S]*?)\n---\n([\s\S]*)$/.exec(text) ?? fail("lesson.md must start with a header between --- lines");
  const info = parseHeader(header ?? "", fail);
  for (const language of languages) {
    if (info.mode === "run" && !files.has(`${language}/${mainFiles[language]}`)) fail(`${language}/${mainFiles[language]} is missing`);
    if (info.mode === "test" && !code[language].some(({ path }) => testFiles[language].test(path))) fail(`${language} has no file with tests`);
    if (!files.has(`expected/${language}.txt`)) fail(`expected/${language}.txt is missing`);
    const isMain = (file: SourceFile) => (file.path === mainFiles[language] ? 0 : 1);
    code[language].sort((a, b) => isMain(a) - isMain(b) || (a.path < b.path ? -1 : 1));
  }

  const found = [...explanation.replace(/^```[\s\S]*?^```/gm, "").matchAll(/^## (.*)$/gm)].map((match) => match[1]);
  if (found.join() !== headings.join()) fail(`lesson.md must have these headings, in this order: ${headings.join(", ")}`);

  return { number, ...info, explanation: explanation.trim(), code };
}

function parseHeader(header: string, fail: Fail) {
  const values: Record<string, string> = { title: "", slug: "", section: "", summary: "", output: "fixed", mode: "run" };
  for (const line of header.split("\n").filter((l) => l.trim() !== "")) {
    const [, key = "", value = ""] = /^([a-z]+):(.*?)(\s+#.*)?$/.exec(line) ?? fail(`can't read the header line "${line}"`);
    if (!(key in values)) fail(`the header has an unknown entry "${key}"`);
    values[key] = value.trim().replace(/^"(.*)"$/, "$1");
  }
  const { title = "", slug = "", section = "", summary = "", output, mode } = values;
  for (const [key, value] of Object.entries(values)) if (!value) fail(`the header has no ${key}`);
  if (!(section in sections)) fail(`unknown section "${section}"`);
  if (output !== "fixed" && output !== "varies") fail(`output is "${output}", but must be fixed or varies`);
  if (mode !== "run" && mode !== "test") fail(`mode is "${mode}", but must be run or test`);
  if (!/^[a-z0-9]+(-[a-z0-9]+)*$/.test(slug)) fail(`the slug "${slug}" must look like hello-go`);
  return { title, slug, summary, section: section as SectionId, mode: mode as Mode };
}
