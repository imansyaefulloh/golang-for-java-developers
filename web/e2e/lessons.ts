import { readdirSync, readFileSync } from "node:fs";

const folder = new URL("../../content/lessons/", import.meta.url);

/** All lessons, read from their files. */
export const lessonSlugs = readdirSync(folder).map((name) => {
  const slug = /^slug: (.*)$/m.exec(readFileSync(new URL(`${name}/lesson.md`, folder), "utf8"))?.[1];
  if (!slug) throw new Error(`${name} has no slug`);
  return slug;
});
