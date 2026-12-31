import { describe, expect, it } from "vitest";
import { changedLines } from "./changes";

const lines = (...all: string[]) => all.map((line) => `${line}\n`).join("");

describe("changedLines", () => {
  it("shows new and removed lines with two lines around them", () => {
    expect(changedLines(lines("a", "b", "c", "d", "e", "f", "g"), lines("a", "b", "c", "x", "e", "f", "g"))).toBe(" b\n c\n-d\n+x\n e\n f\n");
  });

  it("joins changes that are close, and marks gaps with the surrounding function", () => {
    const before = lines("package main", "", "func a() {", "\t1", "\t2", "\t3", "\t4", "}", "", "func b() {", "\t1", "\t2", "\t3", "\t4", "\t5", "}");
    const after = before.replace("\t1\n", "\tone\n").replace("\t4\n\t5", "\tfour\n\t5");
    expect(changedLines(before, after)).toBe(" \n func a() {\n-\t1\n+\tone\n \t2\n \t3\n@func b() {\n \t2\n \t3\n-\t4\n+\tfour\n \t5\n }\n");
  });

  it("handles a start, an end and an empty file", () => {
    expect(changedLines(lines("a"), lines("new", "a", "end"))).toBe("+new\n a\n+end\n");
    expect(changedLines("", lines("a"))).toBe("+a\n");
    expect(changedLines(lines("a"), lines("a"))).toBe("");
  });
});
