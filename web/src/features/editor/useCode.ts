import { useState } from "react";
import type { SourceFile } from "@/features/lesson/lessonTypes";

/** A program that the visitor can change. */
export function useCode(original: SourceFile[]) {
  const [files, setFiles] = useState(original);
  return {
    files,
    edit(path: string, content: string) {
      setFiles((now) => now.map((file) => (file.path === path ? { path, content } : file)));
    },
  };
}
