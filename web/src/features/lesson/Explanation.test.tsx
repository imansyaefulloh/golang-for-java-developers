import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Explanation } from "./Explanation";

describe("Explanation", () => {
  it("highlights code blocks", () => {
    render(<Explanation text={'Text\n\n```go\nx := "a" // note\n```\n'} />);
    expect(screen.getByText('"a"')).toHaveClass("tok-string");
    expect(screen.getByText("// note")).toHaveClass("tok-comment");
    expect(screen.getByRole("group", { name: "Example" })).toHaveTextContent('x := "a" // note');
  });

  it("highlights terminal commands, also in a list", () => {
    render(<Explanation text={"1. Run it:\n\n   ```bash\n   go test ./...\n   ```\n"} />);
    expect(screen.getByText("go")).toHaveClass("tok-keyword");
  });

  it("highlights the changes of a file by the language of its block, and starts again after a gap", () => {
    render(<Explanation text={'```bash change=deploy/post-receive\n@ 1\n+echo "a\n@ 9\n-cd app\n```\n'} files={{ "deploy/post-receive": "" }} />);
    expect(screen.getByText("echo")).toHaveClass("tok-keyword");
    expect(screen.getByText("cd")).toHaveClass("tok-keyword");
  });

  it("keeps Java and solutions closed", () => {
    render(<Explanation text={"```java java=PriceTest.java region=x\nint a;\n```\n\n```go solution=01-first-tests/price_test.go\npackage price\n```\n"} />);
    for (const [summary, block] of [
      ["The same in Java:", "Java: PriceTest.java"],
      ["Our solution:", "Our solution: price_test.go"],
    ] as const) {
      expect(screen.getByText(summary, { exact: false }).closest("details")).not.toHaveAttribute("open");
      expect(screen.getByRole("group", { name: block, hidden: true })).toBeInTheDocument();
    }
  });

  it("doesn't render HTML", () => {
    const { container } = render(<Explanation text={'Hi <img src="x" onerror="alert(1)"> <b>bold</b>\n\n<script>alert(1)</script>\n\n[bad](javascript:alert(1))'} />);
    expect(container.querySelector("img, b, script")).toBeNull();
    expect(container.querySelector("a")?.getAttribute("href") ?? "").not.toContain("javascript");
  });
});
