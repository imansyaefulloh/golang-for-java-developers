import { useSyncExternalStore } from "react";
import { onOtherTab, read, write } from "@/lib/storage";

/** The ids of pages, see course.ts. */
export type Progress = { done: readonly string[]; last: string | undefined };

const KEY = "progress";
const listeners = new Set<() => void>();
let current: Progress | undefined;

function load(): Progress {
  const saved = read(KEY);
  const { done, last }: { done?: unknown; last?: unknown } = typeof saved === "object" && saved !== null ? saved : {};
  return {
    done: Array.isArray(done) ? done.filter((slug) => typeof slug === "string") : [],
    last: typeof last === "string" ? last : undefined,
  };
}

const snapshot = () => (current ??= load());

function change(next: Progress) {
  current = next; // Also remembered while localStorage is blocked, until the page closes.
  write(KEY, next);
  listeners.forEach((notify) => notify());
}

function subscribe(notify: () => void) {
  listeners.add(notify);
  const stop = onOtherTab(KEY, () => {
    current = undefined;
    notify();
  });
  return () => {
    listeners.delete(notify);
    stop();
  };
}

export const useProgress = (): Progress => useSyncExternalStore(subscribe, snapshot);

export function setDone(slug: string, isDone: boolean) {
  const { done, last } = snapshot();
  const others = done.filter((other) => other !== slug);
  change({ done: isDone ? [...others, slug] : others, last });
}

export function setLastOpened(slug: string) {
  const progress = snapshot();
  if (progress.last !== slug) change({ ...progress, last: slug });
}

/** Forgets what is in memory, so tests start fresh. */
export function reloadProgress() {
  current = undefined;
}
