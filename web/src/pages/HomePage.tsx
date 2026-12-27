import { ArrowRight } from "lucide-react";
import { Link } from "react-router";
import { Logo } from "@/components/Logo";
import { PageHeading } from "@/components/PageHeading";
import { Button } from "@/components/ui/button";
import { allLessons, findLesson } from "@/features/lesson/lessons";
import { LessonList, lessonsBySection } from "@/features/progress/LessonList";
import { ThemeButton } from "@/features/theme/ThemeButton";
import { useProgress } from "@/features/progress/useProgress";

export function HomePage() {
  const { done, last } = useProgress();
  const lastLesson = findLesson(last);
  const first = lastLesson ?? allLessons[0];
  const finished = allLessons.filter(({ slug }) => done.includes(slug)).length;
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
                <Link to={`/lessons/${first.slug}`}>
                  {lastLesson ? `Continue with lesson ${lastLesson.number}` : "Start with lesson 1"}
                  <ArrowRight aria-hidden />
                </Link>
              </Button>
            )}
          </div>
          <Comparison />
        </div>

        <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 border-b pb-3">
          <h2 className="text-2xl font-bold">Lessons</h2>
          <p className="text-muted-foreground">
            {finished} of {allLessons.length} done
          </p>
        </div>
        {lessonsBySection.map((section) => (
          <section key={section.id} aria-labelledby={section.id} className="grid gap-x-12 gap-y-2 border-b py-6 lg:grid-cols-[14rem_1fr]">
            <h3 id={section.id} className="px-2 py-2 font-semibold lg:px-0">
              {section.name}
            </h3>
            <LessonList section={section} withSummaries />
          </section>
        ))}
      </main>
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
