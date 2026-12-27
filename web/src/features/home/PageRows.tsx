import { ArrowRight, Check } from "lucide-react";
import { Link } from "react-router";
import type { Chapter } from "@/features/lesson/course";
import { useProgress } from "@/features/progress/useProgress";
import { cn } from "@/lib/utils";
import { counterparts } from "./counterparts";

/** The lessons or steps of a chapter. Lessons also show what they translate. */
export function PageRows({ pages, className }: { pages: Chapter["pages"]; className?: string }) {
  const { done } = useProgress();
  return (
    <ol className={className}>
      {pages.map(({ id, path, number, title, summary }) => {
        const pair = counterparts[id];
        const isDone = done.includes(id);
        return (
          <li key={id} className="not-first:border-t">
            <Link
              to={path}
              className={cn("group -mx-2 grid grid-cols-[1.75rem_1fr] gap-x-3 rounded-md px-2 py-3.5 hover:bg-accent sm:-mx-3 sm:px-3", pair && "lg:grid-cols-[1.75rem_1fr_21rem]")}
            >
              <span className="text-right leading-6 text-muted-foreground tabular-nums">{number}</span>
              <span className="min-w-0">
                <span className="flex flex-wrap items-center gap-x-3 leading-6">
                  <span className="font-semibold underline-offset-4 group-hover:underline">{title}</span>
                  {isDone && (
                    <span className="inline-flex items-center gap-1 text-sm font-medium text-go">
                      <Check aria-hidden className="size-4" />
                      Done
                    </span>
                  )}
                </span>
                <span className="mt-0.5 block text-[0.9375rem] text-pretty text-muted-foreground">{summary}</span>
              </span>
              {pair && (
                <span className="col-start-2 mt-2 flex flex-wrap items-center gap-x-2 font-mono text-[13px] leading-6 lg:col-start-3 lg:mt-0 lg:grid lg:self-start lg:grid-cols-[1fr_1rem_1fr]">
                  <span className="sr-only">Java:</span>
                  <span className="text-java lg:text-right">{pair[0]}</span>
                  <ArrowRight aria-hidden className="size-3.5 text-muted-foreground" />
                  <span className="sr-only">Go:</span>
                  <span className="text-go">{pair[1]}</span>
                </span>
              )}
            </Link>
          </li>
        );
      })}
    </ol>
  );
}
