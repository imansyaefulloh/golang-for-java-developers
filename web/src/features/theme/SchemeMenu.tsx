import { Check, Palette } from "lucide-react";
import { DropdownMenu } from "radix-ui";
import { Button } from "@/components/ui/button";
import { chooseScheme, schemes, useScheme, type Scheme } from "./useScheme";

/** Chooses the color scheme. The menu stays open, so visitors can try several. It has no portal, because it belongs to the header. */
export function SchemeMenu() {
  const scheme = useScheme();
  return (
    <DropdownMenu.Root modal={false}>
      <DropdownMenu.Trigger asChild>
        <Button variant="ghost" size="icon-sm" aria-label="Color scheme" title="Color scheme">
          <Palette aria-hidden />
        </Button>
      </DropdownMenu.Trigger>
      <DropdownMenu.Content
        align="end"
        sideOffset={6}
        collisionPadding={8}
        className="z-50 w-64 rounded-lg border bg-popover p-1 text-sm text-popover-foreground shadow-lg"
      >
        <DropdownMenu.RadioGroup value={scheme} onValueChange={(value) => chooseScheme(value as Scheme)} aria-label="Color scheme">
          {Object.entries(schemes).map(([id, name]) => (
            <DropdownMenu.RadioItem
              key={id}
              value={id}
              onSelect={(event) => event.preventDefault()}
              className="flex cursor-pointer items-center gap-2 rounded-md p-2 outline-none data-highlighted:bg-accent"
            >
              <Check aria-hidden className={`size-4 shrink-0 ${id === scheme ? "" : "invisible"}`} />
              <span className="flex-1">{name}</span>
              <Swatch scheme={id} />
            </DropdownMenu.RadioItem>
          ))}
        </DropdownMenu.RadioGroup>
      </DropdownMenu.Content>
    </DropdownMenu.Root>
  );
}

/** Some colors of the code in this scheme. */
function Swatch({ scheme }: { scheme: string }) {
  return (
    <span aria-hidden data-scheme={scheme} className="flex gap-1 rounded-md border bg-editor px-2 py-1.5">
      {["bg-(--code-keyword)", "bg-(--code-string)", "bg-(--code-number)", "bg-(--code-type)", "bg-(--code-function)"].map((color) => (
        <span key={color} className={`size-2.5 rounded-full ${color}`} />
      ))}
    </span>
  );
}
