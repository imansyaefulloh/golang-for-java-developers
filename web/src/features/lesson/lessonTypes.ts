export type Language = "java" | "go";

export const languages: readonly Language[] = ["java", "go"];
export const languageNames: Record<Language, string> = { java: "Java", go: "Go" };

/** In the order of the course. */
export const sections = {
  basics: "Basics",
  modeling: "Go's way of modeling",
  errors: "Errors and cleanup",
  concurrency: "Concurrency",
  "web-service": "Toward a web service",
} as const;

export type SectionId = keyof typeof sections;

/** One source file. The path is relative to the program's folder. */
export type SourceFile = { path: string; content: string };

/** What the lists of lessons need. */
export type LessonInfo = {
  number: number;
  slug: string;
  title: string;
  section: SectionId;
  summary: string;
};

/** What only the lesson's own page needs. The main file comes first. */
export type LessonContent = {
  explanation: string;
  code: Record<Language, SourceFile[]>;
};

export type Lesson = LessonInfo & LessonContent;
