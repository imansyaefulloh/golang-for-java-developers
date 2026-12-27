import { ArrowRight } from "lucide-react";
import { Link } from "react-router";
import { Logo } from "@/components/Logo";
import { PageHeading } from "@/components/PageHeading";
import { Button } from "@/components/ui/button";
import { coursePages, lessonChapters, projectChapter, type Chapter } from "@/features/lesson/course";
import { LessonList } from "@/features/progress/LessonList";
import { ThemeButton } from "@/features/theme/ThemeButton";
import { useProgress } from "@/features/progress/useProgress";

export function HomePage() {
  const { last } = useProgress();
  const lastPage = coursePages.find(({ id }) => id === last);
  const first = lastPage ?? coursePages[0];
  return (
    <div className="mx-auto max-w-5xl px-4 pb-20 sm:px-6">
      <header className="flex items-center gap-2 py-4 text-sm font-medium">
        <Logo />
        <span className="flex-1">Golang for Java Developers</span>
        <ThemeButton />
      </header>
      <main>
        <div className="grid items-center gap-x-12 gap-y-8 py-10 lg:grid-cols-[5fr_6fr] lg:py-16">
          <div>
            <PageHeading className="text-4xl leading-tight font-bold tracking-tight text-balance sm:text-5xl">Learn Go from the Java you know</PageHeading>
            <p className="mt-5 max-w-prose text-lg text-muted-foreground">
              Each lesson solves the same small task in Java and in Go, side by side. Change either program, run it, and compare what happens.
            </p>
            {first && (
              <Button asChild size="lg" className="mt-7">
                <Link to={first.path}>
                  {lastPage ? `Continue with ${lastPage.label}` : "Start with lesson 1"}
                  <ArrowRight aria-hidden />
                </Link>
              </Button>
            )}
          </div>
          <Comparison />
        </div>

        <PartHeading name="Lessons" pages={lessonChapters.flatMap(({ pages }) => pages)} />
        {lessonChapters.map((section) => (
          <section key={section.id} aria-labelledby={section.id} className="grid gap-x-12 gap-y-2 border-b py-6 lg:grid-cols-[14rem_1fr]">
            <h3 id={section.id} className="px-2 py-2 font-semibold lg:px-0">
              {section.name}
            </h3>
            <LessonList pages={section.pages} withSummaries />
          </section>
        ))}

        <section aria-labelledby={projectChapter.id} className="mt-14">
          <PartHeading id={projectChapter.id} name={projectChapter.name} pages={projectChapter.pages} />
          <div className="grid gap-x-12 gap-y-2 py-6 lg:grid-cols-[14rem_1fr]">
            <p className="max-w-prose px-2 py-2 text-muted-foreground lg:px-0">Put the lessons together. You build a small web service with a database, on your own computer.</p>
            <LessonList pages={projectChapter.pages} withSummaries />
          </div>
        </section>
      </main>
    </div>
  );
}

function PartHeading({ id, name, pages }: { id?: string; name: string; pages: Chapter["pages"] }) {
  const { done } = useProgress();
  return (
    <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 border-b pb-3">
      <h2 id={id} className="text-2xl font-bold">
        {name}
      </h2>
      <p className="text-muted-foreground">
        {pages.filter((page) => done.includes(page.id)).length} of {pages.length} done
      </p>
    </div>
  );
}

/** What the site is about, at a glance: the same loop in both languages. */
function Comparison() {
  return (
    <div className="grid overflow-hidden rounded-lg border bg-card font-mono text-[13px] leading-relaxed sm:grid-cols-2">
      <div className="border-t-3 border-java p-4 max-sm:border-b sm:border-r sm:border-r-border">
        <p className="mb-2 font-sans text-sm font-semibold text-java">Java</p>
        <pre className="overflow-x-auto">{`for (var name : names) {
    if (name.isEmpty()) {
        continue;
    }
    greet(name);
}`}</pre>
      </div>
      <div className="border-t-3 border-go p-4">
        <p className="mb-2 font-sans text-sm font-semibold text-go">Go</p>
        <pre className="overflow-x-auto">{`for _, name := range names {
    if name == "" {
        continue
    }
    greet(name)
}`}</pre>
      </div>
    </div>
  );
}
