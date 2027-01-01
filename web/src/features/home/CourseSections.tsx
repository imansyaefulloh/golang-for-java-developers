import { ChevronRight } from "lucide-react";
import type { Course } from "@/features/lesson/course";
import { useProgress } from "@/features/progress/useProgress";
import { PageRows } from "./PageRows";
import { ProgressTrack } from "./ProgressTrack";

/** A project with many chapters. Its sections are closed, because they would bury the lessons. Those without chapters are listed as coming. */
export function CourseSections({ course, intro }: { course: Course; intro: string }) {
  const { done } = useProgress();
  const written = course.sections.filter(({ pages }) => pages.length > 0);
  const planned = course.sections.filter(({ pages }) => pages.length === 0);
  return (
    <section aria-labelledby={course.id} className="mt-16 sm:mt-24">
      <div className="grid items-end gap-x-12 gap-y-6 pb-8 lg:grid-cols-[1fr_21rem]">
        <div>
          <h2 id={course.id} className="scroll-mt-6 text-3xl font-bold tracking-tight sm:text-4xl">
            {course.name}
          </h2>
          <p className="mt-3 max-w-[58ch] text-lg text-pretty text-muted-foreground">{intro}</p>
        </div>
        {course.pages.length > 0 && <ProgressTrack pages={course.pages} />}
      </div>
      {written.map(({ id, number, name, pages }) => (
        <details key={id} className="group/section border-t last-of-type:border-b">
          <summary className="-mx-2 flex cursor-pointer list-none items-center gap-3 rounded-md px-2 py-4 hover:bg-accent sm:-mx-3 sm:px-3 [&::-webkit-details-marker]:hidden">
            <ChevronRight aria-hidden className="size-4 shrink-0 text-muted-foreground transition-transform group-open/section:rotate-90 motion-reduce:transition-none" />
            <h3 className="min-w-0 flex-1 text-lg font-bold">
              {number}. {name}
            </h3>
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
            <h3 className="text-lg font-bold">Still to come</h3>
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
    </section>
  );
}
