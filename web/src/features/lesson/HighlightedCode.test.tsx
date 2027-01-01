import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { highlightedLines, loadHtmlColors } from "./HighlightedCode";

const show = (code: string, language: string) => render(<pre>{highlightedLines(code, language).map((line, i) => <div key={i}>{line}</div>)}</pre>);

describe("highlightedLines", () => {
  it("colors tags, values and the gaps of a template", async () => {
    await loadHtmlColors();
    const code = '<a href="/x">{{.Title}}</a>\n{{range .Photos}}\n<p title="{{.}}">text</p>';
    const { container } = show(code, "html");
    expect(screen.getAllByText("a")[0]).toHaveClass("tok-typeName");
    expect(screen.getByText('"/x"')).toHaveClass("tok-string");
    for (const gap of ["{{.Title}}", "{{range .Photos}}", "{{.}}"]) expect(screen.getByText(gap)).toHaveClass("tok-keyword");
    expect(screen.getByText("text", { exact: false, selector: "div" })).toBeInTheDocument();
    expect([...container.querySelectorAll("div")].map((line) => line.textContent).join("\n")).toBe(code);
  });

  it("colors the names of attributes, but no fields of other languages", async () => {
    await loadHtmlColors();
    show('<a class="x">', "html");
    expect(screen.getByText("class")).toHaveClass("tok-attributeName");
    show("x := user.Email", "go");
    expect(screen.getByText("Email")).not.toHaveClass("tok-attributeName");
  });

  it("colors terminal commands", () => {
    show("go test ./...", "bash");
    expect(screen.getByText("go")).toHaveClass("tok-keyword");
  });

  it("tells functions from variables", () => {
    show("func area(side int) int { return square(side) }", "go");
    for (const name of ["area", "square"]) expect(screen.getByText(name)).toHaveClass("tok-function");
    for (const variable of screen.getAllByText("side")) expect(variable).not.toHaveClass("tok-function");
    show("int area(int side) { return square(side); }", "java");
    expect(screen.getAllByText("square")).toHaveLength(2);
    for (const name of screen.getAllByText("square")) expect(name).toHaveClass("tok-function");
  });

  it("leaves braces in Go alone, and other languages plain", () => {
    show("x := [][]int{{1}}", "go");
    expect(screen.queryByText("{{1}}")).not.toBeInTheDocument();
    expect(highlightedLines("a: {{b}}", "text")).toEqual([["a: {{b}}"]]);
  });
});
