import { goLanguage } from "@codemirror/lang-go";
import { javaLanguage } from "@codemirror/lang-java";
import { highlightCode } from "@lezer/highlight";
import { Fragment, type ReactNode } from "react";
import { codeColors } from "@/lib/codeColors";

const parsers = new Map<string | undefined, typeof goLanguage.parser>([["java", javaLanguage.parser], ["go", goLanguage.parser]]);

/** Gets the colors for HTML. They are large, and only some chapters need them. Until then, HTML is plain. */
export async function loadHtmlColors() {
  parsers.set("html", (await import("@codemirror/lang-html")).htmlLanguage.parser);
}

/** The lines of the code with the colors of the editor. Other languages stay plain. */
export function highlightedLines(code: string, language: string | undefined): ReactNode[][] {
  const parser = parsers.get(language);
  if (!parser) return code.split("\n").map((line) => [line]);
  const lines: ReactNode[][] = [[]];
  highlightCode(
    code,
    parser.parse(code),
    codeColors,
    (text, classes) => {
      const line = lines.at(-1);
      // The HTML parser doesn't know the gaps of a template, such as {{.Title}}.
      for (const part of language === "html" ? text.split(/(\{\{.*?\}\})/) : [text]) {
        const className = language === "html" && part.startsWith("{{") ? "tok-keyword" : classes;
        if (part) line?.push(className ? <span key={line.length} className={className}>{part}</span> : part);
      }
    },
    () => lines.push([]),
  );
  return lines;
}

/** Code that can only be read. */
export function HighlightedCode({ code, language }: { code: string; language: string }) {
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
