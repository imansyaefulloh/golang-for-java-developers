import type { Chapter } from "@/features/lesson/course";
import { useProgress } from "@/features/progress/useProgress";
import { cn } from "@/lib/utils";

/** One mark for each page. The text says the same. */
export function ProgressTrack({ pages, className }: { pages: Chapter["pages"]; className?: string }) {
  const { done } = useProgress();
  return (
    <div className={className}>
      <div aria-hidden className="flex gap-1">
        {pages.map(({ id }) => (
          <span key={id} className={cn("h-1.5 flex-1 rounded-[2px]", done.includes(id) ? "bg-go" : "bg-input/60")} />
        ))}
      </div>
      <p className="mt-2 text-sm text-muted-foreground tabular-nums">
        {pages.filter(({ id }) => done.includes(id)).length} of {pages.length} done
      </p>
    </div>
  );
}
