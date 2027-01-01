import { ArrowDown, ArrowRight } from "lucide-react";
import { cn } from "@/lib/utils";
import { counterparts } from "./counterparts";

/* Small pictures of what each course is about. They are decoration: the cards hide them from screen readers. */

const translations = ["slices-and-arraylist", "interfaces", "errors-instead-of-exceptions", "defer-panic-and-recover", "goroutines-and-channels", "mutexes-and-data-races"];

/** A few of the translations in the lessons. */
export function TranslationsPicture() {
  return (
    <div className="flex h-full flex-col justify-center divide-y px-5 py-3 font-mono text-[13px] sm:px-8 sm:text-sm">
      {translations.map((lesson) => (
        <div key={lesson} className="grid grid-cols-[1fr_1rem_1fr] items-center gap-3 py-2.5 sm:gap-5">
          <span className="text-right text-java">{counterparts[lesson]?.[0]}</span>
          <ArrowRight className="size-4 text-muted-foreground" />
          <span className="text-go">{counterparts[lesson]?.[1]}</span>
        </div>
      ))}
    </div>
  );
}

/** A long address becomes a short one. */
export function ShortLinkPicture() {
  return (
    <div className="flex h-full flex-col items-start justify-center gap-2.5 overflow-hidden px-5 font-mono text-[13px] whitespace-nowrap md:max-lg:text-xs">
      <span className="text-muted-foreground">https://go.dev/doc/comment</span>
      <ArrowDown className="size-4 text-muted-foreground" />
      <span className="rounded-md border border-go/40 bg-go/10 px-2 py-1.5 font-semibold text-go">localhost:8080/k3X9aQz</span>
    </div>
  );
}

const photos = ["bg-go/70", "bg-java/60", "bg-go/25", "bg-java/25", "bg-go/45", "bg-java/80"];

/** A browser window with photos. */
export function GalleryPicture() {
  return (
    <div className="h-full overflow-hidden px-5 pt-5">
      <div className="h-full rounded-t-md border border-b-0 bg-card">
        <div className="flex items-center gap-1.5 border-b px-3 py-2">
          <span className="size-2 rounded-full bg-input" />
          <span className="size-2 rounded-full bg-input" />
          <span className="ml-2 h-2 w-24 rounded-full bg-muted" />
        </div>
        <div className="grid grid-cols-3 gap-2 p-3">
          {photos.map((color) => (
            <span key={color} className={cn("h-12 rounded-sm", color)} />
          ))}
        </div>
      </div>
    </div>
  );
}

/** A test finds a bug. */
export function TestPicture() {
  return (
    <div className="flex h-full flex-col justify-center overflow-hidden px-5 font-mono text-[13px] leading-6 whitespace-pre">
      <span className="text-muted-foreground">$ go test ./parcel</span>
      <span className="font-semibold text-destructive">--- FAIL: TestPrice</span>
      <span>{"    2 kg: got 9000"}</span>
      <span>{"         want 12000"}</span>
    </div>
  );
}
