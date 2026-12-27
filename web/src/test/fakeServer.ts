import { vi } from "vitest";

type Reply = { status?: number; headers?: Record<string, string>; lines?: unknown[]; body?: string; cut?: boolean };

export const result = (changes: object = {}) => ({
  event: "result", status: "success", stdout: "", stderr: "", exitCode: 0, durationMs: 1234, truncated: false, ...changes,
});

/** Answers each run with the next reply, and sends lines only when told to. */
export function fakeServer({ runs = "on" }: { runs?: "on" | "off" } = {}) {
  const requests: { language: string; files: { path: string; content: string }[]; signal: AbortSignal; reply: (reply: Reply) => void; send: (line: unknown) => void; end: () => void }[] = [];
  const fetchFake = vi.fn((url: string, init?: RequestInit) => {
    if (url === "/api/health") return Promise.resolve(Response.json({ status: "ok", runs, readyRunners: 4 }));
    const signal = init?.signal as AbortSignal;
    return new Promise<Response>((resolve, reject) => {
      const encoder = new TextEncoder();
      let stream: ReadableStreamDefaultController<Uint8Array>;
      const body = new ReadableStream<Uint8Array>({ start: (controller) => void (stream = controller) });
      signal.addEventListener("abort", () => {
        reject(signal.reason);
        try {
          stream.error(signal.reason);
        } catch {
          // It has already ended.
        }
      });
      const response = new Response(body, { headers: { "Content-Type": "application/x-ndjson" } });
      const send = (line: unknown) => {
        resolve(response);
        stream.enqueue(encoder.encode(`${typeof line === "string" ? line : JSON.stringify(line)}\n`));
      };
      requests.push({
        ...(JSON.parse(String(init?.body)) as { language: string; files: { path: string; content: string }[] }),
        signal,
        send,
        end: () => stream.close(),
        reply({ status = 200, headers, lines, body: text }) {
          if (!lines) return resolve(new Response(text ?? "", { status, headers }));
          lines.forEach(send);
          stream.close();
        },
      });
    });
  });
  vi.stubGlobal("fetch", fetchFake);
  return requests;
}
