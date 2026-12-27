import { EditorView } from "@codemirror/view";
import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { SourceFile } from "@/features/lesson/lessonTypes";
import { CodePanel } from "./CodePanel";
import { useSavedCode } from "./useSavedCode";

const original = [
  { path: "main.go", content: "package main\n\nfunc main() {}" },
  { path: "shop/shop.go", content: "package shop" },
];

function Panel({ files }: { files: SourceFile[] }) {
  const code = useSavedCode("a-lesson", "go", files);
  return <CodePanel language="go" code={code} run={{ phase: "idle" }} onRun={() => {}} />;
}

/** Real typing needs a browser, so tests change the document instead. */
function type(text: string) {
  const editor = EditorView.findFromDOM(screen.getByRole("textbox"));
  act(() => editor?.dispatch({ changes: { from: 0, insert: text } }));
}

describe("CodePanel", () => {
  it("shows highlighted code with line numbers and explains the keys", () => {
    const { container } = render(<Panel files={original.slice(0, 1)} />);
    expect(screen.getByRole("textbox", { name: "Go code, main.go" })).toHaveAccessibleDescription(/press Escape and then Tab/);
    expect(screen.getByText("package")).toHaveClass("tok-keyword");
    expect(container.querySelector(".cm-lineNumbers")).toHaveTextContent("3");
    expect(screen.queryByRole("tablist")).not.toBeInTheDocument();
  });

  it("keeps edits when switching between files", async () => {
    render(<Panel files={original} />);
    type("// edited\n");
    await userEvent.click(screen.getByRole("tab", { name: "shop/shop.go" }));
    expect(screen.getByRole("textbox", { name: "Go code, shop/shop.go" })).toHaveTextContent("package shop");
    await userEvent.click(screen.getByRole("tab", { name: "main.go" }));
    expect(screen.getByRole("textbox")).toHaveTextContent("// edited");
  });

  it("remembers edits, and stores nothing without them", () => {
    const { unmount } = render(<Panel files={original} />);
    expect(localStorage).toHaveLength(0);
    type("// edited\n");
    unmount();
    render(<Panel files={original} />);
    expect(screen.getByRole("textbox")).toHaveTextContent("// edited");

    const editor = EditorView.findFromDOM(screen.getByRole("textbox"));
    act(() => editor?.dispatch({ changes: { from: 0, to: 10 } })); // back to the original
    expect(localStorage).toHaveLength(0);
  });

  it("resets all files after asking", async () => {
    localStorage.setItem("gfj:code:a-lesson:java", '{"Main.java":"mine"}');
    render(<Panel files={original} />);
    const button = screen.getByRole("button", { name: "Reset Go" });
    await userEvent.click(button);
    expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument();

    type("// edited\n");
    await userEvent.click(screen.getByRole("button", { name: "Reset Go" }));
    await userEvent.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Keep my changes" }));
    expect(screen.getByRole("textbox")).toHaveTextContent("// edited");

    await userEvent.click(screen.getByRole("button", { name: "Reset Go" }));
    await userEvent.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Reset" }));
    expect(screen.getByRole("textbox")).not.toHaveTextContent("// edited");
    expect(Object.keys(localStorage)).toEqual(["gfj:code:a-lesson:java"]);
    expect(button).toHaveFocus();
  });

  it.each(["{oops", "[1]", '"text"', '{"main.go":5,"gone.go":"x"}', "null"])("ignores damaged edits: %s", (saved) => {
    localStorage.setItem("gfj:code:a-lesson:go", saved);
    render(<Panel files={original} />);
    expect(screen.getByRole("textbox")).toHaveTextContent(/^package main/);
    expect(screen.getByRole("button", { name: "Reset Go" })).toHaveAttribute("aria-disabled", "true");
  });

  it("indents with the Tab key", async () => {
    render(<Panel files={original} />);
    screen.getByRole("textbox").focus();
    await userEvent.keyboard("{Tab}");
    expect(EditorView.findFromDOM(screen.getByRole("textbox"))?.state.doc.toString()).toMatch(/^\tpackage main/);
    expect(screen.getByRole("textbox")).toHaveFocus();
  });
});
