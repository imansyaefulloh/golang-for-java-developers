import { render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it } from "vitest";
import { App } from "@/App";
import { allLessons } from "@/features/lesson/lessons";

function open(path: string) {
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
}

describe("LessonPage", () => {
  it("shows the explanation and both programs", async () => {
    open("/lessons/hello-go");
    expect(await screen.findByRole("heading", { level: 1, name: /1\. Hello, Go/ })).toBeVisible();
    await waitFor(() => expect(document.title).toBe("Hello, Go: program structure and variables · Golang for Java Developers"));
    const explanation = within(screen.getByRole("region", { name: "Explanation" }));
    expect(explanation.getAllByRole("heading", { level: 2 }).map((h) => h.textContent)).toEqual(["The task", "How Go does it", "Watch out for", "Try this"]);
    expect(screen.getByRole("region", { name: "Java" })).toHaveTextContent("public class Main");
    expect(screen.getByRole("region", { name: "Go" })).toHaveTextContent("package main");
  });

  it("links to the lessons before and after", async () => {
    open("/lessons/hello-go");
    const navigation = within(await screen.findByRole("navigation", { name: "Lessons before and after" }));
    expect(navigation.queryByRole("link", { name: /previous/i })).not.toBeInTheDocument();
    const second = allLessons[1];
    if (second) expect(navigation.getByRole("link", { name: /next/i })).toHaveAttribute("href", `/lessons/${second.slug}`);
  });

  it("shows help for an unknown lesson", async () => {
    open("/lessons/nope");
    expect(await screen.findByRole("heading", { name: "Page not found" })).toBeVisible();
  });
});
