import { goLanguage } from "@codemirror/lang-go";
import { javaLanguage } from "@codemirror/lang-java";
import { classHighlighter, highlightCode } from "@lezer/highlight";
import type { ReactNode } from "react";
import type { Language } from "./lessonTypes";

const parsers = { java: javaLanguage.parser, go: goLanguage.parser };

/** Code that can only be read. The colors are those of the editor. */
export function HighlightedCode({ code, language }: { code: string; language: Language }) {
  const parts: ReactNode[] = [];
  highlightCode(
    code,
    parsers[language].parse(code),
    classHighlighter,
    (text, classes) => parts.push(classes ? <span key={parts.length} className={classes}>{text}</span> : text),
    () => parts.push("\n"),
  );
  return <code>{parts}</code>;
}
