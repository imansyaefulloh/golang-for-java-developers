import { allSteps } from "@/features/project/steps";
import { allLessons } from "./lessons";
import { sections, type SectionId } from "./lessonTypes";

/** A lesson or a step of the project. The id is what the visitor's progress contains. */
export type CoursePage = { id: string; path: string; label: string; number: number; title: string; summary: string };

const lessonPages = allLessons.map(({ section, slug, number, title, summary }) => ({ section, id: slug, path: `/lessons/${slug}`, label: `lesson ${number}`, number, title, summary }));

export const stepPages: readonly CoursePage[] = allSteps.map(({ slug, number, title, summary }) => ({ id: `project/${slug}`, path: `/project/${slug}`, label: `project step ${number}`, number, title, summary }));

/** All pages, in the order of the course. */
export const coursePages: readonly CoursePage[] = [...lessonPages, ...stepPages];

export type Chapter = { id: string; name: string; pages: readonly CoursePage[] };

/** The sections that have lessons. */
export const lessonChapters: readonly Chapter[] = (Object.keys(sections) as SectionId[])
  .map((id) => ({ id, name: sections[id], pages: lessonPages.filter(({ section }) => section === id) }))
  .filter(({ pages }) => pages.length > 0);

export const projectChapter: Chapter = { id: "project", name: "Project: a URL shortener", pages: stepPages };
