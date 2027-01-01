import { Fragment, useState, type CSSProperties, type ReactNode } from "react";
import { languageNames, languages, type Language } from "./lessonTypes";
import { PaneBorder } from "./PaneBorder";
import { usePanes } from "./usePanes";

type Props = {
  explanation: ReactNode;
  /** Returns a language's panel. The class name must go on its outermost element. */
  panel: (language: Language, className: string) => ReactNode;
};

/**
 * The explanation, Java and Go next to each other, with borders that can be dragged. On small screens they are
 * below each other, and one language shows at a time. The other one is only
 * hidden, so its edits, output and active run stay.
 */
export function LessonLayout({ explanation, panel }: Props) {
  const [shown, setShown] = useState<Language>("go");
  const panes = usePanes();
  const sizes = {
    // Nothing gets narrower than 16rem, also if the window has become smaller since.
    "--columns": `clamp(16rem, ${panes.text}rem, 100% - 32rem) minmax(16rem, ${panes.java}fr) minmax(16rem, ${100 - panes.java}fr)`,
    "--output": `${panes.output}%`,
  } as CSSProperties;
  return (
    <main style={sizes} className="flex min-h-0 min-w-0 flex-1 flex-col lg:grid lg:grid-cols-(--columns) lg:grid-rows-[minmax(0,1fr)]">
      <section id="explanation" aria-label="Explanation" className="lg:col-start-1 lg:row-start-1 bg-card px-4 pb-8 sm:px-6 lg:overflow-y-auto lg:border-r lg:px-5">
        {explanation}
      </section>
      <div role="group" aria-label="Language to show" className="sticky top-0 z-10 flex gap-1 border-y bg-background p-2 lg:hidden">
        {languages.map((language) => (
          <button
            key={language}
            type="button"
            aria-pressed={shown === language}
            onClick={() => setShown(language)}
            style={{ "--language": `var(--${language})` }}
            className="flex-1 rounded-md px-3 py-2 font-semibold text-(--language) hover:bg-accent aria-pressed:bg-(--language) aria-pressed:text-primary-foreground"
          >
            {languageNames[language]}
          </button>
        ))}
      </div>
      {languages.map((language) => {
        const place = language === "java" ? "lg:col-start-2 lg:row-start-1" : "lg:col-start-3 lg:row-start-1";
        return (
          <Fragment key={language}>
            <PaneBorder
              {...(language === "java"
                ? { pane: "text", label: "Width of the explanation", controls: "explanation" }
                : { pane: "java", label: "Width of Java", controls: "java" })}
              className={`${place} -ml-1 justify-self-start pointer-coarse:-ml-2`}
            />
            {panel(language, `${place} ${shown === language ? "" : "max-lg:hidden"}`)}
          </Fragment>
        );
      })}
    </main>
  );
}
