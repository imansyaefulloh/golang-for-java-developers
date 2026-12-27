import type { Plugin } from "vite";
import { readFiles, reloadOnChange } from "./lessonsPlugin.ts";
import { parseSteps } from "./src/features/project/projectFiles.ts";

const LIST = "virtual:project";
const STEP = "virtual:project/";

/** Puts the steps of the guided project into the site, in the same way as the lessons. */
export function projectPlugin(folder: string, sources: string): Plugin {
  const read = () => parseSteps(readFiles(folder), readFiles(sources));
  return {
    name: "project",
    buildStart() {
      read(); // A mistake stops the build.
    },
    resolveId: (id) => (id === LIST || id.startsWith(STEP) ? `\0${id}` : undefined),
    load(id) {
      if (id === `\0${LIST}`) {
        const entries = read().map(({ number, slug, title, summary }) => `{ ...${JSON.stringify({ number, slug, title, summary })}, load: () => import(${JSON.stringify(STEP + slug)}) }`);
        return `export const steps = [${entries.join(",\n")}];`;
      }
      if (!id.startsWith(`\0${STEP}`)) return;
      const step = read().find(({ slug }) => id === `\0${STEP}${slug}`);
      if (step) return `export const text = ${JSON.stringify(step.text)};\nexport const program = ${JSON.stringify(step.program)};`;
    },
    configureServer: (server) => reloadOnChange(server, [folder, sources], "\0virtual:project"),
  };
}
