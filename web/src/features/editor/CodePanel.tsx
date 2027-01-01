import { Play } from "lucide-react";
import { Tabs } from "radix-ui";
import { useId, useState } from "react";
import { Button } from "@/components/ui/button";
import { languageNames, type Language } from "@/features/lesson/lessonTypes";
import { PaneBorder } from "@/features/lesson/PaneBorder";
import { OutputPanel } from "@/features/runner/OutputPanel";
import { isActive, type RunState } from "@/features/runner/useRun";
import { cn } from "@/lib/utils";
import { CodeEditor } from "./CodeEditor";
import { FileTabs } from "./FileTabs";
import { ResetButton } from "./ResetButton";
import type { SavedCode } from "./useSavedCode";

type Props = {
  language: Language;
  code: SavedCode;
  className?: string;
  run: RunState;
  /** Missing while runs are switched off. */
  onRun: (() => void) | undefined;
};

/** One language of a lesson: its files and their editor. */
export function CodePanel({ language, code, run, onRun, className }: Props) {
  const { files, isEdited, edit, reset } = code;
  const [path, setPath] = useState(files[0]?.path ?? "");
  const help = useId();
  const name = languageNames[language];
  const file = files.find((f) => f.path === path);
  return (
    <section
      id={language}
      aria-label={name}
      style={{ "--language": `var(--${language})` }}
      className={cn("flex min-h-0 min-w-0 flex-col border-t-3 border-t-(--language) bg-card lg:not-last:border-r", className)}
    >
      <div className="flex min-h-11 items-center gap-2 px-3 py-1.5">
        <h2 className="flex-1 font-semibold text-(--language)">{name}</h2>
        <ResetButton name={name} isEdited={isEdited} onReset={reset} />
        {onRun && (
          // Not "disabled", because that would take the keyboard focus away.
          <Button size="sm" aria-disabled={isActive(run)} onClick={onRun} title="Ctrl+Enter in the editor, or Cmd+Enter on a Mac" className="bg-(--language) hover:bg-(--language)/85 aria-disabled:opacity-60">
            <Play aria-hidden />
            Run <span className="sr-only">{name}</span>
          </Button>
        )}
      </div>
      <Tabs.Root value={path} onValueChange={setPath} className="flex min-h-0 flex-1 flex-col">
        <div className="border-y bg-editor">
          <FileTabs paths={files.map((f) => f.path)} />
        </div>
        {file && (
          <Tabs.Content value={path} tabIndex={-1} className="min-h-0 flex-1 outline-none max-lg:min-h-48">
            <CodeEditor
              key={path}
              language={language}
              value={file.content}
              label={`${name} code, ${path}`}
              describedBy={help}
              onChange={(content) => edit(path, content)}
              onRun={() => onRun?.()}
            />
          </Tabs.Content>
        )}
      </Tabs.Root>
      <div id={`${language}-output`} className="relative shrink-0 max-lg:min-h-32 lg:h-(--output) lg:min-h-0">
        <PaneBorder pane="output" label={`Height of the ${name} output`} controls={`${language}-output`} className="absolute inset-x-0 -top-1 pointer-coarse:-top-2" />
        <OutputPanel language={name} state={run} />
      </div>
      <p id={help} className="sr-only">
        Control and Enter, or Command and Enter on a Mac, run the program. The Tab key indents. To leave the editor, press Escape and then Tab.
      </p>
    </section>
  );
}
