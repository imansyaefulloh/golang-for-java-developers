import { useEffect, useRef, useState } from "react";
import type { Language, Mode, SourceFile } from "@/features/lesson/lessonTypes";
import { RunError, runProgram, runsAreOff, type Progress, type RunResult } from "./runApi";

export type RunState =
  | { phase: "idle" }
  | { phase: "starting" }
  | Progress
  | { phase: "finished"; result: RunResult }
  | { phase: "failed"; message: string };

export const isActive = ({ phase }: RunState) => phase === "starting" || phase === "waiting" || phase === "running";

/** Runs programs of one language, one at a time. Leaving the page cancels a run. */
export function useRun(language: Language, mode: Mode, onSwitchedOff: () => void) {
  const [state, setState] = useState<RunState>({ phase: "idle" });
  const active = useRef<AbortController>(null);

  useEffect(
    () => () => {
      active.current?.abort();
      active.current = null;
    },
    [],
  );

  async function run(files: SourceFile[]) {
    if (active.current) return;
    const controller = new AbortController();
    active.current = controller;
    setState({ phase: "starting" });
    try {
      const result = await runProgram(language, files, { mode, signal: controller.signal, onProgress: setState });
      setState({ phase: "finished", result });
    } catch (error) {
      if (controller.signal.aborted) return;
      setState({ phase: "failed", message: error instanceof Error ? error.message : String(error) });
      if (error instanceof RunError && error.switchedOff) onSwitchedOff();
    } finally {
      if (active.current === controller) active.current = null;
    }
  }

  return { state, run };
}

/** Whether runs are switched off, and a function to call when a run finds out. */
export function useRunsOff() {
  const [off, setOff] = useState(false);
  useEffect(() => {
    const controller = new AbortController();
    void runsAreOff(controller.signal).then((answer) => {
      if (answer) setOff(true);
    });
    return () => controller.abort();
  }, []);
  return [off, () => setOff(true)] as const;
}
