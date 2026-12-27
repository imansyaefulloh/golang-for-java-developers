import { checkHeadings, parseCode, parseText, type Fail } from "../lesson/lessonFiles.ts";
import type { LessonContent, Mode } from "../lesson/lessonTypes.ts";

const headings = ["What you build", "Build it", "Try it"];

/** What the lists of steps need. */
export type StepInfo = { number: number; slug: string; title: string; summary: string };

/** What only the step's own page needs. A program is there if the step can run on the site. */
export type StepContent = { text: string; program?: Pick<LessonContent, "code" | "mode"> };

export type Step = StepInfo & StepContent;

/**
 * Turns the project's files into steps. The keys of `files` are paths such as
 * "01-setup/step.md", and those of `sources` are paths in the folder "projects".
 * Every mistake is an error that names the step, because it stops the build.
 */
export function parseSteps(files: ReadonlyMap<string, string>, sources: ReadonlyMap<string, string>): Step[] {
  const folders = Map.groupBy(files, ([path]) => path.split("/")[0] ?? "");
  const steps = [...folders].sort(([a], [b]) => (a < b ? -1 : 1)).map(([folder, entries], index) => {
    const fail = (problem: string): never => {
      throw new Error(`Project step ${folder}: ${problem}`);
    };
    const contents = new Map(entries.map(([path, content]) => [path.slice(folder.length + 1), content]));
    return parseStep(folder, index + 1, contents, sources, fail);
  });
  const slugs = new Set(steps.map(({ slug }) => slug));
  if (slugs.size !== steps.length) throw new Error("Two project steps have the same slug");
  return steps;
}

function parseStep(folder: string, number: number, files: ReadonlyMap<string, string>, sources: ReadonlyMap<string, string>, fail: Fail): Step {
  if (!folder.startsWith(`${String(number).padStart(2, "0")}-`)) fail(`the folder's name must start with the step's number, ${number}`);
  const { values, body } = parseText(files.get("step.md") ?? fail("step.md is missing"), { title: "", slug: "", summary: "", mode: "run", output: "fixed" }, fail);
  const { title = "", slug = "", summary = "", mode } = values;
  if (mode !== "run" && mode !== "test") return fail(`mode is "${mode}", but must be run or test`);
  checkHeadings(body, headings, fail);

  const shown = new Set<string>();
  const text = body.trim().replace(/^```(\S+) (\S.*)\n([\s\S]*?)^```$/gm, (_, language: string, info: string, inside: string) => {
    if (inside !== "") fail(`the block "${info}" must be empty, because it shows a file`);
    return `\`\`\`${language} ${info}\n${readBlock(info, files, sources, shown, fail)}\`\`\``;
  });
  for (const path of files.keys()) {
    if (path.startsWith("files/") && !shown.has(path)) fail(`${path} isn't shown in the text`);
  }

  const program = new Map([...files].filter(([path]) => /^(java|go|expected)\//.test(path)));
  const info = { number, slug, title, summary, text };
  return program.size === 0 ? info : { ...info, program: { mode: mode as Mode, code: parseCode(program, mode as Mode, fail) } };
}

/**
 * Finds what a block shows: "file=main.go" is a whole file of the app as it is
 * after this step, and "spring=Codes.java region=next" a part of the Spring code.
 */
function readBlock(info: string, files: ReadonlyMap<string, string>, sources: ReadonlyMap<string, string>, shown: Set<string>, fail: Fail): string {
  const { file, spring, region } = blockInfo(info);
  if (file) {
    shown.add(`files/${file}`);
    return files.get(`files/${file}`) ?? sources.get(`url-shortener/${file}`) ?? fail(`there is no file ${file}`);
  }
  if (!spring) return fail(`can't read the block "${info}"`);
  const path = [...sources.keys()].find((p) => p.startsWith("url-shortener-spring/") && p.endsWith(`/${spring}`)) ?? fail(`there is no Spring file ${spring}`);
  const content = sources.get(path) ?? "";
  if (!region) return withoutMarks(content);
  const lines = content.split("\n");
  const start = lines.findIndex((line) => line.trim() === `// region ${region}`);
  const end = lines.findIndex((line, i) => i > start && line.trim() === "// endregion");
  if (start < 0 || end < 0) return fail(`${spring} has no region ${region}`);
  const part = lines.slice(start + 1, end);
  const indent = Math.min(...part.filter((line) => line.trim() !== "").map((line) => line.search(/\S/)));
  return part.map((line) => `${line.slice(indent)}\n`).join("");
}

const withoutMarks = (code: string) => code.replace(/^ *\/\/ (region \w+|endregion)\n/gm, "");

/** Reads the entries after a block's language, such as "file=main.go". */
export function blockInfo(info: string): Record<string, string | undefined> {
  return Object.fromEntries([...info.matchAll(/(\w+)=(\S+)/g)].map(([, key, value]) => [key, value]));
}
