import { ChevronDown } from "lucide-react";
import { Popover } from "radix-ui";
import { Button } from "@/components/ui/button";
import { lessonChapters, projectChapter, testing, webApp } from "@/features/lesson/course";
import { LessonList } from "./LessonList";

/** Opens a list of all lessons and steps. */
export function LessonMenu({ current }: { current: string }) {
  return (
    <Popover.Root>
      <Popover.Trigger asChild>
        <Button variant="ghost" size="sm">
          Lessons
          <ChevronDown aria-hidden />
        </Button>
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Content
          align="start"
          sideOffset={6}
          collisionPadding={8}
          aria-label="All lessons"
          className="z-50 max-h-(--radix-popover-content-available-height) w-96 max-w-[calc(100vw-1rem)] overflow-y-auto rounded-lg border bg-popover p-2 text-sm text-popover-foreground shadow-lg"
        >
          <nav aria-label="All lessons">
            {[...lessonChapters, projectChapter].map((chapter) => (
              <section key={chapter.id} className="not-first:mt-3">
                <h2 className="px-2 py-1 font-semibold">{chapter.name}</h2>
                <LessonList pages={chapter.pages} current={current} />
              </section>
            ))}
            {[webApp, testing]
              .filter(({ pages }) => pages.length > 0)
              .map((course) => (
                <section key={course.id} className="mt-3">
                  <h2 className="px-2 py-1 font-semibold">{course.name}</h2>
                  {course.sections
                    .filter(({ pages }) => pages.length > 0)
                    .map(({ id, name, number, pages }) => (
                      <details key={id} open={pages.some(({ path }) => path === current)}>
                        <summary className="cursor-pointer rounded-md px-2 py-2 hover:bg-accent">
                          {number}. {name}
                        </summary>
                        <LessonList pages={pages} current={current} />
                      </details>
                    ))}
                </section>
              ))}
          </nav>
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}
