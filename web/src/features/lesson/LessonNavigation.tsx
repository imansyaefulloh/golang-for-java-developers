import { ArrowLeft, ArrowRight } from "lucide-react";
import type { ReactNode } from "react";
import { Link } from "react-router";
import { allLessons } from "./lessons";
import type { LessonInfo } from "./lessonTypes";

const linkStyle = "group flex min-w-0 flex-1 items-center gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-accent";

/** Links to the lessons before and after this one, with room for more between them. */
export function LessonNavigation({ lesson, children }: { lesson: LessonInfo; children?: ReactNode }) {
  const index = allLessons.findIndex(({ slug }) => slug === lesson.slug);
  const previous = allLessons[index - 1];
  const next = allLessons[index + 1];
  return (
    <nav aria-label="Lessons before and after" className="flex items-center gap-3 border-t bg-card px-3 py-2">
      {previous ? (
        <Link to={`/lessons/${previous.slug}`} className={linkStyle}>
          <ArrowLeft aria-hidden className="size-4 shrink-0" />
          <span className="sr-only">Previous: </span>
          <span className="truncate max-sm:hidden">{previous.title}</span>
          <span aria-hidden className="sm:hidden">Previous</span>
        </Link>
      ) : (
        <span className="flex-1" />
      )}
      {children}
      {next ? (
        <Link to={`/lessons/${next.slug}`} className={`${linkStyle} justify-end`}>
          <span className="sr-only">Next: </span>
          <span className="truncate max-sm:hidden">{next.title}</span>
          <span aria-hidden className="sm:hidden">Next</span>
          <ArrowRight aria-hidden className="size-4 shrink-0" />
        </Link>
      ) : (
        <span className="flex-1" />
      )}
    </nav>
  );
}
