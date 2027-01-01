import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { App } from "@/App";
import { counterparts } from "@/features/home/counterparts";
import { courses } from "@/features/home/courses";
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

const hrefs = (links: HTMLElement[]) => links.map((link) => link.getAttribute("href"));

describe("the home page", () => {
  it("leads to the four courses, and lists no single lesson or chapter", () => {
    open("/");
    const list = within(screen.getByRole("region", { name: /Start with the lessons/ }));
    expect(hrefs(list.getAllByRole("link"))).toEqual(["/lessons", "/project", "/web-app", "/testing"]);
    for (const { name, unit, pages } of courses) {
      const card = list.getByRole("link", { name }).closest("article");
      expect(card).toHaveTextContent(`${pages.length} ${unit}`);
      expect(card).not.toHaveTextContent("done");
    }
  });

  it("shows progress in the courses that were started", () => {
    save({ done: ["hello-go", "testing/check-by-hand"], last: "hello-go" });
    open("/");
    const card = (name: string) => screen.getByRole("link", { name }).closest("article");
    expect(card("Learn the language")).toHaveTextContent(`1 of ${allLessons.length} lessons done`);
    expect(card("Test a Go program")).toHaveTextContent("1 of 51 chapters done");
    expect(card("Build a web app")).not.toHaveTextContent("done");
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

  it("offers to start, and later to continue", async () => {
    const { unmount } = open("/");
    await userEvent.click(screen.getByRole("link", { name: "Start with lesson 1" }));
    expect(await screen.findByRole("heading", { level: 1, name: /Hello, Go/ })).toHaveFocus();
    unmount();
    open("/");
    expect(screen.getByRole("link", { name: "Continue with lesson 1" })).toHaveAttribute("href", "/lessons/hello-go");
  });

  it("goes on after the last page, across courses", () => {
    const at = (progress: unknown) => {
      save(progress);
      const { unmount } = open("/");
      const href = screen.getByRole("link", { name: /^(Start|Continue)( again)? with/ }).getAttribute("href");
      unmount();
      return href;
    };
    const lessons = allLessons.map(({ slug }) => slug);
    expect(at({ done: [], last: "maps" })).toBe("/lessons/maps");
    expect(at({ done: ["web-app/first-page"], last: "web-app/first-page" })).toBe("/web-app/requests");
    expect(at({ done: lessons, last: lessons.at(-1) })).toBe("/project/setup");
    expect(at({ done: [coursePages.at(-1)?.id], last: coursePages.at(-1)?.id })).toBe("/lessons/hello-go");
    expect(at({ done: coursePages.map(({ id }) => id), last: "maps" })).toBe("/lessons/hello-go");
  });

  it.each([{ last: "gone", done: ["gone", 5] }, { last: 3, done: "x" }, null, [1], "text"])("ignores damaged progress: %j", (progress) => {
    save(progress);
    open("/");
    expect(screen.getByRole("link", { name: "Start with lesson 1" })).toBeVisible();
    expect(screen.queryByText(/ done$/)).not.toBeInTheDocument();
  });

  it("follows progress in other tabs", () => {
    open("/");
    save({ done: ["hello-go"], last: "hello-go" });
    act(() => void window.dispatchEvent(new StorageEvent("storage", { key: "gfj:progress" })));
    expect(screen.getByText(`1 of ${allLessons.length} lessons done`)).toBeVisible();
  });
});

describe("the page of a course", () => {
  it.each(courses)("lists everything in $path, in order", ({ path, name, pages }) => {
    open(path);
    expect(screen.getByRole("heading", { level: 1, name })).toBeVisible();
    const links = within(screen.getByRole("main")).getAllByRole("listitem", { hidden: true }).flatMap((item) => within(item).queryAllByRole("link", { hidden: true }));
    expect(hrefs(links)).toEqual(pages.map((page) => page.path));
    expect(within(screen.getByRole("navigation", { name: "Courses" })).getByRole("link", { current: "page" })).toHaveAttribute("href", path);
  });

  it("together, the courses contain every page of the site", () => {
    expect(courses.flatMap(({ pages }) => pages)).toEqual(coursePages);
  });

  it("groups the lessons, and shows what each one translates", () => {
    expect(Object.keys(counterparts).sort()).toEqual(allLessons.map(({ slug }) => slug).sort());
    open("/lessons");
    const basics = within(screen.getByRole("region", { name: "Basics" }));
    expect(basics.getByRole("link", { name: /Hello, Go/ })).toHaveAttribute("href", "/lessons/hello-go");
    expect(basics.getByRole("link", { name: /Slices compared with ArrayList.*Java:\s*ArrayList<T>\s*Go:\s*\[\]T/ })).toBeVisible();
  });

  it("starts, continues and repeats its own course", () => {
    const [first, second] = webApp.pages;
    save({ done: [first?.id], last: "hello-go" });
    const { unmount } = open("/web-app");
    expect(screen.getByRole("link", { name: "Continue with chapter 2" })).toHaveAttribute("href", second?.path);
    unmount();
    const other = open("/project");
    expect(screen.getByRole("link", { name: "Start with project step 1" })).toBeVisible();
    other.unmount();
    save({ done: webApp.pages.map(({ id }) => id), last: "hello-go" });
    open("/web-app");
    expect(screen.getByRole("link", { name: "Start again with chapter 1" })).toBeVisible();
  });

  it("opens only the section to continue with", async () => {
    save({ done: ["web-app/first-page", "web-app/requests"], last: "hello-go" });
    open("/web-app");
    const section = (name: string) => screen.getByRole("heading", { name }).closest("details");
    expect(section("1. First steps")).not.toHaveAttribute("open");
    expect(section("1. First steps")).toHaveTextContent("2/2 chapters done");
    expect(section("2. More pages")).toHaveAttribute("open");
    await userEvent.click(screen.getByRole("heading", { name: "1. First steps" }));
    expect(section("1. First steps")).toHaveAttribute("open");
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
        <CourseSections sections={sections} openPage={undefined} />
      </MemoryRouter>,
    );
    expect(screen.getByText("25 more sections")).toBeVisible();
    expect(screen.getAllByRole("link", { hidden: true })).toHaveLength(first?.pages.length ?? 0);
    const planned = screen.getByText("Routers").closest("li");
    expect(planned).toHaveTextContent("3Routers");
    expect(screen.queryByRole("heading", { name: /Routers/ })).not.toBeInTheDocument();
  });

  it("leads to the next course, and the last one back home", async () => {
    open("/lessons");
    for (const { name, path } of courses.slice(1)) {
      await userEvent.click(screen.getByRole("link", { name: `Next course: ${name}` }));
      expect(screen.getByRole("heading", { level: 1, name })).toHaveFocus();
      expect(document.title).toContain(name);
      expect(courses.map((course) => course.path)).toContain(path);
    }
    expect(screen.queryByRole("link", { name: /^Next course/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole("link", { name: "All courses" }));
    expect(screen.getByRole("heading", { level: 1, name: /Learn Go from/ })).toBeVisible();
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
