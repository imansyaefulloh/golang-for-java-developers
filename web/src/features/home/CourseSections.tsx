import { ChevronRight } from "lucide-react";
import type { Course, CoursePage } from "@/features/lesson/course";
import { useProgress } from "@/features/progress/useProgress";
import { PageRows } from "./PageRows";

/** The sections of a long project. Only the one with openPage is open. Those without chapters are listed as coming. */
export function CourseSections({ sections, openPage }: { sections: Course["sections"]; openPage: CoursePage | undefined }) {
  const { done } = useProgress();
  const written = sections.filter(({ pages }) => pages.length > 0);
  const planned = sections.filter(({ pages }) => pages.length === 0);
  return (
    <>
      {written.map(({ id, number, name, pages }) => (
        <details key={id} open={pages.some((page) => page === openPage)} className="group/section border-t last-of-type:border-b">
          <summary className="-mx-2 flex cursor-pointer list-none items-center gap-3 rounded-md px-2 py-4 hover:bg-accent sm:-mx-3 sm:px-3 [&::-webkit-details-marker]:hidden">
            <ChevronRight aria-hidden className="size-4 shrink-0 text-muted-foreground transition-transform group-open/section:rotate-90 motion-reduce:transition-none" />
            <h2 className="min-w-0 flex-1 text-lg font-bold">
              {number}. {name}
            </h2>
            <span className="shrink-0 text-sm text-muted-foreground tabular-nums">
              {pages.filter((page) => done.includes(page.id)).length}/{pages.length}
              <span className="sr-only"> chapters done</span>
            </span>
          </summary>
          <PageRows pages={pages} className="pb-6 sm:pl-7" />
        </details>
      ))}
      {planned.length > 0 && (
        <div className="grid gap-x-12 gap-y-4 pt-8 lg:grid-cols-[13rem_1fr]">
          <div>
            <h2 className="text-lg font-bold">Still to come</h2>
            <p className="mt-1 text-[0.9375rem] text-muted-foreground">
              {planned.length} {written.length > 0 ? "more " : ""}sections
            </p>
          </div>
          <ol start={planned[0]?.number} className="gap-x-8 text-[0.9375rem] text-muted-foreground sm:columns-2 lg:columns-3">
            {planned.map(({ id, number, name }) => (
              <li key={id} className="flex gap-2 py-1">
                <span className="w-6 shrink-0 text-right tabular-nums">{number}</span>
                {name}
              </li>
            ))}
          </ol>
        </div>
      )}
    </>
  );
}
