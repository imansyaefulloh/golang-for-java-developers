import { goLanguage } from "@codemirror/lang-go";
import { javaLanguage } from "@codemirror/lang-java";
import { highlightCode } from "@lezer/highlight";
import { Fragment, type ReactNode } from "react";
import { codeColors } from "@/lib/codeColors";
import { simpleLines } from "./simpleColors";

const parsers = new Map<string | undefined, typeof goLanguage.parser>([["java", javaLanguage.parser], ["go", goLanguage.parser]]);

/** Gets the colors for HTML. They are large, and only some chapters need them. Until then, HTML is plain. */
export async function loadHtmlColors() {
  parsers.set("html", (await import("@codemirror/lang-html")).htmlLanguage.parser);
}

/** The lines of the code with the colors of the editor. Plain text and the output of programs have none. */
export function highlightedLines(code: string, language: string | undefined): ReactNode[][] {
  const parser = parsers.get(language);
  if (!parser) {
    const lines = simpleLines(code, language) ?? code.split("\n").map((text) => [{ text, className: undefined }]);
    return lines.map((line) => line.map(({ text, className }, i) => colored(text, className, i)));
  }
  const isHtml = language === "html";
  const lines: ReactNode[][] = [[]];
  highlightCode(
    code,
    parser.parse(code),
    codeColors,
    (text, classes) => {
      const line = lines.at(-1);
      // The HTML parser doesn't know the gaps of a template, such as {{.Title}}.
      for (const part of isHtml ? text.split(/(\{\{.*?\}\})/) : [text]) {
        const className = !isHtml ? classes : part.startsWith("{{") ? "tok-keyword" : classes.replace("tok-propertyName", "tok-attributeName");
        if (part) line?.push(colored(part, className, line.length));
      }
    },
    () => lines.push([]),
  );
  return lines;
}

const colored = (text: string, className: string | undefined, key: number): ReactNode => (className ? <span key={key} className={className}>{text}</span> : text);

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
