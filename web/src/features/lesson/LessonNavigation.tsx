import { ArrowLeft, ArrowRight } from "lucide-react";
import type { ReactNode } from "react";
import { Link } from "react-router";
import { coursePages } from "./course";

const linkStyle = "group flex min-w-0 flex-1 items-center gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-accent";

/** Links to the lessons or steps before and after this one, with room for more between them. */
export function LessonNavigation({ path, children }: { path: string; children?: ReactNode }) {
  const index = coursePages.findIndex((page) => page.path === path);
  const previous = coursePages[index - 1];
  const next = coursePages[index + 1];
  return (
    <nav aria-label="Lessons before and after" className="flex items-center gap-3 border-t bg-card px-3 py-2">
      {previous ? (
        <Link to={previous.path} className={linkStyle}>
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
        <Link to={next.path} className={`${linkStyle} justify-end`}>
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
