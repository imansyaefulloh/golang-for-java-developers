import { useRef, type KeyboardEvent, type PointerEvent } from "react";
import { cn } from "@/lib/utils";
import { clamp, paneLimits, resizePane, usePanes, type Pane } from "./usePanes";

/** The explanation, Java and Go are never narrower, in rem. LessonLayout has the same number. */
const NARROWEST = 16;

type Measured = {
  /** How much the size grows if the border moves by one pixel to the right or down. */
  perPixel: number;
  min: number;
  max: number;
};

/** Finds out what is possible in this window. The box contains the panes on both sides. */
function measure(pane: Pane, size: number, box: DOMRect): Measured {
  const rem = parseFloat(getComputedStyle(document.documentElement).fontSize);
  const { min, max } = paneLimits[pane];
  switch (pane) {
    case "text":
      return { perPixel: 1 / rem, min, max: Math.max(min, Math.min(max, box.width / rem - 2 * NARROWEST)) };
    case "java": {
      const text = clamp(size, { min: NARROWEST, max: box.width / rem - 2 * NARROWEST });
      const both = box.width - text * rem;
      const narrowest = Math.min(50, (NARROWEST * rem * 100) / both);
      return { perPixel: 100 / both, min: Math.max(min, narrowest), max: Math.min(max, 100 - narrowest) };
    }
    case "output":
      return { perPixel: -100 / box.height, min, max };
  }
}

type Props = {
  pane: Pane;
  label: string;
  /** The id of the pane that gets this size. */
  controls: string;
  className?: string;
};

/** The border next to a pane. It can be dragged, or moved with the arrow keys. A double click brings the default back. */
export function PaneBorder({ pane, label, controls, className }: Props) {
  const panes = usePanes();
  const start = useRef<(Measured & { size: number; at: number }) | undefined>(undefined);
  const isRow = pane === "output";

  const measureNow = (border: HTMLElement) => {
    const box = border.closest(isRow ? "section" : "main")?.getBoundingClientRect() ?? new DOMRect();
    const measured = measure(pane, panes.text, box);
    return { ...measured, size: clamp(panes[pane], measured) };
  };
  const position = (event: PointerEvent) => (isRow ? event.clientY : event.clientX);

  const onPointerDown = (event: PointerEvent<HTMLDivElement>) => {
    if (event.button !== 0) return;
    event.currentTarget.setPointerCapture(event.pointerId);
    start.current = { ...measureNow(event.currentTarget), at: position(event) };
  };
  const onPointerMove = (event: PointerEvent) => {
    if (!start.current) return;
    const { size, at, perPixel } = start.current;
    resizePane(pane, clamp(size + (position(event) - at) * perPixel, start.current));
  };
  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const { size, perPixel, ...limits } = measureNow(event.currentTarget);
    const step = (pane === "text" ? 1 : 2) * Math.sign(perPixel);
    const sizes: Record<string, number> = {
      [isRow ? "ArrowUp" : "ArrowLeft"]: size - step,
      [isRow ? "ArrowDown" : "ArrowRight"]: size + step,
      Home: limits.min,
      End: limits.max,
    };
    const next = sizes[event.key];
    if (next === undefined) return;
    event.preventDefault(); // Otherwise, the page would scroll.
    resizePane(pane, clamp(next, limits));
  };

  return (
    <div
      role="separator"
      tabIndex={0}
      aria-label={label}
      aria-controls={controls}
      aria-orientation={isRow ? "horizontal" : "vertical"}
      aria-valuenow={Math.round(panes[pane])}
      aria-valuemin={paneLimits[pane].min}
      aria-valuemax={paneLimits[pane].max}
      title="Drag to resize. Double-click to reset."
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onLostPointerCapture={() => (start.current = undefined)}
      onDoubleClick={() => resizePane(pane, undefined)}
      onKeyDown={onKeyDown}
      className={cn(
        "group z-10 flex touch-none items-center justify-center select-none max-lg:hidden",
        isRow ? "h-2 cursor-row-resize pointer-coarse:h-4" : "w-2 cursor-col-resize pointer-coarse:w-4",
        className,
      )}
    >
      <span
        aria-hidden
        className={cn(
          "rounded-full bg-muted-foreground/70 transition-colors group-hover:bg-ring group-focus-visible:bg-ring group-active:bg-ring",
          isRow ? "h-1 w-10" : "h-10 w-1",
        )}
      />
    </div>
  );
}
