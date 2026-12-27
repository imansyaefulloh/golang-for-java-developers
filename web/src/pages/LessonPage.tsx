import { use, useEffect } from "react";
import { Link, useParams } from "react-router";
import { Logo } from "@/components/Logo";
import { PageHeading } from "@/components/PageHeading";
import { CodePanel } from "@/features/editor/CodePanel";
import { useSavedCode } from "@/features/editor/useSavedCode";
import { Explanation } from "@/features/lesson/Explanation";
import { LessonLayout } from "@/features/lesson/LessonLayout";
import { LessonNavigation } from "@/features/lesson/LessonNavigation";
import { findLesson, loadLesson } from "@/features/lesson/lessons";
import type { Language, LessonInfo } from "@/features/lesson/lessonTypes";
import { DoneButton } from "@/features/progress/DoneButton";
import { LessonMenu } from "@/features/progress/LessonMenu";
import { setLastOpened } from "@/features/progress/useProgress";
import { RunBothButton } from "@/features/runner/RunBothButton";
import { isActive, useRun, useRunsOff } from "@/features/runner/useRun";
import { ThemeButton } from "@/features/theme/ThemeButton";
import { NotFoundPage } from "./NotFoundPage";

export default function LessonPage() {
  const lesson = findLesson(useParams().slug);
  return lesson ? <Lesson key={lesson.slug} lesson={lesson} /> : <NotFoundPage />;
}

function Lesson({ lesson }: { lesson: LessonInfo }) {
  const { explanation, code, mode } = use(loadLesson(lesson.slug));
  const [runsOff, setRunsOff] = useRunsOff();
  const programs = {
    java: { code: useSavedCode(lesson.slug, "java", code.java), run: useRun("java", mode, setRunsOff) },
    go: { code: useSavedCode(lesson.slug, "go", code.go), run: useRun("go", mode, setRunsOff) },
  };
  const start = (language: Language) => void programs[language].run.run(programs[language].code.files);

  useEffect(() => setLastOpened(lesson.slug), [lesson.slug]);

  return (
    <div className="flex flex-col lg:h-dvh lg:min-h-144">
      <header className="flex flex-wrap items-center gap-2 border-b bg-card px-4 py-2.5">
        <Link to="/" aria-label="Home" className="rounded-sm p-1">
          <Logo />
        </Link>
        <LessonMenu key={lesson.slug} current={lesson.slug} />
        <PageHeading title={lesson.title} className="min-w-0 flex-1 text-lg leading-tight font-semibold max-sm:order-last max-sm:basis-full max-sm:px-1 lg:truncate">
          {lesson.number}. {lesson.title}
        </PageHeading>
        <ThemeButton />
        {!runsOff && (
          <RunBothButton
            active={isActive(programs.java.run.state) || isActive(programs.go.run.state)}
            onRun={() => {
              start("go"); // First, because it is usually faster.
              start("java");
            }}
          />
        )}
      </header>
      {runsOff && (
        <p role="status" className="border-b bg-secondary px-4 py-2 text-sm">
          Running programs is switched off at the moment. You can still read all lessons and change the code.
        </p>
      )}
      <LessonLayout
        explanation={<Explanation text={explanation} />}
        panel={(language, className) => (
          <CodePanel
            key={language}
            language={language}
            className={className}
            code={programs[language].code}
            run={programs[language].run.state}
            onRun={runsOff ? undefined : () => start(language)}
          />
        )}
      />
      <LessonNavigation lesson={lesson}>
        <DoneButton slug={lesson.slug} />
      </LessonNavigation>
    </div>
  );
}
