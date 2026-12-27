import { useState } from "react";
import type { Language, SourceFile } from "@/features/lesson/lessonTypes";
import { read, write } from "@/lib/storage";

/** The edited files only, by path. */
type Edits = Record<string, string>;

/** Reads saved edits. Files that the lesson no longer has are left out. */
function readEdits(key: string, original: SourceFile[]): Edits {
  const saved = read(key);
  if (typeof saved !== "object" || saved === null) return {};
  const contents = new Map<string, unknown>(Object.entries(saved));
  const edits: Edits = {};
  for (const { path, content } of original) {
    const edited = contents.get(path);
    if (typeof edited === "string" && edited !== content) edits[path] = edited;
  }
  return edits;
}

/** A program that the visitor can change. The browser remembers the edits. */
export function useSavedCode(slug: string, language: Language, original: SourceFile[]) {
  const key = `code:${slug}:${language}`;
  const [edits, setEdits] = useState(() => readEdits(key, original));
  const isEdited = Object.keys(edits).length > 0;

  return {
    files: original.map(({ path, content }) => ({ path, content: edits[path] ?? content })),
    isEdited,
    edit(path: string, content: string) {
      const others = Object.fromEntries(Object.entries(edits).filter(([other]) => other !== path));
      const isOriginal = original.some((file) => file.path === path && file.content === content);
      const next = isOriginal ? others : { ...others, [path]: content };
      setEdits(next);
      write(key, Object.keys(next).length > 0 ? next : undefined);
    },
    reset() {
      setEdits({});
      write(key, undefined);
    },
  };
}

export type SavedCode = ReturnType<typeof useSavedCode>;
