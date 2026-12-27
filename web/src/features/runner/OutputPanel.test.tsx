import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { RunResult } from "./runApi";
import { OutputPanel } from "./OutputPanel";
import type { RunState } from "./useRun";

const finished = (changes: Partial<RunResult>): RunState => ({
  phase: "finished",
  result: { status: "success", stdout: "", stderr: "", exitCode: 0, durationMs: 1949, truncated: false, ...changes },
});

describe("OutputPanel", () => {
  it.each<[RunState, string | RegExp]>([
    [{ phase: "idle" }, "Run the program to see its output."],
    [{ phase: "starting" }, "Starting…"],
    [{ phase: "waiting", ahead: 0 }, "Next in line…"],
    [{ phase: "waiting", ahead: 1 }, "In line, 1 program ahead…"],
    [{ phase: "waiting", ahead: 3 }, "In line, 3 programs ahead…"],
    [{ phase: "running" }, "Running…"],
    [{ phase: "failed", message: "Try again." }, "Try again."],
    [finished({ stdout: "hi" }), "Finished"],
    [finished({}), "Finished without printing anything."],
    [finished({ status: "compile_error", exitCode: 1, stderr: "x" }), "The program doesn't compile."],
    [finished({ status: "runtime_error", exitCode: 2 }), "The program failed with exit code 2."],
    [finished({ status: "runtime_error", exitCode: null }), "The program crashed."],
    [finished({ status: "runtime_error", exitCode: null, truncated: true, stdout: "xxx" }), /printed more than 64 KB/],
    [finished({ status: "timeout", exitCode: null }), /longer than 15 seconds/],
    [finished({ status: "memory_limit", exitCode: null }), /more memory than the 400 MB/],
  ])("describes %j", (state, message) => {
    render(<OutputPanel language="Go" state={state} />);
    expect(screen.getByRole("status")).toHaveTextContent(message);
  });

  it("separates output from errors, and shows the time", () => {
    render(<OutputPanel language="Go" state={finished({ status: "runtime_error", exitCode: 1, stdout: "before\n", stderr: "panic: oh no\n" })} />);
    expect(screen.getByText("before")).toBeVisible();
    expect(screen.getByText("Errors").nextSibling).toHaveTextContent("panic: oh no");
    expect(screen.getByText("1.9 s")).toBeVisible();
  });

  it("shows HTML as plain text", () => {
    const html = '<img src=x onerror="alert(1)"><script>alert(1)</script>';
    const { container } = render(<OutputPanel language="Go" state={finished({ stdout: html, stderr: html })} />);
    expect(screen.getAllByText(html)).toHaveLength(2);
    expect(container.querySelector("img, script")).toBeNull();
  });

  it("says which language it is about, because both can finish at once", () => {
    render(<OutputPanel language="Go" state={finished({ stdout: "hi" })} />);
    expect(screen.getByRole("status").textContent).toBe("Go: Finished");
  });
});
