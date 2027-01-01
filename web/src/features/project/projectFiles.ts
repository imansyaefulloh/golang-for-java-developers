import { checkHeadings, parseCode, parseText, type Fail } from "../lesson/lessonFiles.ts";
import type { LessonContent, Mode } from "../lesson/lessonTypes.ts";
import { changedLines } from "./changes.ts";

const headings = ["What you build", "Build it", "Try it"];
const huntHeading = "Bug hunt";

/** What the lists of steps need. */
export type StepInfo = { number: number; slug: string; title: string; summary: string; section: string };

/**
 * What only the step's own page needs. A program is there if the step can run on
 * the site. `files` has the whole files of which the text shows only the changes.
 */
export type StepContent = { text: string; files: Readonly<Record<string, string>>; program?: Pick<LessonContent, "code" | "mode"> };

export type Step = StepInfo & StepContent;

/** Where a project's code is. */
export type ProjectRules = {
  /** The folder with the finished app. A file that a step doesn't have is taken from there. Without it, each step must have all files that it shows. */
  app?: string;
  /** The folder with the Java code to compare with, usually Spring. */
  java: string;
  /** The sections in their order. Each step must be in one. */
  sections?: readonly string[];
  /** The folder with the bug hunts. With it, the last step of each section ends with one, which has the section's number. */
  hunts?: string;
};

/** Both read from the step before, so they are changed while the steps are read. */
type State = { app: Map<string, string>; section: number };

/**
 * Turns the project's files into steps. The keys of `files` are paths such as
 * "01-setup/step.md", and those of `sources` are paths in the folder "projects".
 * Every mistake is an error that names the step, because it stops the build.
 */
export function parseSteps(files: ReadonlyMap<string, string>, sources: ReadonlyMap<string, string>, rules: ProjectRules): Step[] {
  const state: State = { app: new Map(), section: 0 };
  const folders = Map.groupBy(files, ([path]) => path.split("/")[0] ?? "");
  const steps = [...folders].sort(([a], [b]) => (a < b ? -1 : 1)).map(([folder, entries], index) => {
    const fail = (problem: string): never => {
      throw new Error(`Project step ${folder}: ${problem}`);
    };
    const contents = new Map(entries.map(([path, content]) => [path.slice(folder.length + 1), content]));
    return parseStep(folder, index + 1, contents, sources, rules, state, fail);
  });
  if (rules.hunts) {
    steps.forEach(({ section, text }, i) => {
      const folder = [...folders.keys()].sort()[i] ?? "";
      const isLast = steps[i + 1]?.section !== section;
      if (isLast && !hasHunt(text)) throw new Error(`Project step ${folder}: the last chapter of the section "${section}" needs a bug hunt`);
      if (!isLast && hasHunt(text)) throw new Error(`Project step ${folder}: only the last chapter of a section has a bug hunt`);
    });
  }
  const slugs = new Set(steps.map(({ slug }) => slug));
  if (slugs.size !== steps.length) throw new Error("Two project steps have the same slug");
  return steps;
}

const hasHunt = (text: string) => new RegExp(`^## ${huntHeading}$`, "m").test(text);

