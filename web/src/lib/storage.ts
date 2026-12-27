/**
 * Small pieces of data in the browser's localStorage. It can be blocked, full or
 * damaged, so reading falls back to undefined and writing may do nothing.
 */
const PREFIX = "gfj:";

export function read(key: string): unknown {
  try {
    const text = localStorage.getItem(PREFIX + key);
    return text === null ? undefined : JSON.parse(text);
  } catch {
    return undefined;
  }
}

/** Saves a value. undefined removes it. */
export function write(key: string, value: unknown): void {
  try {
    if (value === undefined) localStorage.removeItem(PREFIX + key);
    else localStorage.setItem(PREFIX + key, JSON.stringify(value));
  } catch {
    // The visitor can go on, but the browser won't remember this.
  }
}

/** Calls back when another tab changes a value. Returns a function that stops it. */
export function onOtherTab(key: string, changed: () => void): () => void {
  const listener = (event: StorageEvent) => {
    if (event.key === PREFIX + key || event.key === null) changed();
  };
  window.addEventListener("storage", listener);
  return () => window.removeEventListener("storage", listener);
}
