import Markdown, { type Components } from "react-markdown";
import { blockInfo } from "@/features/project/projectFiles";
import { FileBlock, SpringBlock } from "./FileBlock";
import { HighlightedCode } from "./HighlightedCode";

const components: Components = {
  // Only code blocks have a class, which names their language.
  code({ className, children }) {
    const language = /language-(java|go)\b/.exec(className ?? "")?.[1];
    if (language !== "java" && language !== "go") return <code>{children}</code>;
    return <HighlightedCode language={language} code={String(children).replace(/\n$/, "")} />;
  },
  // Long lines scroll, so the keyboard must reach them.
  pre({ node, children }) {
    const code = node?.children[0];
    const { file, spring } = blockInfo(code?.type === "element" ? String(code.data?.meta ?? "") : "");
    if (spring) return <SpringBlock name={spring}>{children}</SpringBlock>;
    if (file && code?.type === "element") {
      const text = code.children[0];
      return <FileBlock name={file} code={text?.type === "text" ? text.value : ""}>{children}</FileBlock>;
    }
    return (
      <pre tabIndex={0} role="group" aria-label="Example">
        {children}
      </pre>
    );
  },
};

/** The text of a lesson or a step. HTML in it is shown as text, not rendered. */
export function Explanation({ text }: { text: string }) {
  return (
    <div className="lesson-text">
      <Markdown components={components}>{text}</Markdown>
    </div>
  );
}
