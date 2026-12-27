import { EditorView } from "@codemirror/view";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { SourceFile } from "@/features/lesson/lessonTypes";
import { CodePanel } from "./CodePanel";
import { useCode } from "./useCode";

const original = [
  { path: "main.go", content: "package main\n\nfunc main() {}" },
  { path: "shop/shop.go", content: "package shop" },
];

function Panel({ files }: { files: SourceFile[] }) {
  const code = useCode(files);
  return <CodePanel language="go" files={code.files} onEdit={code.edit} run={{ phase: "idle" }} onRun={() => {}} />;
}

/** Real typing needs a browser, so tests change the document instead. */
function type(text: string) {
  const editor = EditorView.findFromDOM(screen.getByRole("textbox"));
  editor?.dispatch({ changes: { from: 0, insert: text } });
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

  it("indents with the Tab key", async () => {
    render(<Panel files={original} />);
    screen.getByRole("textbox").focus();
    await userEvent.keyboard("{Tab}");
    expect(EditorView.findFromDOM(screen.getByRole("textbox"))?.state.doc.toString()).toMatch(/^\tpackage main/);
    expect(screen.getByRole("textbox")).toHaveFocus();
  });
});
