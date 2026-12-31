import { useSyncExternalStore } from "react";
import { read, write } from "@/lib/storage";

/** The sizes that visitors can change on large screens. */
export type Panes = {
  /** The width of the explanation, in rem. */
  text: number;
  /** The part of the remaining width that Java gets, in percent. Go gets the rest. */
  java: number;
  /** The part of the height that the output gets, in percent. */
  output: number;
};
export type Pane = keyof Panes;

export const defaultPanes: Panes = { text: 23, java: 50, output: 33 };
export const paneLimits: Record<Pane, { min: number; max: number }> = {
  text: { min: 16, max: 60 },
  java: { min: 20, max: 80 },
  output: { min: 10, max: 60 },
};

const KEY = "panes";
const listeners = new Set<() => void>();
let current: Panes | undefined;

export const clamp = (value: number, { min, max }: { min: number; max: number }) => Math.max(min, Math.min(value, max));

function load(): Panes {
  const saved = read(KEY);
  const sizes: Partial<Record<Pane, unknown>> = typeof saved === "object" && saved !== null ? saved : {};
  const size = (pane: Pane) => {
    const value = sizes[pane];
    return typeof value === "number" ? clamp(value, paneLimits[pane]) : defaultPanes[pane];
  };
  return { text: size("text"), java: size("java"), output: size("output") };
}

const snapshot = () => (current ??= load());

function subscribe(notify: () => void) {
  listeners.add(notify);
  return () => listeners.delete(notify);
}

export const usePanes = (): Panes => useSyncExternalStore(subscribe, snapshot);

/** Changes one size and remembers it. undefined brings the default back. */
export function resizePane(pane: Pane, size: number | undefined) {
  current = { ...snapshot(), [pane]: size ?? defaultPanes[pane] };
  write(KEY, current);
  listeners.forEach((notify) => notify());
}

/** Forgets what is in memory, so tests start fresh. */
export function reloadPanes() {
  current = undefined;
}
