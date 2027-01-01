import { Check, Copy } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

/** A file that the reader copies into their own project, or only its changes. The button always copies the whole file. */
export function FileBlock({ name, code, isChange = false, children }: { name: string; code: string; isChange?: boolean; children: ReactNode }) {
  return (
    <figure className="my-4 overflow-hidden rounded-lg border bg-background">
      <figcaption className="flex items-center justify-between gap-2 border-b bg-card py-1 pr-1 pl-3.5 font-mono text-[13px]">
        <span className="min-w-0 break-all">
          {name}
          {isChange && <span className="ml-2 font-sans text-muted-foreground">changes</span>}
        </span>
        <CopyButton name={name} text={code} label={isChange ? "Copy whole file" : "Copy"} />
      </figcaption>
      <pre tabIndex={0} role="group" aria-label={isChange ? `Changes in ${name}` : name} className={isChange ? "file-code px-0!" : "file-code"}>
        {children}
      </pre>
    </figure>
  );
}

const closed = {
  spring: { title: "The same in Spring:", note: "For comparison only. Spring doesn't run on this site.", label: "Spring", className: "border-l-3 border-l-java" },
  java: { title: "The same in Java:", note: "For comparison only. This code doesn't run on this site.", label: "Java", className: "border-l-3 border-l-java" },
  solution: { title: "Our solution:", note: "Yours can look different. What counts is which bugs it finds.", label: "Our solution", className: "border-l-3 border-l-go" },
};

/** Code that stays closed until someone wants to see it, because it is for comparison or gives something away. */
export function ClosedBlock({ kind, name, children }: { kind: keyof typeof closed; name: string; children: ReactNode }) {
  const { title, note, label, className } = closed[kind];
  return (
    <details className={cn("my-4 overflow-hidden rounded-lg border bg-background", className)}>
      <summary className="cursor-pointer bg-card px-3.5 py-2 font-medium hover:bg-accent">
        {title} <span className="font-mono text-[13px]">{name}</span>
      </summary>
      <p className="border-t px-3.5 text-sm text-muted-foreground">{note}</p>
      <pre tabIndex={0} role="group" aria-label={`${label}: ${name}`} className="file-code">
        {children}
      </pre>
    </details>
  );
}

function CopyButton({ name, text, label }: { name: string; text: string; label: string }) {
  const [state, setState] = useState<"idle" | "copied" | "failed">("idle");
  useEffect(() => {
    if (state === "idle") return;
    const timer = setTimeout(() => setState("idle"), 2500);
    return () => clearTimeout(timer);
  }, [state]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setState("copied");
    } catch {
      setState("failed"); // The browser doesn't allow it.
    }
  }
  return (
    <span className="flex shrink-0 items-center font-sans">
      <span role="status" className="text-sm text-muted-foreground">
        {state === "copied" ? "Copied" : state === "failed" ? "Select the code and copy it yourself" : ""}
      </span>
      <Button variant="ghost" size="sm" aria-label={`${label}${label === "Copy" ? "" : ":"} ${name}`} onClick={() => void copy()}>
        {state === "copied" ? <Check aria-hidden /> : <Copy aria-hidden />}
        {label}
      </Button>
    </span>
  );
}
