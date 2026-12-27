import { Tabs } from "radix-ui";

/** The names of a program's files. It needs a Tabs.Root around it. */
export function FileTabs({ paths }: { paths: string[] }) {
  if (paths.length === 1) return <p className="px-3 py-1.5 font-mono text-xs text-muted-foreground">{paths[0]}</p>;
  return (
    <Tabs.List aria-label="Files" className="flex overflow-x-auto px-1">
      {paths.map((path) => (
        <Tabs.Trigger
          key={path}
          value={path}
          className="shrink-0 border-b-2 border-transparent px-2.5 py-1.5 font-mono text-xs text-muted-foreground -outline-offset-2 hover:text-foreground data-[state=active]:border-current data-[state=active]:text-foreground"
        >
          {path}
        </Tabs.Trigger>
      ))}
    </Tabs.List>
  );
}
