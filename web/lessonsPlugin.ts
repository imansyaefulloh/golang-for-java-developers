import { readdirSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import type { Plugin, ViteDevServer } from "vite";
import { parseLessons } from "./src/features/lesson/lessonFiles.ts";

const LIST = "virtual:lessons";
const LESSON = "virtual:lesson/";

/** Hidden files that belong to a project. */
const dotFiles = [".gitignore", ".dockerignore", ".env.example"];

/** Reads all files in a folder. Other hidden files, such as an editor's, are left out, and so is what Maven builds. */
export function readFiles(folder: string): Map<string, string> {
  const files = readdirSync(folder, { recursive: true, withFileTypes: true }).filter((entry) => entry.isFile() && (!entry.name.startsWith(".") || dotFiles.includes(entry.name)) && !entry.parentPath.includes(`${sep}target`));
  return new Map(
    files.map((entry) => {
      const path = join(entry.parentPath, entry.name);
      return [relative(folder, path).split(sep).join("/"), readFileSync(path, "utf8")];
    }),
  );
}

/**
 * Puts the lessons into the site. "virtual:lessons" lists them, and each has a
 * part of its own with its text and code, which loads when the lesson is opened.
 */
export function lessonsPlugin(folder: string): Plugin {
  return {
    name: "lessons",
    buildStart() {
      parseLessons(readFiles(folder)); // A mistake stops the build, even if nothing uses the lesson.
    },
    resolveId: (id) => (id === LIST || id.startsWith(LESSON) ? `\0${id}` : undefined),
    load(id) {
      if (id !== `\0${LIST}` && !id.startsWith(`\0${LESSON}`)) return;
      const lessons = parseLessons(readFiles(folder));
      if (id === `\0${LIST}`) {
        const entries = lessons.map(({ number, slug, title, section, summary }) => {
          const info = JSON.stringify({ number, slug, title, section, summary });
          return `{ ...${info}, load: () => import(${JSON.stringify(LESSON + slug)}) }`;
        });
        return `export const lessons = [${entries.join(",\n")}];`;
      }
      const lesson = lessons.find(({ slug }) => id === `\0${LESSON}${slug}`);
      if (!lesson) return;
      return `export const mode = ${JSON.stringify(lesson.mode)};\nexport const explanation = ${JSON.stringify(lesson.explanation)};\nexport const code = ${JSON.stringify(lesson.code)};`;
    },
    configureServer: (server) => reloadOnChange(server, [folder], "\0virtual:lesson"),
  };
}

/** Shows changes of the content at once during development. */
export function reloadOnChange(server: ViteDevServer, folders: string[], modules: string) {
  server.watcher.add(folders);
  server.watcher.on("all", (_, path) => {
    if (folders.every((folder) => relative(folder, path).startsWith(".."))) return;
    for (const module of server.moduleGraph.idToModuleMap.values()) {
      if (module.id?.startsWith(modules)) server.moduleGraph.invalidateModule(module);
    }
    server.ws.send({ type: "full-reload" });
  });
}
