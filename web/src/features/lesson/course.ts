import { projects, type ProjectName } from "@/features/project/steps";
import { webAppSections } from "@/features/webApp/sections";
import { allLessons } from "./lessons";
import { sections, type SectionId } from "./lessonTypes";

/** A lesson, or a step or chapter of a project. The id is what the visitor's progress contains. */
export type CoursePage = { id: string; path: string; label: string; heading: string; number: number; title: string; summary: string; section: string };

const lessonPages: readonly CoursePage[] = allLessons.map(({ section, slug, number, title, summary }) => ({
  id: slug,
  path: `/lessons/${slug}`,
  label: `lesson ${number}`,
  heading: `${number}. ${title}`,
  number,
  title,
  summary,
  section,
}));

const projectPages = (project: ProjectName, label: string, heading: string): readonly CoursePage[] =>
  projects[project].map(({ slug, number, title, summary, section }) => ({
    id: `${project}/${slug}`,
    path: `/${project}/${slug}`,
    label: `${label} ${number}`,
    heading: `${heading} ${number}. ${title}`,
    number,
    title,
    summary,
    section,
  }));

const stepPages = projectPages("project", "project step", "Step");
export const webAppPages = projectPages("web-app", "chapter", "Chapter");

/** All pages, in the order of the course. */
export const coursePages: readonly CoursePage[] = [...lessonPages, ...stepPages, ...webAppPages];

export type Chapter = { id: string; name: string; pages: readonly CoursePage[] };

const inSection = (pages: readonly CoursePage[], id: string) => pages.filter(({ section }) => section === id);

/** The sections that have lessons. */
export const lessonChapters: readonly Chapter[] = (Object.keys(sections) as SectionId[]).map((id) => ({ id, name: sections[id], pages: inSection(lessonPages, id) })).filter(({ pages }) => pages.length > 0);

export const projectChapter: Chapter = { id: "project", name: "Project: a URL shortener", pages: stepPages };

/** The sections of the web app, with their numbers. The ones without pages are still to come. */
export const webAppChapters: readonly (Chapter & { number: number })[] = webAppSections.map(({ id, name }, i) => ({ id, name, number: i + 1, pages: inSection(webAppPages, id) }));
