import { useSyncExternalStore } from "react";
import { onOtherTab, read, write } from "@/lib/storage";

export type Theme = "light" | "dark";

const KEY = "theme";
const listeners = new Set<() => void>();

const systemQuery = () => window.matchMedia("(prefers-color-scheme: dark)");

/** The visitor's choice, or else the system's. */
function wanted(): Theme {
  const saved = read(KEY);
  if (saved === "light" || saved === "dark") return saved;
  return systemQuery().matches ? "dark" : "light";
}

/** The page itself knows its theme, because public/theme.js sets it first. */
const current = (): Theme => (document.documentElement.dataset.theme === "dark" ? "dark" : "light");

function apply(theme: Theme) {
  document.documentElement.dataset.theme = theme;
  listeners.forEach((notify) => notify());
}

/** Follows the system and other tabs. Returns a function that stops it. */
export function followTheme(): () => void {
  const update = () => apply(wanted());
  const system = systemQuery();
  system.addEventListener("change", update);
  const stop = onOtherTab(KEY, update);
  update();
  return () => {
    system.removeEventListener("change", update);
    stop();
  };
}

export function switchTheme() {
  const next = current() === "dark" ? "light" : "dark";
  write(KEY, next); // From now on, the system no longer decides.
  apply(next);
}

function subscribe(notify: () => void) {
  listeners.add(notify);
  return () => listeners.delete(notify);
}

export const useTheme = (): Theme => useSyncExternalStore(subscribe, current);
