import { existsSync, readdirSync, readFileSync } from "node:fs";

const folder = new URL("../../content/lessons/", import.meta.url);

/** All lessons, read from their files. */
export const lessonSlugs = readdirSync(folder).map((name) => {
  const slug = /^slug: (.*)$/m.exec(readFileSync(new URL(`${name}/lesson.md`, folder), "utf8"))?.[1];
  if (!slug) throw new Error(`${name} has no slug`);
  return slug;
});

/** The steps of a guided project. Some have programs that run on the site. */
function readSteps(name: string) {
  const project = new URL(`../../content/${name}/`, import.meta.url);
  return readdirSync(project)
    .sort()
    .map((step) => {
      const slug = /^slug: (.*)$/m.exec(readFileSync(new URL(`${step}/step.md`, project), "utf8"))?.[1];
      if (!slug) throw new Error(`${step} has no slug`);
      return { slug, runs: existsSync(new URL(`${step}/go`, project)) };
    });
}

export const steps = readSteps("project");
export const chapters = readSteps("web-app");
