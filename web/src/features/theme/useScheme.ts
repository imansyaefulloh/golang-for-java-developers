import { useSyncExternalStore } from "react";
import { onOtherTab, read, write } from "@/lib/storage";

/** The color schemes. Their colors are in palettes.css, in light and dark. */
export const schemes = {
  default: "Default",
  gruvbox: "Gruvbox",
  "monokai-pro": "Monokai Pro",
  material: "Material Theme",
  dracula: "Dracula",
} as const;
export type Scheme = keyof typeof schemes;

const KEY = "scheme";
const listeners = new Set<() => void>();

const isScheme = (value: unknown): value is Scheme => typeof value === "string" && Object.hasOwn(schemes, value);

/** The page itself knows its scheme, because public/theme.js sets it first. */
const current = (): Scheme => {
  const { scheme } = document.documentElement.dataset;
  return isScheme(scheme) ? scheme : "default";
};

function apply(scheme: Scheme) {
  document.documentElement.dataset.scheme = scheme;
  listeners.forEach((notify) => notify());
}

/** Follows other tabs. Returns a function that stops it. */
export function followScheme(): () => void {
  const update = () => {
    const saved = read(KEY);
    apply(isScheme(saved) ? saved : "default");
  };
  update();
  return onOtherTab(KEY, update);
}

export function chooseScheme(scheme: Scheme) {
  write(KEY, scheme);
  apply(scheme);
}

function subscribe(notify: () => void) {
  listeners.add(notify);
  return () => listeners.delete(notify);
}

export const useScheme = (): Scheme => useSyncExternalStore(subscribe, current);
