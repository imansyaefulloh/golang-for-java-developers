import { EditorView } from "@codemirror/view";
import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "@/App";
import { fakeServer, result } from "@/test/fakeServer";

afterEach(() => vi.unstubAllGlobals());

// jsdom has no layout. What is really visible at each width is checked in web/e2e.
describe("the language buttons for small screens", () => {
  it("keep edits, output and active runs of the hidden language", async () => {
    const requests = fakeServer();
    render(
      <MemoryRouter initialEntries={["/lessons/hello-go"]}>
        <App />
      </MemoryRouter>,
    );
    const buttons = within(await screen.findByRole("group", { name: "Language to show" }));
    const go = screen.getByRole("region", { name: "Go" });
    const java = screen.getByRole("region", { name: "Java" });
    expect(java).toHaveClass("max-lg:hidden");
    expect(go).not.toHaveClass("max-lg:hidden");

    const editor = await within(go).findByRole("textbox"); // It loads after the page.
    act(() => EditorView.findFromDOM(editor)?.dispatch({ changes: { from: 0, insert: "// mine\n" } }));
    await userEvent.click(within(go).getByRole("button", { name: "Run Go" }));
    await userEvent.click(buttons.getByRole("button", { name: "Java" }));
    expect(buttons.getByRole("button", { name: "Java", pressed: true })).toBeVisible();
    expect(go).toHaveClass("max-lg:hidden");
    expect(java).not.toHaveClass("max-lg:hidden");

    act(() => requests[0]?.reply({ lines: [result({ stdout: "from Go" })] }));
    await userEvent.click(buttons.getByRole("button", { name: "Go" }));
    expect(await within(go).findByText("from Go")).toBeVisible();
    expect(within(go).getByRole("textbox")).toHaveTextContent("// mine");
  });
});
