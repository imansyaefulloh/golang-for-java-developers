import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { App } from "@/App";
import { counterparts } from "@/features/home/counterparts";
import { CourseSections } from "@/features/home/CourseSections";
import { examples } from "@/features/home/examples";
import { coursePages, webApp } from "@/features/lesson/course";
import { allLessons } from "@/features/lesson/lessons";
import { reloadProgress } from "@/features/progress/useProgress";

function open(path: string) {
  reloadProgress();
  return render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
}

const save = (progress: unknown) => localStorage.setItem("gfj:progress", JSON.stringify(progress));

describe("the home page", () => {
  it("lists all lessons by section", () => {
    open("/");
    const basics = within(screen.getByRole("region", { name: "Basics" }));
    expect(basics.getByRole("link", { name: /Hello, Go/ })).toHaveAttribute("href", "/lessons/hello-go");
    const links = within(screen.getByRole("main")).getAllByRole("listitem", { hidden: true }).flatMap((item) => within(item).queryAllByRole("link", { hidden: true }));
    expect(links.map((link) => link.getAttribute("href"))).toEqual(coursePages.map(({ path }) => path));
    expect(screen.queryByText("Done")).not.toBeInTheDocument();
  });

  it("shows for every lesson what it translates", () => {
    expect(Object.keys(counterparts).sort()).toEqual(allLessons.map(({ slug }) => slug).sort());
    open("/");
    expect(screen.getByRole("link", { name: /Slices compared with ArrayList.*Java:\s*ArrayList<T>\s*Go:\s*\[\]T/ })).toBeVisible();
  });

  it("compares another topic, and leads to its lesson", async () => {
    open("/");
    expect(screen.getByRole("group", { name: "Errors in Go" })).toHaveTextContent("strconv.Atoi(text)");
    for (const { name, lesson } of examples) {
      await userEvent.click(screen.getByRole("tab", { name }));
      expect(screen.getByRole("group", { name: `${name} in Java` })).toBeVisible();
      expect(screen.getByRole("link", { name: `Run it in the lesson about ${name.toLowerCase()}` })).toHaveAttribute("href", `/lessons/${lesson}`);
      expect(allLessons.map(({ slug }) => slug)).toContain(lesson);
    }
  });

  it("opens the sections of the web app, and all of them have chapters", async () => {
    save({ done: ["web-app/requests"], last: "web-app/requests" });
    open("/");
    expect(screen.getByRole("link", { name: "Continue with chapter 2" })).toHaveAttribute("href", "/web-app/requests");
    const section = screen.getByRole("heading", { name: "1. First steps" }).closest("details");
    expect(section).not.toHaveAttribute("open");
    expect(section).toHaveTextContent("1/2 chapters done");
    await userEvent.click(screen.getByRole("heading", { name: "1. First steps" }));
    expect(section).toHaveAttribute("open");
    expect(webApp.sections).toHaveLength(26);
    for (const { number, name, pages } of webApp.sections) {
      expect(pages, name).not.toEqual([]);
      expect(screen.getByRole("heading", { name: `${number}. ${name}` })).toBeVisible();
    }
  });

  it("lists the sections to come without links", () => {
    const [first, ...others] = webApp.sections;
    const sections = first ? [first, ...others.map((section) => ({ ...section, pages: [] }))] : [];
    render(
      <MemoryRouter>
        <CourseSections course={{ ...webApp, sections }} intro="A course" />
      </MemoryRouter>,
    );
    expect(screen.getByText("25 more sections")).toBeVisible();
    expect(screen.getAllByRole("link", { hidden: true })).toHaveLength(first?.pages.length ?? 0);
    const planned = screen.getByText("Routers").closest("li");
    expect(planned).toHaveTextContent("3Routers");
    expect(screen.queryByRole("heading", { name: /Routers/ })).not.toBeInTheDocument();
  });

  it("offers to start, and later to continue", async () => {
    const { unmount } = open("/");
    await userEvent.click(screen.getByRole("link", { name: "Start with lesson 1" }));
    expect(await screen.findByRole("heading", { level: 1, name: /Hello, Go/ })).toHaveFocus();
    unmount();
    open("/");
    expect(screen.getByRole("link", { name: "Continue with lesson 1" })).toHaveAttribute("href", "/lessons/hello-go");
  });

  it.each([{ last: "gone", done: ["gone", 5] }, { last: 3, done: "x" }, null, [1], "text"])("ignores damaged progress: %j", (progress) => {
    save(progress);
    open("/");
    expect(screen.getByRole("link", { name: "Start with lesson 1" })).toBeVisible();
    expect(screen.getByText(`0 of ${allLessons.length} done`)).toBeVisible();
  });

  it("follows progress in other tabs", () => {
    open("/");
    save({ done: ["hello-go"], last: "hello-go" });
    act(() => void window.dispatchEvent(new StorageEvent("storage", { key: "gfj:progress" })));
    expect(screen.getByText(`1 of ${allLessons.length} done`)).toBeVisible();
  });
});

describe("marking a lesson as done", () => {
  it("can be undone, and shows in the lesson menu", async () => {
    open("/lessons/hello-go");
    await userEvent.click(await screen.findByRole("button", { name: "Mark as done" }));
    await userEvent.click(screen.getByRole("button", { name: "Lessons" }));
    const current = within(screen.getByRole("navigation", { name: "All lessons" })).getByRole("link", { name: /Hello, Go/ });
    expect(current).toHaveTextContent("Done");
    expect(current).toHaveAttribute("aria-current", "page");
    await userEvent.keyboard("{Escape}");
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    expect(screen.getByRole("button", { name: "Mark as done" })).toBeVisible();
  });

  it("works while localStorage is blocked", async () => {
    const refuse = () => {
      throw new DOMException("no", "SecurityError");
    };
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(refuse);
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(refuse);
    open("/lessons/hello-go");
    await userEvent.click(await screen.findByRole("button", { name: "Mark as done" }));
    expect(screen.getByRole("button", { name: "Done" })).toBeVisible();
    vi.restoreAllMocks();
  });
});
