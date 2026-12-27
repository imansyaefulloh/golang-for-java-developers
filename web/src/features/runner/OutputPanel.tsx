import { CircleAlert, CircleCheck, LoaderCircle } from "lucide-react";
import type { RunResult } from "./runApi";
import { isActive, type RunState } from "./useRun";

/** What happened, in a few words. */
function describe(state: RunState): string {
  switch (state.phase) {
    case "idle":
      return "Run the program to see its output.";
    case "starting":
      return "Starting…";
    case "waiting":
      if (state.ahead === 0) return "Next in line…";
      return `In line, ${state.ahead} ${state.ahead === 1 ? "program" : "programs"} ahead…`;
    case "running":
      return "Running…";
    case "failed":
      return state.message;
    case "finished":
      return describeResult(state.result);
  }
}

function describeResult({ status, exitCode, truncated, stdout, stderr }: RunResult): string {
  if (truncated) return "Stopped, because the program printed more than 64 KB. This is the beginning.";
  switch (status) {
    case "success":
      return stdout || stderr ? "Finished" : "Finished without printing anything.";
    case "compile_error":
      return "The program doesn't compile.";
    case "runtime_error":
      return exitCode === null ? "The program crashed." : `The program failed with exit code ${exitCode}.`;
    case "timeout":
      return "Stopped, because compiling and running took longer than 15 seconds.";
    case "memory_limit":
      return "Stopped, because the program used more memory than the 400 MB it may have.";
  }
}

type Props = {
  /** For screen readers, because two programs can finish at once. */
  language: string;
  state: RunState;
};

/** The output of one program. It is always shown as plain text. */
export function OutputPanel({ language, state }: Props) {
  const result = state.phase === "finished" ? state.result : undefined;
  const good = result?.status === "success";
  const bad = state.phase === "failed" || (result && !good);
  return (
    <div className="flex h-full min-h-0 flex-col bg-card">
      <div className="flex items-start gap-2 border-t px-3 py-1.5 text-sm">
        <h3 className="font-semibold">Output</h3>
        <p role="status" className={`flex min-w-0 flex-1 items-start gap-1.5 ${bad ? "text-destructive" : "text-muted-foreground"}`}>
          {isActive(state) && <LoaderCircle aria-hidden className="mt-0.5 size-4 shrink-0 motion-safe:animate-spin" />}
          {good && <CircleCheck aria-hidden className="mt-0.5 size-4 shrink-0" />}
          {bad && <CircleAlert aria-hidden className="mt-0.5 size-4 shrink-0" />}
          <span>
            <span className="sr-only">{language}: </span>
            {describe(state)}
          </span>
        </p>
        {result && (
          <p className="shrink-0 text-muted-foreground tabular-nums">
            <span className="sr-only">Time: </span>
            {(result.durationMs / 1000).toFixed(1)} s
          </p>
        )}
      </div>
      {result && (result.stdout || result.stderr) && (
        <div role="group" aria-label="Program output" tabIndex={0} className="min-h-0 flex-1 overflow-auto border-t px-3 py-2 font-mono text-[13px] leading-normal -outline-offset-2">
          {result.stdout && <pre className="font-mono wrap-anywhere whitespace-pre-wrap">{result.stdout}</pre>}
          {result.stderr && (
            <div className={result.stdout ? "mt-2 border-t pt-2" : ""}>
              <p className="mb-1 font-sans text-xs font-semibold text-destructive">Errors</p>
              <pre className="font-mono wrap-anywhere whitespace-pre-wrap">{result.stderr}</pre>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
