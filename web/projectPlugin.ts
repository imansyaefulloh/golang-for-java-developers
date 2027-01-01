import { existsSync } from "node:fs";
import type { Plugin } from "vite";
import { readFiles, reloadOnChange } from "./lessonsPlugin.ts";
import { parseSteps, type ProjectRules } from "./src/features/project/projectFiles.ts";

/** Puts the steps of a guided project into the site as "virtual:<name>", in the same way as the lessons. */
export function projectPlugin(name: string, folder: string, sources: string, rules: ProjectRules): Plugin {
  const list = `virtual:${name}`;
  const prefix = `${list}/`;
  // A course without a folder has no chapters yet.
  const read = () => (existsSync(folder) ? parseSteps(readFiles(folder), readFiles(sources), rules) : []);
  return {
    name,
    buildStart() {
      read(); // A mistake stops the build.
    },
    resolveId: (id) => (id === list || id.startsWith(prefix) ? `\0${id}` : undefined),
    load(id) {
      if (id === `\0${list}`) {
        const entries = read().map(({ number, slug, title, summary, section }) => `{ ...${JSON.stringify({ number, slug, title, summary, section })}, load: () => import(${JSON.stringify(prefix + slug)}) }`);
        return `export const steps = [${entries.join(",\n")}];`;
      }
      if (!id.startsWith(`\0${prefix}`)) return;
      const step = read().find(({ slug }) => id === `\0${prefix}${slug}`);
      if (step) return `export const text = ${JSON.stringify(step.text)};\nexport const files = ${JSON.stringify(step.files)};\nexport const program = ${JSON.stringify(step.program)};`;
    },
    configureServer: (server) => reloadOnChange(server, [folder, sources], `\0${list}`),
  };
}
