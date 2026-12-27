import { readFileSync } from "node:fs";
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ThemeButton } from "./ThemeButton";
import { followTheme } from "./useTheme";

const themeScript = readFileSync("public/theme.js", "utf8");
const theme = () => document.documentElement.dataset.theme;
const light = () => screen.getByRole("button", { name: "Switch to the light theme" });
const dark = () => screen.getByRole("button", { name: "Switch to the dark theme" });

let system: EventTarget & { matches: boolean };
let stop: () => void;

function setSystem(isDark: boolean) {
  system.matches = isDark;
  act(() => void system.dispatchEvent(new Event("change")));
}

beforeEach(() => {
  system = Object.assign(new EventTarget(), { matches: false });
  vi.stubGlobal("matchMedia", () => system);
  stop = followTheme();
});
afterEach(() => {
  stop();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe("the theme", () => {
  it("follows the system until the visitor chooses", async () => {
    render(<ThemeButton />);
    expect(theme()).toBe("light");
    setSystem(true);
    expect(theme()).toBe("dark");

    await userEvent.click(light());
    expect(theme()).toBe("light");
    setSystem(false);
    setSystem(true);
    expect(theme()).toBe("light");
    await userEvent.click(dark());
    expect(theme()).toBe("dark");
  });

  it("follows a choice in another tab", () => {
    render(<ThemeButton />);
    localStorage.setItem("gfj:theme", '"dark"');
    act(() => void window.dispatchEvent(new StorageEvent("storage", { key: "gfj:theme" })));
    expect(light()).toBeVisible();
  });

  it("can be switched while localStorage is blocked", async () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new DOMException("no", "SecurityError");
    });
    render(<ThemeButton />);
    await userEvent.click(dark());
    expect(theme()).toBe("dark");
  });

  it.each([
    [undefined, false, "light"],
    [undefined, true, "dark"],
    ['"dark"', false, "dark"],
    ['"light"', true, "light"],
    ["{oops", true, "dark"],
    ['"pink"', false, "light"],
  ])("is set before the page is drawn: saved %s, dark system %s", (saved, isDark, expected) => {
    if (saved) localStorage.setItem("gfj:theme", saved);
    system.matches = isDark;
    delete document.documentElement.dataset.theme;
    new Function(themeScript)();
    expect(theme()).toBe(expected);
  });
});
