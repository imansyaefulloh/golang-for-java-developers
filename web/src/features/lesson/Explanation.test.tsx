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

  it("doesn't render HTML", () => {
    const { container } = render(<Explanation text={'Hi <img src="x" onerror="alert(1)"> <b>bold</b>\n\n<script>alert(1)</script>\n\n[bad](javascript:alert(1))'} />);
    expect(container.querySelector("img, b, script")).toBeNull();
    expect(container.querySelector("a")?.getAttribute("href") ?? "").not.toContain("javascript");
  });
});
