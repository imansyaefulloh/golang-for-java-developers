import { Check } from "lucide-react";
import { Link } from "react-router";
import type { Chapter } from "@/features/lesson/course";
import { useProgress } from "./useProgress";

/** The pages of one section. Finished ones have a mark. */
export function LessonList({ pages, current, withSummaries = false }: { pages: Chapter["pages"]; current?: string; withSummaries?: boolean }) {
  const { done } = useProgress();
  return (
    <ol>
      {pages.map(({ id, path, number, title, summary }) => (
        <li key={id}>
          <Link
            to={path}
            aria-current={path === current ? "page" : undefined}
            className="group flex items-start gap-3 rounded-md px-2 py-2 hover:bg-accent aria-[current]:bg-accent"
          >
            <span className="w-6 shrink-0 text-right text-muted-foreground tabular-nums">{number}</span>
            <span className="min-w-0 flex-1">
              <span className="font-medium group-hover:underline">{title}</span>
              {withSummaries && <span className="mt-0.5 block text-sm text-muted-foreground">{summary}</span>}
            </span>
            {done.includes(id) && (
              <span className="flex shrink-0 items-center gap-1 text-sm text-go">
                <Check aria-hidden className="size-4" />
                Done
              </span>
            )}
          </Link>
        </li>
      ))}
    </ol>
  );
}
