import Markdown, { type Components } from "react-markdown";
import { HighlightedCode } from "./HighlightedCode";

const components: Components = {
  // Only code blocks have a class, which names their language.
  code({ className, children }) {
    const language = /language-(java|go)\b/.exec(className ?? "")?.[1];
    if (language !== "java" && language !== "go") return <code>{children}</code>;
    return <HighlightedCode language={language} code={String(children).replace(/\n$/, "")} />;
  },
  // Long lines scroll, so the keyboard must reach them.
  pre: ({ children }) => (
    <pre tabIndex={0} role="group" aria-label="Example">
      {children}
    </pre>
  ),
};

/** A lesson's text. HTML in it is shown as text, not rendered. */
export function Explanation({ text }: { text: string }) {
  return (
    <div className="lesson-text">
      <Markdown components={components}>{text}</Markdown>
    </div>
  );
}
