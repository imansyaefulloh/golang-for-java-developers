import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "@/App";
import { fakeServer, result } from "@/test/fakeServer";

afterEach(() => vi.unstubAllGlobals());

async function openLesson() {
  const requests = fakeServer();
  const { unmount } = render(
    <MemoryRouter initialEntries={["/lessons/hello-go"]}>
      <App />
    </MemoryRouter>,
  );
  const button = await screen.findByRole("button", { name: "Run both" });
  const go = within(screen.getByRole("region", { name: "Go" }));
  const java = within(screen.getByRole("region", { name: "Java" }));
  return { requests, button, go, java, unmount };
}

describe("running both languages", () => {
  it("shows each result as soon as it is ready", async () => {
    const { requests, button, go, java } = await openLesson();
    await userEvent.click(button);
    expect(requests.map(({ language }) => language)).toEqual(["go", "java"]);

    act(() => requests[0]?.reply({ lines: [result({ stdout: "from Go" })] }));
    expect(await go.findByText("from Go")).toBeVisible();
    expect(java.getByRole("status")).toHaveTextContent("Starting…");
    act(() => requests[1]?.reply({ lines: [result({ stdout: "from Java" })] }));
    expect(await java.findByText("from Java")).toBeVisible();
  });

  it("still shows one result when the other run fails", async () => {
    const { requests, button, go, java } = await openLesson();
    await userEvent.click(button);
    act(() => {
      requests[0]?.reply({ status: 503 });
      requests[1]?.reply({ lines: [result({ stdout: "from Java" })] });
    });
    expect(await java.findByText("from Java")).toBeVisible();
    expect(go.getByRole("status")).toHaveTextContent(/Many people are running programs/);
  });

  it("does nothing while a run is active", async () => {
    const { requests, button, go } = await openLesson();
    await userEvent.dblClick(button);
    await userEvent.click(go.getByRole("button", { name: "Run Go" }));
    expect(requests).toHaveLength(2);
    expect(button).toHaveAttribute("aria-disabled", "true");
  });

  it.each([
    ["Control", "java", "Java code, Main.java"],
    ["Control", "go", "Go code, main.go"],
  ])("runs the focused editor with %s+Enter: %s", async (key, language, editor) => {
    const { requests } = await openLesson();
    screen.getByRole("textbox", { name: editor }).focus();
    await userEvent.keyboard(`{${key}>}{Enter}{/${key}}`);
    expect(requests.map((request) => request.language)).toEqual([language]);
  });

  it("cancels active runs when the visitor leaves", async () => {
    const { requests, button, unmount } = await openLesson();
    await userEvent.click(button);
    unmount();
    expect(requests.map(({ signal }) => signal.aborted)).toEqual([true, true]);
  });
});
