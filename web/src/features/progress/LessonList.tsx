import { Check } from "lucide-react";
import { Link } from "react-router";
import { allLessons } from "@/features/lesson/lessons";
import { sections, type SectionId } from "@/features/lesson/lessonTypes";
import { useProgress } from "./useProgress";

/** The sections that have lessons, in the order of the course. */
export const lessonsBySection = (Object.keys(sections) as SectionId[])
  .map((id) => ({ id, name: sections[id], lessons: allLessons.filter(({ section }) => section === id) }))
  .filter(({ lessons }) => lessons.length > 0);

/** The lessons of one section. Finished ones have a mark. */
export function LessonList({ section, current, withSummaries = false }: { section: (typeof lessonsBySection)[number]; current?: string; withSummaries?: boolean }) {
  const { done } = useProgress();
  return (
    <ol>
      {section.lessons.map(({ number, slug, title, summary }) => (
        <li key={slug}>
          <Link
            to={`/lessons/${slug}`}
            aria-current={slug === current ? "page" : undefined}
            className="group flex items-start gap-3 rounded-md px-2 py-2 hover:bg-accent aria-[current]:bg-accent"
          >
            <span className="w-6 shrink-0 text-right text-muted-foreground tabular-nums">{number}</span>
            <span className="min-w-0 flex-1">
              <span className="font-medium group-hover:underline">{title}</span>
              {withSummaries && <span className="mt-0.5 block text-sm text-muted-foreground">{summary}</span>}
            </span>
            {done.includes(slug) && (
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
