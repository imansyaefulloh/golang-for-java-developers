import { afterEach, describe, expect, it, vi } from "vitest";
import { fakeServer, result } from "@/test/fakeServer";
import { runProgram, runsAreOff, type Progress } from "./runApi";

afterEach(() => vi.unstubAllGlobals());

const files = [{ path: "main.go", content: "package main" }];

function start(signal = new AbortController().signal) {
  const requests = fakeServer();
  const progress: Progress[] = [];
  const running = runProgram("go", files, { signal, onProgress: (p) => progress.push(p) });
  const [request] = requests;
  if (!request) throw new Error("nothing was sent");
  return { running, progress, request };
}

describe("runProgram", () => {
  it("sends the program, reports progress and returns the result", async () => {
    const { running, progress, request } = start();
    expect(request).toMatchObject({ language: "go", files });
    request.reply({ lines: [{ event: "waiting", ahead: 2 }, { event: "waiting", ahead: 0 }, { event: "running" }, result({ stdout: "hé\n" })] });
    await expect(running).resolves.toEqual({ status: "success", stdout: "hé\n", stderr: "", exitCode: 0, durationMs: 1234, truncated: false });
    expect(progress).toEqual([{ phase: "waiting", ahead: 2 }, { phase: "waiting", ahead: 0 }, { phase: "running" }]);
  });

  it("asks for tests", async () => {
    const [request, running] = [fakeServer(), runProgram("go", files, { mode: "test", signal: new AbortController().signal, onProgress: () => {} })];
    expect(request[0]).toMatchObject({ language: "go", mode: "test", files });
    request[0]?.reply({ lines: [result({})] });
    await running;
  });

  it("puts lines together that arrive in pieces", async () => {
    const bytes = new TextEncoder().encode(`{"event":"running"}\n${JSON.stringify(result({ stdout: "é" }))}\n`);
    const body = new ReadableStream({
      start(stream) {
        for (const byte of bytes) stream.enqueue(new Uint8Array([byte]));
        stream.close();
      },
    });
    vi.stubGlobal("fetch", () => Promise.resolve(new Response(body)));
    const got = await runProgram("go", files, { signal: new AbortController().signal, onProgress: () => {} });
    expect(got.stdout).toBe("é");
  });

  it.each([
    [{ status: 400, body: '{"title":"file path \\"X\\" is not allowed"}' }, 'file path "X" is not allowed'],
    [{ status: 413 }, "64 KB"],
    [{ status: 429, headers: { "Retry-After": "200" } }, "Try again in 4 minutes"],
    [{ status: 429, headers: { "Retry-After": "1" } }, "Try again in a second"],
    [{ status: 429 }, "Try again in a minute"],
    [{ status: 503, body: '{"title":"the line is full"}' }, "Many people are running programs"],
    [{ status: 502, body: "<html>Bad gateway</html>" }, "The server has a problem"],
    [{ lines: [{ event: "running" }, { event: "unavailable" }] }, "couldn't be finished"],
    [{ lines: [{ event: "running" }] }, "connection to the server was lost"],
    [{ lines: ["<html>"] }, "connection to the server was lost"],
    [{ lines: [result({ stdout: 5 })] }, "connection to the server was lost"],
    [{ lines: [result({ status: "magic" })] }, "connection to the server was lost"],
  ])("explains %j", async (reply, message) => {
    const { running, request } = start();
    request.reply(reply);
    await expect(running).rejects.toThrow(message);
  });

  it("knows when runs are switched off", async () => {
    const { running, request } = start();
    request.reply({ status: 503, body: '{"title":"running programs is switched off"}' });
    await expect(running).rejects.toMatchObject({ switchedOff: true });
  });

  it("explains a missing connection", async () => {
    vi.stubGlobal("fetch", () => Promise.reject(new TypeError("Failed to fetch")));
    await expect(runProgram("go", files, { signal: new AbortController().signal, onProgress: () => {} })).rejects.toThrow("connection");
  });

  it("stops when it is cancelled", async () => {
    const controller = new AbortController();
    const { running, request } = start(controller.signal);
    request.send({ event: "running" });
    controller.abort();
    await expect(running).rejects.toMatchObject({ name: "AbortError" });
  });
});

describe("runsAreOff", () => {
  it("asks the server", async () => {
    fakeServer({ runs: "off" });
    await expect(runsAreOff(new AbortController().signal)).resolves.toBe(true);
    fakeServer({ runs: "on" });
    await expect(runsAreOff(new AbortController().signal)).resolves.toBe(false);
  });

  it("assumes that runs are on if the server doesn't answer", async () => {
    vi.stubGlobal("fetch", () => Promise.resolve(new Response("<html>")));
    await expect(runsAreOff(new AbortController().signal)).resolves.toBe(false);
  });
});
