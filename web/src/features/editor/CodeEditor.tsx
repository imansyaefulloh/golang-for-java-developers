import { indentWithTab } from "@codemirror/commands";
import { go } from "@codemirror/lang-go";
import { java } from "@codemirror/lang-java";
import { indentUnit, syntaxHighlighting } from "@codemirror/language";
import { EditorState, Prec } from "@codemirror/state";
import { EditorView, keymap } from "@codemirror/view";
import { basicSetup } from "codemirror";
import { useEffect, useEffectEvent, useRef } from "react";
import { codeColors } from "@/lib/codeColors";
import type { Language } from "@/features/lesson/lessonTypes";

type Props = {
  language: Language;
  value: string;
  /** Read out by screen readers, such as "Main.java". */
  label: string;
  /** The id of a text that explains the keys. */
  describedBy: string;
  onChange: (value: string) => void;
  /** Called for Ctrl+Enter, or Cmd+Enter on a Mac. */
  onRun: () => void;
};

// The colors of the code itself are in index.css, because lesson texts share them.
const theme = EditorView.theme({
  "&": { height: "100%", backgroundColor: "var(--editor)", color: "var(--foreground)", fontSize: "13px" },
  ".cm-scroller": { fontFamily: "var(--font-mono)", lineHeight: "1.55" },
  ".cm-content": { caretColor: "var(--foreground)" },
  ".cm-gutters": { backgroundColor: "var(--editor)", color: "var(--muted-foreground)", border: "none" },
  ".cm-activeLine, .cm-activeLineGutter": { backgroundColor: "transparent" },
  "&.cm-focused .cm-activeLine, &.cm-focused .cm-activeLineGutter": { backgroundColor: "var(--editor-active)" },
  ".cm-cursor": { borderLeftColor: "var(--foreground)" },
  // A frame on top, because the line numbers would cover an outline.
  "&.cm-focused": { outline: "none" },
  "&.cm-focused::after": { content: '""', position: "absolute", inset: "0", zIndex: "300", border: "2px solid var(--ring)", pointerEvents: "none" },
  "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection": {
    backgroundColor: "var(--editor-selection) !important",
  },
  ".cm-selectionMatch, &.cm-focused .cm-matchingBracket": { backgroundColor: "var(--editor-selection)" },
  ".cm-foldGutter": { display: "none !important" },
  ".cm-tooltip, .cm-panels": { backgroundColor: "var(--popover)", color: "var(--popover-foreground)", borderColor: "var(--border)" },
  ".cm-tooltip-autocomplete ul li[aria-selected]": { backgroundColor: "var(--primary)", color: "var(--primary-foreground)" },
});

const languageSupport = {
  java: [java(), indentUnit.of("    ")],
  go: [go(), indentUnit.of("\t")], // as gofmt does
};

/** An editor for one file. Give it a new `key` to show another file. */
export function CodeEditor({ language, value, label, describedBy, onChange, onRun }: Props) {
  const parent = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView>(null);
  const changed = useEffectEvent(onChange);
  const runRequested = useEffectEvent(onRun);
  const initialValue = useEffectEvent(() => value);

  useEffect(() => {
    if (!parent.current) return;
    const editor = new EditorView({
      parent: parent.current,
      state: EditorState.create({
        doc: initialValue(),
        extensions: [
          // First, because the usual keys use Ctrl+Enter for a new line.
          Prec.highest(keymap.of([{ key: "Mod-Enter", run: () => (runRequested(), true) }])),
          basicSetup,
          keymap.of([indentWithTab]), // Escape, then Tab, leaves the editor.
          EditorState.tabSize.of(4),
          languageSupport[language],
          EditorView.lineWrapping,
          theme,
          codeColors.map((colors) => syntaxHighlighting(colors)),
          // The tab index changes nothing for keyboards, but tells accessibility tools that they work.
          EditorView.contentAttributes.of({ "aria-label": label, "aria-describedby": describedBy, tabindex: "0" }),
          EditorView.updateListener.of((update) => {
            if (update.docChanged) changed(update.state.doc.toString());
          }),
        ],
      }),
    });
    view.current = editor;
    return () => editor.destroy();
  }, [language, label, describedBy]);

  // Follows changes from outside, such as a reset, without disturbing typing.
  useEffect(() => {
    const editor = view.current;
    if (editor && editor.state.doc.toString() !== value) {
      editor.dispatch({ changes: { from: 0, to: editor.state.doc.length, insert: value } });
    }
  }, [value]);

  return <div ref={parent} className="h-full min-h-0" />;
}
