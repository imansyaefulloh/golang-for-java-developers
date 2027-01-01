import { useMemo } from "react";
import Markdown, { type Components } from "react-markdown";
import { blockInfo } from "@/features/project/projectFiles";
import { ChangedCode } from "./ChangedCode";
import { ClosedBlock, FileBlock } from "./FileBlock";
import { HighlightedCode } from "./HighlightedCode";

type Files = Readonly<Record<string, string>>;

const noFiles: Files = {};

const createComponents = (files: Files): Components => ({
  // Only code blocks have a class, which names their language.
  code({ className, children }) {
    const language = /language-(\w+)/.exec(className ?? "")?.[1];
    if (!language) return <code>{children}</code>;
    return <HighlightedCode language={language} code={String(children).replace(/\n$/, "")} />;
  },
  // Long lines scroll, so the keyboard must reach them.
  pre({ node, children }) {
    const code = node?.children[0];
    const language = code?.type === "element" ? /language-(\w+)/.exec(String(code.properties.className))?.[1] : undefined;
    const { file, spring, java, solution, change } = blockInfo(code?.type === "element" ? String(code.data?.meta ?? "") : "");
    if (spring) return <ClosedBlock kind="spring" name={spring}>{children}</ClosedBlock>;
    if (java) return <ClosedBlock kind="java" name={java}>{children}</ClosedBlock>;
    // The folder is the one of the hunt, so the file's name says enough.
    if (solution) return <ClosedBlock kind="solution" name={solution.split("/").at(-1) ?? solution}>{children}</ClosedBlock>;
    const first = code?.type === "element" ? code.children[0] : undefined;
    const text = first?.type === "text" ? first.value : "";
    if (file) return <FileBlock name={file} code={text}>{children}</FileBlock>;
    if (change) {
      return (
        <FileBlock name={change} code={files[change] ?? ""} isChange>
          <ChangedCode code={text.replace(/\n$/, "")} language={language} />
        </FileBlock>
      );
    }
    return (
      <pre tabIndex={0} role="group" aria-label="Example">
        {children}
      </pre>
    );
  },
});

/** The text of a lesson or a step. HTML in it is shown as text, not rendered. `files` are the ones of which the text shows only the changes. */
export function Explanation({ text, files = noFiles }: { text: string; files?: Files }) {
  const components = useMemo(() => createComponents(files), [files]);
  return (
    <div className="lesson-text">
      <Markdown components={components}>{text}</Markdown>
    </div>
  );
}
