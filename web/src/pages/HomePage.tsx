import { ArrowRight } from "lucide-react";
import { Link } from "react-router";
import { Logo } from "@/components/Logo";
import { PageHeading } from "@/components/PageHeading";
import { Button } from "@/components/ui/button";
import { Comparison } from "@/features/home/Comparison";
import { CourseSections } from "@/features/home/CourseSections";
import { PageRows } from "@/features/home/PageRows";
import { ProgressTrack } from "@/features/home/ProgressTrack";
import { coursePages, lessonChapters, projectChapter, testing, webApp } from "@/features/lesson/course";
import type { SectionId } from "@/features/lesson/lessonTypes";
import { useProgress } from "@/features/progress/useProgress";
import { SchemeMenu } from "@/features/theme/SchemeMenu";
import { ThemeButton } from "@/features/theme/ThemeButton";

const lessonPages = lessonChapters.flatMap(({ pages }) => pages);

const intros: Record<SectionId, string> = {
  basics: "The small differences you meet in every Go file.",
  modeling: "Go has no classes and no inheritance. This is what you use instead.",
  errors: "No exceptions, and fewer surprises with null.",
  concurrency: "Goroutines, channels, and how to stop them in time.",
  "web-service": "The standard library brings JSON, HTTP and tests.",
};

export function HomePage() {
  return (
    <div className="mx-auto max-w-6xl px-4 sm:px-8">
      <header className="flex items-center gap-2.5 py-4 text-sm">
        <Logo />
        <span className="min-w-0 flex-1 font-semibold">Golang for Java Developers</span>
        <nav aria-label="On this page" className="flex gap-1 max-sm:hidden">
          <Button asChild variant="ghost" size="sm">
            <a href="#lessons">Lessons</a>
          </Button>
          <Button asChild variant="ghost" size="sm">
            <a href="#project">Project</a>
          </Button>
          <Button asChild variant="ghost" size="sm">
            <a href="#web-app">Web app</a>
          </Button>
          <Button asChild variant="ghost" size="sm">
            <a href="#testing">Testing</a>
          </Button>
        </nav>
        <SchemeMenu />
        <ThemeButton />
      </header>
      <main>
        <Welcome />
        <Comparison />

        <section aria-labelledby="lessons" className="pt-20 sm:pt-28">
          <div className="grid items-end gap-x-12 gap-y-6 pb-8 lg:grid-cols-[1fr_21rem]">
            <div>
              <h2 id="lessons" className="scroll-mt-6 text-3xl font-bold tracking-tight sm:text-4xl">
                Find the Go for what you know
              </h2>
              <p className="mt-3 max-w-[58ch] text-lg text-pretty text-muted-foreground">
                {lessonPages.length} short lessons, in an order that builds up. You can also jump straight to the Java you want to translate.
              </p>
            </div>
            <ProgressTrack pages={lessonPages} />
          </div>
          {lessonChapters.map(({ id, name, pages }) => (
            <section key={id} aria-labelledby={id} className="grid gap-x-12 gap-y-3 border-t py-8 lg:grid-cols-[13rem_1fr] lg:py-10">
              <div className="self-start lg:sticky lg:top-6 lg:py-3.5">
                <h3 id={id} className="text-xl leading-6 font-bold">
                  {name}
                </h3>
                <p className="mt-2 max-w-[48ch] text-[0.9375rem] text-pretty text-muted-foreground">{intros[id as SectionId]}</p>
              </div>
              <PageRows pages={pages} />
            </section>
          ))}
        </section>

        <Project />
        <CourseSections course={webApp} intro="The big project: a photo gallery with accounts, a database, uploads and its own server. You write every part yourself, without a framework." />
        <CourseSections
          course={testing}
          intro="Learn to trust your code: test a package, a client for someone else's service, and an app that was never meant to be tested. Each section ends with a hunt for bugs, which your own tests must find."
        />
      </main>
      <footer className="mt-16 border-t py-8 text-sm text-muted-foreground sm:mt-24">
        <p>Programs run with Java 21 and Go 1.27. Your progress and your changes stay in this browser.</p>
      </footer>
    </div>
  );
}

function Welcome() {
  const { last } = useProgress();
  const lastPage = coursePages.find(({ id }) => id === last);
  const next = lastPage ?? coursePages[0];
  return (
    <div className="grid items-end gap-x-12 gap-y-6 pt-10 pb-10 sm:pt-16 sm:pb-12 lg:grid-cols-[1fr_24rem]">
      <PageHeading className="text-[2.75rem] leading-[1.05] font-extrabold tracking-[-0.035em] text-balance sm:text-6xl lg:text-7xl">
        Learn <span className="text-go">Go</span> from the <span className="text-java">Java</span> you know
      </PageHeading>
      <div>
        <p className="max-w-[50ch] text-lg leading-relaxed text-pretty text-muted-foreground">
          Every lesson solves one small task in both languages, side by side. Change either program, run it, and compare.
        </p>
        {next && (
          <div className="mt-6">
            <Button asChild className="h-12 px-6 text-base has-[>svg]:px-6">
              <Link to={next.path}>
                {lastPage ? `Continue with ${lastPage.label}` : "Start with lesson 1"}
                <ArrowRight aria-hidden />
              </Link>
            </Button>
            <p className="mt-3 text-sm text-muted-foreground">{lastPage ? lastPage.title : "Free, and no account needed."}</p>
          </div>
        )}
      </div>
    </div>
  );
}

/** What the reader can build in the end, as they would see it in a terminal. */
function Project() {
  return (
    <section aria-labelledby={projectChapter.id} className="mt-12 rounded-lg border bg-card px-4 py-8 sm:mt-16 sm:px-8 lg:px-10 lg:py-12">
      <div className="grid items-center gap-x-12 gap-y-6 lg:grid-cols-2">
        <div>
          <h2 id={projectChapter.id} className="scroll-mt-6 text-3xl font-bold tracking-tight text-balance sm:text-4xl">
            {projectChapter.name}
          </h2>
          <p className="mt-3 max-w-[52ch] text-lg text-pretty text-muted-foreground">
            Put the lessons together. In {projectChapter.pages.length} steps, you build a small web service with a database, on your own computer.
          </p>
          <ProgressTrack pages={projectChapter.pages} className="mt-6 max-w-sm" />
        </div>
        <pre tabIndex={0} role="group" aria-label="Using the finished app" className="overflow-x-auto rounded-md border bg-editor p-4 font-mono text-[13px] leading-6 sm:p-5">
          <span className="text-muted-foreground">$ </span>curl -d <span className="tok-string">{`'{"url": "https://go.dev/doc"}'`}</span>
          {" \\\n    localhost:8080/api/links\n"}
          <span className="text-muted-foreground">{`{"code":"k3X9aQz",\n "shortUrl":"`}</span>
          <span className="text-go">http://localhost:8080/k3X9aQz</span>
          <span className="text-muted-foreground">{`",\n "url":"https://go.dev/doc"}`}</span>
        </pre>
      </div>
      <PageRows pages={projectChapter.pages} className="mt-8 border-t lg:grid lg:grid-flow-col lg:grid-cols-2 lg:grid-rows-4 lg:gap-x-12 lg:[&>li:nth-child(5)]:border-t-0" />
    </section>
  );
}