function parseStep(folder: string, number: number, files: ReadonlyMap<string, string>, sources: ReadonlyMap<string, string>, rules: ProjectRules, state: State, fail: Fail): Step {
  if (!folder.startsWith(`${String(number).padStart(2, "0")}-`)) fail(`the folder's name must start with the step's number, ${number}`);
  const { values, body } = parseText(files.get("step.md") ?? fail("step.md is missing"), { title: "", slug: "", summary: "", mode: "run", output: "fixed", section: rules.sections ? "" : "none", deletes: "none", copies: "none" }, fail);
  const { title = "", slug = "", summary = "", mode, section = "", deletes = "", copies: copied = "" } = values;
  if (mode !== "run" && mode !== "test") return fail(`mode is "${mode}", but must be run or test`);
  const hunt = rules.hunts !== undefined && hasHunt(body);
  checkHeadings(body, hunt ? [...headings, huntHeading] : headings, fail);
  if (rules.sections) {
    const index = rules.sections.indexOf(section);
    if (index < 0) fail(`unknown section "${section}"`);
    if (index < state.section) fail(`the section "${section}" must come before the one of the previous step`);
    state.section = index;
  }
  if (hunt) checkHunt(body, state.section + 1, fail);

  if (copied !== "none") copyFolder(copied, body, sources, state, fail);
  const own = new Map([...files].filter(([path]) => path.startsWith("files/")).map(([path, content]) => [path.slice("files/".length), content]));
  for (const [path, content] of own) if (state.app.get(path) === content) fail(`files/${path} is the same as before`);
  const deleted = deletes === "none" ? [] : deletes.split(" ");
  const shown = new Set<string>();
  const copies: Record<string, string> = {};
  const read: Read = {
    file: (path) => own.get(path) ?? (rules.app ? sources.get(`${rules.app}/${path}`) : undefined) ?? fail(`there is no file ${path}`),
    before: (path) => state.app.get(path) ?? fail(`${path} is new, so there are no changes to show`),
    java: (name) => sources.get([...sources.keys()].find((path) => path.startsWith(`${rules.java}/`) && path.endsWith(`/${name}`)) ?? "") ?? fail(`there is no Java file ${name}`),
    solution: (path) => (rules.hunts ? sources.get(`${rules.hunts}/_solutions/${path}`) : undefined) ?? fail(`there is no solution ${path}`),
  };
  const text = body.trim().replace(/^```(\S+) (\S.*)\n([\s\S]*?)^```$/gm, (_, language: string, info: string, inside: string) => {
    if (inside !== "") fail(`the block "${info}" must be empty, because it shows a file`);
    const { file, from = file, solution } = blockInfo(info);
    if (solution) return `\`\`\`${language} ${info}\n${read.solution(solution)}\`\`\``;
    if (!file) return `\`\`\`${language} ${info}\n${readJava(info, read, fail)}\`\`\``;
    shown.add(file);
    if (from && from !== file && !deleted.includes(from)) fail(`${from} was moved, so it must be deleted`);
    const content = read.file(file);
    if (!info.endsWith(" change")) return `\`\`\`${language} ${info}\n${content}\`\`\``;
    copies[file] = content;
    return `\`\`\`${language} change=${file}\n${changedLines(read.before(from ?? file), content)}\`\`\``;
  });
  for (const [path, content] of own) {
    if (!shown.has(path)) fail(`files/${path} isn't shown in the text`);
    state.app.set(path, content);
  }
  for (const path of deleted) {
    if (own.has(path) || !state.app.delete(path)) fail(`can't delete ${path}`);
    if (!body.includes(`\`${path}\``)) fail(`the text doesn't say that ${path} is deleted`);
  }

  const program = new Map([...files].filter(([path]) => /^(java|go|expected)\//.test(path)));
  const info = { number, slug, title, summary, section, text, files: copies };
  return program.size === 0 ? info : { ...info, program: { mode: mode as Mode, code: parseCode(program, mode as Mode, fail) } };
}

/** Puts a folder of "projects" into the reader's project, such as "resi-rescue/shop" as "shop". */
function copyFolder(folder: string, body: string, sources: ReadonlyMap<string, string>, state: State, fail: Fail) {
  const name = folder.split("/").at(-1) ?? "";
  const found = [...sources].filter(([path]) => path.startsWith(`${folder}/`));
  if (found.length === 0) fail(`there is no folder ${folder}`);
  if (!body.includes(`projects/${folder}`)) fail(`the text doesn't say that projects/${folder} is copied`);
  for (const [path, content] of found) {
    const target = name + path.slice(folder.length);
    if (state.app.has(target)) fail(`${target} is already there`);
    state.app.set(target, content);
  }
}

type Read = Record<"file" | "before" | "java" | "solution", (path: string) => string>;

/** A hunt has the number of its section, in its command and in the folder of our solution. */
function checkHunt(body: string, number: number, fail: Fail) {
  const text = body.slice(body.indexOf(`\n## ${huntHeading}\n`));
  const command = `go run ./hunt ${number}`;
  if (!new RegExp(`${command.replace(".", "\\.")}$`, "m").test(text)) fail(`the bug hunt must name the command ${command}`);
  const folder = `${String(number).padStart(2, "0")}-`;
  const solutions = [...text.matchAll(/^```\S+ solution=(\S+)$/gm)].map((match) => match[1] ?? "");
  if (solutions.length === 0 || !solutions.every((path) => path.startsWith(folder))) fail(`the bug hunt must show a solution from _solutions/${folder}…`);
}

/** Finds the code of a block such as "spring=Codes.java region=next", or a whole file without a region. Java without Spring starts with "java=". */
function readJava(info: string, read: Read, fail: Fail): string {
  const { spring, java = spring, region } = blockInfo(info);
  if (!java) return fail(`can't read the block "${info}"`);
  const content = read.java(java);
  if (!region) return withoutMarks(content);
  const lines = content.split("\n");
  const start = lines.findIndex((line) => line.trim() === `// region ${region}`);
  const end = lines.findIndex((line, i) => i > start && line.trim() === "// endregion");
  if (start < 0 || end < 0) return fail(`${java} has no region ${region}`);
  const part = lines.slice(start + 1, end);
  const indent = Math.min(...part.filter((line) => line.trim() !== "").map((line) => line.search(/\S/)));
  return part.map((line) => `${line.slice(indent)}\n`).join("");
}

const withoutMarks = (code: string) => code.replace(/^ *\/\/ (region \w+|endregion)\n/gm, "");

/** Reads the entries after a block's language, such as "file=main.go". */
export function blockInfo(info: string): Record<string, string | undefined> {
  return Object.fromEntries([...info.matchAll(/(\w+)=(\S+)/g)].map(([, key, value]) => [key, value]));
}
