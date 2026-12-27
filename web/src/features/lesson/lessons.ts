import { lessons } from "virtual:lessons";
import type { LessonContent, LessonInfo } from "./lessonTypes";

export const allLessons: readonly LessonInfo[] = lessons;

export const findLesson = (slug: string | undefined): LessonInfo | undefined => lessons.find((lesson) => lesson.slug === slug);

const loading = new Map<string, Promise<LessonContent>>();

/** Loads a lesson's text and code, once. A failed attempt can be repeated. */
export function loadLesson(slug: string): Promise<LessonContent> {
  const known = loading.get(slug);
  if (known) return known;
  const lesson = lessons.find((l) => l.slug === slug);
  const content = lesson ? lesson.load() : Promise.reject(new Error(`There is no lesson "${slug}"`));
  loading.set(slug, content);
  content.catch(() => loading.delete(slug));
  return content;
}
