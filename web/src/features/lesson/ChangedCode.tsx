import { cn } from "@/lib/utils";
import { highlightedLines } from "./HighlightedCode";

const styles: Record<string, string> = { "+": "border-go bg-go/10", "-": "border-destructive bg-destructive/10" };
const spoken: Record<string, string> = { "+": "New: ", "-": "Removed: " };

/** The changed lines of a file, as project/changes.ts writes them. */
export function ChangedCode({ code, language }: { code: string; language: string | undefined }) {
  const lines = code.split("\n");
  // The parser gets the lines without their marks. It copes with code that has gaps.
  const highlighted = highlightedLines(lines.map((line) => (line.startsWith("@") ? "" : line.slice(1))).join("\n"), language);
  return (
    <code className="block w-max min-w-full">
      {lines.map((line, i) => {
        const mark = line[0] ?? " ";
        if (mark === "@") {
          return (
            <span key={i} className="block border-y border-dashed py-0.5 pl-9 text-muted-foreground not-first:my-1.5">
              … {line.slice(1)}
              {"\n"}
            </span>
          );
        }
        return (
          // "relative" keeps the hidden labels in their line. Otherwise, they make the whole page longer.
          <span key={i} className={cn("relative block border-l-3 border-transparent pr-3.5", styles[mark])}>
            <span aria-hidden className="inline-block w-8 text-center text-muted-foreground select-none">
              {mark === "-" ? "−" : mark}
            </span>
            {spoken[mark] && <span className="sr-only">{spoken[mark]}</span>}
            {highlighted[i]}
            {"\n"}
          </span>
        );
      })}
    </code>
  );
}
