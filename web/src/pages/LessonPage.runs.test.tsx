import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "@/App";
import { fakeServer, result } from "@/test/fakeServer";

afterEach(() => vi.unstubAllGlobals());

async function openLesson(options?: Parameters<typeof fakeServer>[0]) {
  const requests = fakeServer(options);
  const page = render(
    <MemoryRouter initialEntries={["/lessons/hello-go"]}>
      <App />
    </MemoryRouter>,
  );
  const go = within(await screen.findByRole("region", { name: "Go" }));
  const java = within(screen.getByRole("region", { name: "Java" }));
  return { requests, go, java, page };
}

describe("running code from a lesson", () => {
  it("shows each step and the result", async () => {
    const { requests, go, java } = await openLesson();
    await userEvent.click(go.getByRole("button", { name: "Run Go" }));
    expect(go.getByRole("status")).toHaveTextContent("Starting…");
    expect(requests[0]).toMatchObject({ language: "go", files: [{ path: "main.go" }] });

    act(() => requests[0]?.send({ event: "waiting", ahead: 1 }));
    expect(await go.findByText("In line, 1 program ahead…")).toBeVisible();
    act(() => requests[0]?.send({ event: "running" }));
    expect(await go.findByText("Running…")).toBeVisible();
    act(() => requests[0]?.send(result({ stdout: "Hello from Go\n" })));
    expect(await go.findByText("Hello from Go")).toBeVisible();
    expect(java.getByRole("status")).toHaveTextContent("Run the program to see its output.");
  });

  it("can be tried again after a problem", async () => {
    const { requests, java } = await openLesson();
    const button = java.getByRole("button", { name: "Run Java" });
    await userEvent.click(button);
    act(() => requests[0]?.reply({ status: 429, headers: { "Retry-After": "30" } }));
    expect(await java.findByText(/Try again in 30 seconds/)).toBeVisible();
    await userEvent.click(button);
    expect(requests).toHaveLength(2);
  });

  it("explains why there are no Run buttons while runs are off", async () => {
    await openLesson({ runs: "off" });
    expect(await screen.findByText(/switched off at the moment/)).toBeVisible();
    expect(screen.queryByRole("button", { name: /^Run/ })).not.toBeInTheDocument();
    expect(screen.getAllByRole("textbox")).toHaveLength(2);
  });
});
