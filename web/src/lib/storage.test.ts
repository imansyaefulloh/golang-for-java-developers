import { afterEach, describe, expect, it, vi } from "vitest";
import { onOtherTab, read, write } from "./storage";

afterEach(() => vi.restoreAllMocks());

const refuse = () => {
  throw new DOMException("no", "SecurityError");
};

describe("storage", () => {
  it("keeps values under names of its own", () => {
    write("a", { x: [1] });
    expect(read("a")).toEqual({ x: [1] });
    expect(Object.keys(localStorage)).toEqual(["gfj:a"]);
    write("a", undefined);
    expect(localStorage).toHaveLength(0);
  });

  it("ignores missing and damaged values", () => {
    localStorage.setItem("gfj:a", "{oops");
    expect(read("a")).toBeUndefined();
    expect(read("b")).toBeUndefined();
  });

  it("goes on when the browser refuses", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(refuse);
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(refuse);
    vi.spyOn(Storage.prototype, "removeItem").mockImplementation(refuse);
    expect(read("a")).toBeUndefined();
    expect(() => write("a", 1)).not.toThrow();
    expect(() => write("a", undefined)).not.toThrow();
  });

  it("notices other tabs until it is stopped", () => {
    const changed = vi.fn();
    const stop = onOtherTab("a", changed);
    window.dispatchEvent(new StorageEvent("storage", { key: "gfj:b" }));
    expect(changed).not.toHaveBeenCalled();
    window.dispatchEvent(new StorageEvent("storage", { key: "gfj:a" }));
    expect(changed).toHaveBeenCalledOnce();
    stop();
    window.dispatchEvent(new StorageEvent("storage", { key: "gfj:a" }));
    expect(changed).toHaveBeenCalledOnce();
  });
});
