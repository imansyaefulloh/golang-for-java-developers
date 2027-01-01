import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { describe, expect, it } from "vitest";
import { App } from "@/App";
import { allLessons } from "@/features/lesson/lessons";
import { reloadProgress } from "@/features/progress/useProgress";

/** Waits for the render, because the step's text has to load. */
async function open(path: string) {
  reloadProgress();
  return act(async () =>
    render(
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>,
    ),
  );
}

describe("a step of the project", () => {
  it("shows files that can be copied, and Spring only when asked", async () => {
    const user = userEvent.setup(); // Also provides a clipboard.
    await open("/project/postgresql");
    expect(await screen.findByRole("heading", { level: 1, name: "Step 5. PostgreSQL" })).toBeVisible();
    const file = screen.getByRole("group", { name: "internal/postgres/schema.sql" });
    expect(file).toHaveTextContent("CREATE TABLE IF NOT EXISTS links");
    await user.click(screen.getByRole("button", { name: "Copy internal/postgres/schema.sql" }));
    expect(await screen.findByText("Copied")).toBeVisible();
    expect(await navigator.clipboard.readText()).toMatch(/^CREATE TABLE[\s\S]*\);\n$/);

    const spring = screen.getByText("The same in Spring:", { exact: false });
    expect(spring.closest("details")).not.toHaveAttribute("open");
    expect(screen.queryByRole("button", { name: /^Run/ })).not.toBeInTheDocument();
  });

  it("has programs if it can run here", async () => {
    await open("/project/short-codes");
    const go = within(await screen.findByRole("region", { name: "Go" }));
    expect(go.getByRole("button", { name: "Run Go" })).toBeVisible();
    expect(screen.getByRole("group", { name: "internal/link/code.go" })).toHaveTextContent("package link");
  });

  it("follows the last lesson, and keeps its own progress", async () => {
    const { unmount } = await open("/project/setup");
    const navigation = within(await screen.findByRole("navigation", { name: "Lessons before and after" }));
    expect(navigation.getByRole("link", { name: /Previous/ })).toHaveAttribute("href", `/lessons/${allLessons.at(-1)?.slug}`);
    expect(navigation.getByRole("link", { name: /Next/ })).toHaveAttribute("href", "/project/short-codes");
    await userEvent.click(screen.getByRole("button", { name: "Mark as done" }));
    unmount();

    await open("/");
    expect(screen.getByRole("link", { name: "Continue with project step 2" })).toHaveAttribute("href", "/project/short-codes");
    expect(screen.getByText("1 of 8 steps done")).toBeVisible();
    expect(screen.getByText(`${allLessons.length} lessons`)).toBeVisible();
  });

  it("shows a chapter's changes, and copies the whole file", async () => {
    const user = userEvent.setup();
    await open("/web-app/headers");
    expect(await screen.findByRole("heading", { level: 1, name: "Chapter 4. A contact page and response headers" })).toBeVisible();
    const changes = screen.getByRole("group", { name: "Changes in main.go" });
    expect(changes).toHaveTextContent('New: http.HandleFunc("/contact", contact)');
    expect(changes).toHaveTextContent('Removed: fmt.Fprint(w, "<h1>Pigura</h1>');
    await user.click(screen.getByRole("button", { name: "Copy whole file: main.go" }));
    expect(await screen.findByText("Copied")).toBeVisible();
    expect(await navigator.clipboard.readText()).toMatch(/^package main\n[\s\S]*\n}\n$/);
  });

  it("colors the HTML of a chapter", async () => {
    await open("/web-app/all-templates");
    const file = within(await screen.findByRole("group", { name: "templates/gallery.html" }));
    expect(file.getAllByText("h1")[0]).toHaveClass("tok-typeName");
    expect(file.getByText("{{range .Photos}}")).toHaveClass("tok-keyword");
  });

  it("opens only the current section in the menu", async () => {
    await open("/web-app/headers");
    await userEvent.click(await screen.findByRole("button", { name: "Lessons" }));
    const menu = within(screen.getByRole("navigation", { name: "All lessons" }));
    expect(menu.getByText("2. More pages").closest("details")).toHaveAttribute("open");
    expect(menu.getByText("3. Routers").closest("details")).not.toHaveAttribute("open");
    expect(menu.getByRole("link", { name: /A contact page/ })).toHaveAttribute("aria-current", "page");
  });

  it("shows help for an unknown step", async () => {
    for (const path of ["/project/nope", "/web-app/nope"]) {
      const { unmount } = await open(path);
      expect(await screen.findByRole("heading", { name: "Page not found" })).toBeVisible();
      unmount();
    }
  });
});
