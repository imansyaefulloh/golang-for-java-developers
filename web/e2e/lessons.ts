import { existsSync, readdirSync, readFileSync } from "node:fs";

const folder = new URL("../../content/lessons/", import.meta.url);
const project = new URL("../../content/project/", import.meta.url);

/** All lessons, read from their files. */
export const lessonSlugs = readdirSync(folder).map((name) => {
  const slug = /^slug: (.*)$/m.exec(readFileSync(new URL(`${name}/lesson.md`, folder), "utf8"))?.[1];
  if (!slug) throw new Error(`${name} has no slug`);
  return slug;
});

/** All steps of the guided project. Some have programs that run on the site. */
export const steps = readdirSync(project)
  .sort()
  .map((name) => {
    const slug = /^slug: (.*)$/m.exec(readFileSync(new URL(`${name}/step.md`, project), "utf8"))?.[1];
    if (!slug) throw new Error(`${name} has no slug`);
    return { slug, runs: existsSync(new URL(`${name}/go`, project)) };
  });
