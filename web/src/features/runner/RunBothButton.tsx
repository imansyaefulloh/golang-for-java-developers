import { Play } from "lucide-react";
import { Button } from "@/components/ui/button";

/** Runs Java and Go. While one of them is active, it does nothing. */
export function RunBothButton({ active, onRun }: { active: boolean; onRun: () => void }) {
  return (
    <Button size="sm" aria-disabled={active} onClick={() => !active && onRun()} className="ml-auto aria-disabled:opacity-60">
      <Play aria-hidden />
      Run both
    </Button>
  );
}
