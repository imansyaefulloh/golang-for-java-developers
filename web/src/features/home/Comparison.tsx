import { ArrowRight } from "lucide-react";
import { Tabs } from "radix-ui";
import { Link } from "react-router";
import { CodeSample } from "./CodeSample";
import { examples } from "./examples";

/** What the site is about, at a glance: the same task in both languages. */
export function Comparison() {
  return (
    <Tabs.Root defaultValue={examples[0]?.lesson} className="overflow-hidden rounded-lg border bg-card">
      <Tabs.List aria-label="Compare Java and Go" className="flex overflow-x-auto overflow-y-hidden border-b px-1 sm:px-3">
        {examples.map(({ name, lesson }) => (
          <Tabs.Trigger
            key={lesson}
            value={lesson}
            className="shrink-0 border-b-2 border-transparent px-2.5 py-3 text-sm font-medium text-muted-foreground -outline-offset-2 hover:text-foreground data-[state=active]:border-primary data-[state=active]:text-foreground sm:px-3"
          >
            {name}
          </Tabs.Trigger>
        ))}
      </Tabs.List>
      {examples.map((example) => (
        <Tabs.Content key={example.lesson} value={example.lesson} tabIndex={-1} className="motion-safe:animate-appear">
          <div className="grid gap-px bg-border md:grid-cols-2">
            <CodeSample example={example} language="java" />
            <CodeSample example={example} language="go" />
          </div>
          <div className="flex flex-wrap items-center justify-between gap-x-8 gap-y-2 border-t px-4 py-3.5 sm:px-6">
            <p className="max-w-[75ch] text-pretty text-[0.9375rem]">{example.note}</p>
            <Link to={`/lessons/${example.lesson}`} className="group inline-flex items-center gap-1.5 py-1 text-sm font-medium text-primary underline-offset-4 hover:underline">
              <span>
                Run it in the lesson <span className="sr-only">about {example.name.toLowerCase()}</span>
              </span>
              <ArrowRight aria-hidden className="size-4 transition-transform motion-safe:group-hover:translate-x-0.5" />
            </Link>
          </div>
        </Tabs.Content>
      ))}
    </Tabs.Root>
  );
}
