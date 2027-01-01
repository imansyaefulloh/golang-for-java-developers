import { useProgress } from "@/features/progress/useProgress";
import { cn } from "@/lib/utils";
import type { CourseInfo } from "./courses";

/** The size of a course. Once something is done, also how far the visitor is. */
export function CourseProgress({ course: { pages, unit }, className }: { course: CourseInfo; className?: string }) {
  const { done } = useProgress();
  const count = pages.filter(({ id }) => done.includes(id)).length;
  return (
    <div className={cn("text-sm text-muted-foreground tabular-nums", className)}>
      <p>{count > 0 ? `${count} of ${pages.length} ${unit} done` : `${pages.length} ${unit}`}</p>
      {count > 0 && (
        <div aria-hidden className="mt-2 h-1.5 overflow-hidden rounded-[2px] bg-input/60">
          <div className="h-full min-w-1.5 bg-go" style={{ width: `${(count / pages.length) * 100}%` }} />
        </div>
      )}
    </div>
  );
}
