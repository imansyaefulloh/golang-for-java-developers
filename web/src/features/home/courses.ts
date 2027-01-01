import { lessonChapters, projectChapter, testing, webApp, type CoursePage } from "@/features/lesson/course";

export type CourseInfo = {
  path: string;
  name: string;
  /** For the navigation, where there is little room. */
  shortName: string;
  /** What its pages are called. */
  unit: string;
  pages: readonly CoursePage[];
  /** One sentence for the home page. */
  teaser: string;
  /** What the course's own page says about it. */
  intro: string;
};

const lessonPages = lessonChapters.flatMap(({ pages }) => pages);

/** The four courses, in the order of the site. */
export const courses = [
  {
    path: "/lessons",
    name: "Learn the language",
    shortName: "Lessons",
    unit: "lessons",
    pages: lessonPages,
    teaser: "Short lessons that start from something you use in Java, and show what takes its place in Go.",
    intro: "Short lessons, in an order that builds up. You can also jump straight to the Java you want to translate.",
  },
  {
    path: "/project",
    name: "Build a URL shortener",
    shortName: "URL shortener",
    unit: "steps",
    pages: projectChapter.pages,
    teaser: "A small web service with a database. A good first project.",
    intro: "Put the lessons together, and build a small web service with a database on your own computer.",
  },
  {
    path: "/web-app",
    name: "Build a web app",
    shortName: "Web app",
    unit: "chapters",
    pages: webApp.pages,
    teaser: "A photo gallery with accounts, uploads and its own server.",
    intro: "The big project: a photo gallery with accounts, a database, uploads and its own server. You write every part yourself, without a framework.",
  },
  {
    path: "/testing",
    name: "Test a Go program",
    shortName: "Testing",
    unit: "chapters",
    pages: testing.pages,
    teaser: "Write tests that you can trust, and hunt bugs with them.",
    intro: "Learn to trust your code: test a package, a client for someone else's service, and an app that was never meant to be tested. Each section ends with a hunt for bugs, which your own tests must find.",
  },
] as const satisfies readonly CourseInfo[];
