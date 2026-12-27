import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it } from "vitest";
import { App } from "./App";

function open(path: string) {
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
}

describe("App", () => {
  it("shows the home page", () => {
    open("/");
    expect(screen.getByRole("heading", { level: 1, name: "Learn Go from the Java you know" })).toBeVisible();
  });

  it.each(["/nope", "/lessons", "/lessons/a/b"])("shows a helpful page for %s", (path) => {
    open(path);
    expect(screen.getByRole("heading", { name: "Page not found" })).toBeVisible();
    expect(screen.getByRole("link", { name: "See all lessons" })).toHaveAttribute("href", "/");
  });
});
