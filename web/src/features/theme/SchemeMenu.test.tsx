import { readFileSync } from "node:fs";
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { SchemeMenu } from "./SchemeMenu";
import { followScheme, schemes } from "./useScheme";

const themeScript = readFileSync("public/theme.js", "utf8");
const scheme = () => document.documentElement.dataset.scheme;

let stop: () => void;
beforeEach(() => (stop = followScheme()));
afterEach(() => {
  stop();
  vi.restoreAllMocks();
});

const openMenu = () => userEvent.click(screen.getByRole("button", { name: "Color scheme" }));
const item = (name: string) => screen.getByRole("menuitemradio", { name });

describe("the color scheme", () => {
  it("can be tried and is remembered", async () => {
    render(<SchemeMenu />);
    expect(scheme()).toBe("default");
    await openMenu();
    expect(screen.getAllByRole("menuitemradio").map((choice) => choice.textContent)).toEqual(Object.values(schemes));
    expect(item("Default")).toBeChecked();
    await userEvent.click(item("Dracula"));
    expect(scheme()).toBe("dracula");
    await userEvent.click(item("Gruvbox")); // The menu is still open.
    expect(item("Gruvbox")).toBeChecked();
    expect(localStorage.getItem("gfj:scheme")).toBe('"gruvbox"');
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Color scheme" })).toHaveFocus();
  });

  it("follows a choice in another tab", () => {
    localStorage.setItem("gfj:scheme", '"material"');
    act(() => void window.dispatchEvent(new StorageEvent("storage", { key: "gfj:scheme" })));
    expect(scheme()).toBe("material");
  });

  it("can be chosen while localStorage is blocked", async () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new DOMException("no", "SecurityError");
    });
    render(<SchemeMenu />);
    await openMenu();
    await userEvent.click(item("Monokai Pro"));
    expect(scheme()).toBe("monokai-pro");
  });

  it.each([
    [undefined, "default"],
    ['"dracula"', "dracula"],
    ["{oops", "default"],
    ["5", "default"],
  ])("is set before the page is drawn: saved %s", (saved, expected) => {
    if (saved) localStorage.setItem("gfj:scheme", saved);
    delete document.documentElement.dataset.scheme;
    new Function(themeScript)();
    expect(scheme()).toBe(expected);
  });

  it("falls back to the default for an unknown one", () => {
    localStorage.setItem("gfj:scheme", '"toString"');
    stop();
    stop = followScheme();
    expect(scheme()).toBe("default");
  });
});
