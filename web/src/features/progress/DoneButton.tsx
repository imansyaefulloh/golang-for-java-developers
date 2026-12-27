import { Check } from "lucide-react";
import { Button } from "@/components/ui/button";
import { setDone, useProgress } from "./useProgress";

/** Marks a lesson or step as done, or takes that back. */
export function DoneButton({ id }: { id: string }) {
  const isDone = useProgress().done.includes(id);
  return (
    <Button variant={isDone ? "secondary" : "outline"} size="sm" aria-pressed={isDone} onClick={() => setDone(id, !isDone)}>
      <Check aria-hidden className={isDone ? "" : "opacity-30"} />
      {isDone ? "Done" : "Mark as done"}
    </Button>
  );
}
