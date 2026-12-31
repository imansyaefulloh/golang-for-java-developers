import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { defaultPanes, reloadPanes, resizePane, usePanes } from "./usePanes";

beforeEach(reloadPanes);

const saved = () => JSON.parse(localStorage.getItem("gfj:panes") ?? "null") as unknown;

describe("the sizes of the panes", () => {
  it("begin with the default, and are remembered", () => {
    const { result } = renderHook(usePanes);
    expect(result.current).toEqual(defaultPanes);
    act(() => resizePane("text", 40));
    expect(result.current).toEqual({ ...defaultPanes, text: 40 });
    act(reloadPanes);
    expect(renderHook(usePanes).result.current.text).toBe(40);
    act(() => resizePane("text", undefined));
    expect(result.current).toEqual(defaultPanes);
    expect(saved()).toEqual(defaultPanes);
  });

  it.each(["text", null, 3, [], { text: "wide", java: null, output: {} }])("ignore damaged data: %j", (damaged) => {
    localStorage.setItem("gfj:panes", JSON.stringify(damaged));
    expect(renderHook(usePanes).result.current).toEqual(defaultPanes);
  });

  it("stay within their limits", () => {
    localStorage.setItem("gfj:panes", JSON.stringify({ text: 9000, java: -5, output: 99 }));
    expect(renderHook(usePanes).result.current).toEqual({ text: 60, java: 20, output: 60 });
  });
});
