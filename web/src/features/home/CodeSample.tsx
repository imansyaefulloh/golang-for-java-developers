import type { Example } from "./examples";
import { languageNames, type Language } from "@/features/lesson/lessonTypes";
import { cn } from "@/lib/utils";

const KEYWORDS: Record<Language, string> = {
  java: "catch|for|implements|interface|new|public|record|return|try|var",
  go: "chan|for|func|go|if|interface|range|return|struct|type|var",
};

/** Enough for the few samples here. The real highlighter comes with the editor, which this page doesn't load. */
function highlight(line: string, language: Language) {
  const parts = line.split(new RegExp(`("[^"]*"|\\b(?:${KEYWORDS[language]})\\b|\\b(?:[A-Z]\\w*|double|float64|string)\\b(?!\\())`));
  return parts.map((part, i) => {
    if (i % 2 === 0) return part;
    const kind = part.startsWith('"') ? "tok-string" : new RegExp(`^(?:${KEYWORDS[language]})$`).test(part) ? "tok-keyword" : "tok-typeName";
    return (
      <span key={i} className={kind}>
        {part}
      </span>
    );
  });
}

/** One side of a comparison. The important lines have the color of the language. */
export function CodeSample({ example, language }: { example: Example; language: Language }) {
  const { code, key } = example[language];
  const isJava = language === "java";
  return (
    <div className="min-w-0 bg-editor">
      <p className={cn("flex items-center gap-2 px-4 pt-4 text-sm font-semibold sm:px-6", isJava ? "text-java" : "text-go")}>
        <span aria-hidden className="h-3.5 w-2 rounded-[2px] bg-current" />
        {languageNames[language]}
      </p>
      <pre tabIndex={0} role="group" aria-label={`${example.name} in ${languageNames[language]}`} className="overflow-x-auto pt-3 pb-5 font-mono md:min-h-[12.5rem] lg:min-h-[14.25rem] text-[13px] leading-6 lg:text-sm lg:leading-7">
        <code className="block w-max min-w-full">
          {code.split("\n").map((line, i) => (
            <span
              key={i}
              className={cn(
                "block border-l-3 border-transparent pr-4 pl-[calc(1rem-3px)] sm:pr-6 sm:pl-[calc(1.5rem-3px)]",
                key.includes(i + 1) && (isJava ? "border-java bg-java/10" : "border-go bg-go/10"),
              )}
            >
              {highlight(line, language)}
              {"\n"}
            </span>
          ))}
        </code>
      </pre>
    </div>
  );
}
