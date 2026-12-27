import type { Language, Mode, SourceFile } from "@/features/lesson/lessonTypes";

const statuses = ["success", "compile_error", "runtime_error", "timeout", "memory_limit"] as const;

/** What the server says about a finished run. See docs/SPEC.md. */
export type RunResult = {
  status: (typeof statuses)[number];
  stdout: string;
  stderr: string;
  /** null if the program was stopped. */
  exitCode: number | null;
  durationMs: number;
  /** The program printed too much and was stopped. */
  truncated: boolean;
};

export type Progress = { phase: "waiting"; ahead: number } | { phase: "running" };

/** A run that has no result. The message is for the visitor. */
export class RunError extends Error {
  readonly switchedOff: boolean;
  constructor(message: string, switchedOff = false) {
    super(message);
    this.switchedOff = switchedOff;
  }
}

const lost = "The connection to the server was lost. Check your connection and run the program again.";
const unavailable = "The program couldn't be finished. Either all runners were busy, or the program used up so much that its runner stopped. Try again.";

/** Sends a program to the server and waits for its result. */
export async function runProgram(
  language: Language,
  files: SourceFile[],
  { mode = "run", signal, onProgress }: { mode?: Mode; signal: AbortSignal; onProgress: (progress: Progress) => void },
): Promise<RunResult> {
  try {
    const response = await fetch("/api/runs", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(mode === "test" ? { language, mode, files } : { language, files }),
      signal,
    });
    if (!response.ok) throw await refusal(response);
    if (!response.body) throw new RunError(lost);
    for await (const line of readLines(response.body)) {
      const event = parseEvent(line);
      if (event.event === "result") return event.result;
      if (event.event === "unavailable") throw new RunError(unavailable);
      onProgress(event.progress);
    }
    throw new RunError(lost); // The answer ended before the result.
  } catch (error) {
    if (error instanceof RunError || signal.aborted) throw error;
    throw new RunError(lost);
  }
}

async function* readLines(body: ReadableStream<Uint8Array>) {
  const decoder = new TextDecoder();
  const reader = body.getReader();
  let rest = "";
  while (true) {
    const { done, value } = await reader.read();
    rest += decoder.decode(value, { stream: !done });
    const lines = rest.split("\n");
    rest = lines.pop() ?? "";
    yield* lines.filter((line) => line.trim() !== "");
    if (done) return;
  }
}

type Event = { event: "progress"; progress: Progress } | { event: "result"; result: RunResult } | { event: "unavailable" };

/** Reads one line of the answer. Anything unexpected is an error. */
function parseEvent(line: string): Event {
  const data = asObject(JSON.parse(line));
  switch (data.event) {
    case "waiting":
      if (typeof data.ahead === "number") return { event: "progress", progress: { phase: "waiting", ahead: data.ahead } };
      break;
    case "running":
      return { event: "progress", progress: { phase: "running" } };
    case "unavailable":
      return { event: "unavailable" };
    case "result": {
      const { stdout, stderr, exitCode, durationMs, truncated } = data;
      const status = statuses.find((s) => s === data.status);
      if (
        status &&
        typeof stdout === "string" &&
        typeof stderr === "string" &&
        (exitCode === null || typeof exitCode === "number") &&
        typeof durationMs === "number" &&
        typeof truncated === "boolean"
      ) {
        return { event: "result", result: { status, stdout, stderr, exitCode, durationMs, truncated } };
      }
    }
  }
  throw new Error("The server sent an unknown line");
}

const asObject = (data: unknown): Record<string, unknown> => (typeof data === "object" && data !== null ? { ...data } : {});

/** Turns an HTTP error into a message for the visitor. */
async function refusal(response: Response): Promise<RunError> {
  const { title } = asObject(await response.json().catch(() => null));
  switch (response.status) {
    case 400:
      return new RunError(`The server can't run this program: ${typeof title === "string" ? title : "it isn't valid"}.`);
    case 413:
      return new RunError("The program is too large. All files together may have 64 KB.");
    case 429:
      return new RunError(`You have too many programs in line, or ran many in a short time. Try again in ${waitingTime(response.headers.get("Retry-After"))}.`);
    case 503:
      if (typeof title === "string" && title.includes("switched off")) return new RunError("Running programs is switched off at the moment.", true);
      return new RunError("Many people are running programs right now. Try again in a few seconds.");
    default:
      return new RunError("The server has a problem. Try again in a minute.");
  }
}

function waitingTime(seconds: string | null): string {
  const wait = Math.max(1, Number(seconds) || 60);
  if (wait < 60) return wait === 1 ? "a second" : `${wait} seconds`;
  const minutes = Math.ceil(wait / 60);
  return minutes === 1 ? "a minute" : `${minutes} minutes`;
}

/** Whether the server refuses all programs. Without an answer, trying to run one says more. */
export async function runsAreOff(signal: AbortSignal): Promise<boolean> {
  try {
    const response = await fetch("/api/health", { signal });
    return asObject(await response.json()).runs === "off";
  } catch {
    return false;
  }
}
