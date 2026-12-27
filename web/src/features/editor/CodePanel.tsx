import { Tabs } from "radix-ui";
import { useId, useState } from "react";
import { languageNames, type Language, type SourceFile } from "@/features/lesson/lessonTypes";
import { CodeEditor } from "./CodeEditor";
import { FileTabs } from "./FileTabs";

type Props = {
  language: Language;
  files: SourceFile[];
  onEdit: (path: string, content: string) => void;
};

/** One language of a lesson: its files and their editor. */
export function CodePanel({ language, files, onEdit }: Props) {
  const [path, setPath] = useState(files[0]?.path ?? "");
  const help = useId();
  const name = languageNames[language];
  const file = files.find((f) => f.path === path);
  return (
    <section
      aria-label={name}
      style={{ "--language": `var(--${language})` }}
      className="flex min-h-0 min-w-0 flex-col border-t-3 border-t-(--language) bg-card lg:not-last:border-r"
    >
      <div className="flex min-h-11 items-center gap-2 px-3 py-1.5">
        <h2 className="flex-1 font-semibold text-(--language)">{name}</h2>
      </div>
      <Tabs.Root value={path} onValueChange={setPath} className="flex min-h-0 flex-1 flex-col">
        <div className="border-y bg-editor">
          <FileTabs paths={files.map((f) => f.path)} />
        </div>
        {file && (
          <Tabs.Content value={path} tabIndex={-1} className="min-h-0 flex-1 outline-none">
            <CodeEditor
              key={path}
              language={language}
              value={file.content}
              label={`${name} code, ${path}`}
              describedBy={help}
              onChange={(content) => onEdit(path, content)}
            />
          </Tabs.Content>
        )}
      </Tabs.Root>
      <p id={help} className="sr-only">
        The Tab key indents. To leave the editor, press Escape and then Tab.
      </p>
    </section>
  );
}
