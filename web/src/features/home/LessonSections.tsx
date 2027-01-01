import { lessonChapters } from "@/features/lesson/course";
import type { SectionId } from "@/features/lesson/lessonTypes";
import { PageRows } from "./PageRows";

const intros: Record<SectionId, string> = {
  basics: "The small differences you meet in every Go file.",
  modeling: "Go has no classes and no inheritance. This is what you use instead.",
  errors: "No exceptions, and fewer surprises with null.",
  concurrency: "Goroutines, channels, and how to stop them in time.",
  "web-service": "The standard library brings JSON, HTTP and tests.",
};

/** All lessons by section, each with what it translates. */
export function LessonSections() {
  return lessonChapters.map(({ id, name, pages }) => (
    <section key={id} aria-labelledby={id} className="grid gap-x-12 gap-y-3 border-t py-8 lg:grid-cols-[13rem_1fr] lg:py-10">
      <div className="self-start lg:sticky lg:top-6 lg:py-3.5">
        <h2 id={id} className="text-xl leading-6 font-bold">
          {name}
        </h2>
        <p className="mt-2 max-w-[48ch] text-[0.9375rem] text-pretty text-muted-foreground">{intros[id as SectionId]}</p>
      </div>
      <PageRows pages={pages} />
    </section>
  ));
}
