import { Check } from "lucide-react";
import { Button } from "@/components/ui/button";
import { setDone, useProgress } from "./useProgress";

/** Marks a lesson as done, or takes that back. */
export function DoneButton({ slug }: { slug: string }) {
  const isDone = useProgress().done.includes(slug);
  return (
    <Button variant={isDone ? "secondary" : "outline"} size="sm" aria-pressed={isDone} onClick={() => setDone(slug, !isDone)}>
      <Check aria-hidden className={isDone ? "" : "opacity-30"} />
      {isDone ? "Done" : "Mark as done"}
    </Button>
  );
}
