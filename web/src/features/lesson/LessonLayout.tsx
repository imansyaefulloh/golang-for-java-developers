import { useState, type ReactNode } from "react";
import { languageNames, languages, type Language } from "./lessonTypes";

type Props = {
  explanation: ReactNode;
  /** Returns a language's panel. The class name must go on its outermost element. */
  panel: (language: Language, className: string) => ReactNode;
};

/**
 * The explanation, Java and Go next to each other. On small screens they are
 * below each other, and one language shows at a time. The other one is only
 * hidden, so its edits, output and active run stay.
 */
export function LessonLayout({ explanation, panel }: Props) {
  const [shown, setShown] = useState<Language>("go");
  return (
    <main className="flex min-h-0 min-w-0 flex-1 flex-col lg:grid lg:grid-cols-[23rem_minmax(0,1fr)_minmax(0,1fr)] lg:grid-rows-[minmax(0,1fr)]">
      <section aria-label="Explanation" className="bg-card px-4 pb-8 sm:px-6 lg:overflow-y-auto lg:border-r lg:px-5">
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
      {languages.map((language) => panel(language, shown === language ? "" : "max-lg:hidden"))}
    </main>
  );
}
