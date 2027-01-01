import type { ReactNode } from "react";
import { Link } from "react-router";
import { cn } from "@/lib/utils";
import { CourseProgress } from "./CourseProgress";
import { courses, type CourseInfo } from "./courses";
import { GalleryPicture, ShortLinkPicture, TestPicture, TranslationsPicture } from "./pictures";

const [lessons, shortener, webApp, testing] = courses;

/** The four courses. The lessons come first and are the largest, because everything else needs them. */
export function CourseCards() {
  return (
    <section aria-labelledby="courses" className="pt-16 sm:pt-24">
      <h2 id="courses" className="text-3xl font-bold tracking-tight text-balance sm:text-4xl">
        Start with the lessons, then build something
      </h2>
      <p className="mt-3 max-w-[58ch] text-lg text-pretty text-muted-foreground">After the lessons, take the projects in any order. You write them on your own computer.</p>
      <div className="mt-8 grid gap-4 sm:gap-5 md:grid-cols-3">
        <CourseCard course={lessons} picture={<TranslationsPicture />} isWide />
        <CourseCard course={shortener} picture={<ShortLinkPicture />} />
        <CourseCard course={webApp} picture={<GalleryPicture />} />
        <CourseCard course={testing} picture={<TestPicture />} />
      </div>
    </section>
  );
}

/** The link covers the whole card, but only the name of the course is read out as the link. */
function CourseCard({ course, picture, isWide = false }: { course: CourseInfo; picture: ReactNode; isWide?: boolean }) {
  return (
    <article
      className={cn(
        "group relative flex flex-col overflow-hidden rounded-lg border bg-card transition-colors hover:border-primary has-[a:focus-visible]:outline-2 has-[a:focus-visible]:outline-offset-2 has-[a:focus-visible]:outline-ring",
        isWide && "md:col-span-3 md:grid md:grid-cols-[2fr_3fr]",
      )}
    >
      <div aria-hidden className={cn("border-b bg-editor", isWide ? "md:order-last md:border-b-0 md:border-l" : "h-44")}>
        {picture}
      </div>
      <div className={cn("flex flex-1 flex-col p-5", isWide && "sm:p-8")}>
        <h3 className={cn("font-bold tracking-tight", isWide ? "text-2xl sm:text-3xl" : "text-xl")}>
          <Link to={course.path} className="underline-offset-4 outline-none group-hover:underline after:absolute after:inset-0">
            {course.name}
          </Link>
        </h3>
        <p className={cn("mt-2 text-pretty text-muted-foreground", isWide && "max-w-[40ch] text-lg")}>{course.teaser}</p>
        <CourseProgress course={course} className="mt-auto pt-5" />
      </div>
    </article>
  );
}
