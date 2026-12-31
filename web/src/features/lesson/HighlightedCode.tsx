import { goLanguage } from "@codemirror/lang-go";
import { javaLanguage } from "@codemirror/lang-java";
import { classHighlighter, highlightCode } from "@lezer/highlight";
import { Fragment, type ReactNode } from "react";
import type { Language } from "./lessonTypes";

const parsers = { java: javaLanguage.parser, go: goLanguage.parser };

/** The lines of the code with the colors of the editor. Other languages stay plain. */
export function highlightedLines(code: string, language: string | undefined): ReactNode[][] {
  if (language !== "java" && language !== "go") return code.split("\n").map((line) => [line]);
  const lines: ReactNode[][] = [[]];
  highlightCode(
    code,
    parsers[language].parse(code),
    classHighlighter,
    (text, classes) => {
      const line = lines.at(-1);
      line?.push(classes ? <span key={line.length} className={classes}>{text}</span> : text);
    },
    () => lines.push([]),
  );
  return lines;
}

/** Code that can only be read. */
export function HighlightedCode({ code, language }: { code: string; language: Language }) {
  return (
    <code>
      {highlightedLines(code, language).map((line, i) => (
        <Fragment key={i}>
          {i > 0 && "\n"}
          {line}
        </Fragment>
      ))}
    </code>
  );
}
