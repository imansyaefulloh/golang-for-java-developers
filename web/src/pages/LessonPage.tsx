import { use, useEffect } from "react";
import { Link, useParams } from "react-router";
import { Logo } from "@/components/Logo";
import { PageHeading } from "@/components/PageHeading";
import { CodePanel } from "@/features/editor/CodePanel";
import { useSavedCode } from "@/features/editor/useSavedCode";
import { Explanation } from "@/features/lesson/Explanation";
import { LessonNavigation } from "@/features/lesson/LessonNavigation";
import { findLesson, loadLesson } from "@/features/lesson/lessons";
import type { LessonInfo } from "@/features/lesson/lessonTypes";
import { DoneButton } from "@/features/progress/DoneButton";
import { LessonMenu } from "@/features/progress/LessonMenu";
import { setLastOpened } from "@/features/progress/useProgress";
import { RunBothButton } from "@/features/runner/RunBothButton";
import { isActive, useRun, useRunsOff } from "@/features/runner/useRun";
import { NotFoundPage } from "./NotFoundPage";

export default function LessonPage() {
  const lesson = findLesson(useParams().slug);
  return lesson ? <Lesson key={lesson.slug} lesson={lesson} /> : <NotFoundPage />;
}

function Lesson({ lesson }: { lesson: LessonInfo }) {
  const { explanation, code } = use(loadLesson(lesson.slug));
  const java = useSavedCode(lesson.slug, "java", code.java);
  const go = useSavedCode(lesson.slug, "go", code.go);
  const [runsOff, setRunsOff] = useRunsOff();
  const javaRun = useRun("java", setRunsOff);
  const goRun = useRun("go", setRunsOff);
  useEffect(() => setLastOpened(lesson.slug), [lesson.slug]);
  const runJava = () => void javaRun.run(java.files);
  const runGo = () => void goRun.run(go.files);
  return (
    <div className="flex flex-col lg:h-dvh lg:min-h-144">
      <header className="flex items-center gap-2 border-b bg-card px-4 py-2.5">
        <Link to="/" aria-label="Home" className="rounded-sm p-1">
          <Logo />
        </Link>
        <LessonMenu key={lesson.slug} current={lesson.slug} />
        <PageHeading title={lesson.title} className="min-w-0 flex-1 text-lg font-semibold lg:truncate">
          {lesson.number}. {lesson.title}
        </PageHeading>
        {!runsOff && (
          <RunBothButton
            active={isActive(javaRun.state) || isActive(goRun.state)}
            onRun={() => {
              runGo(); // First, because it is usually faster.
              runJava();
            }}
          />
        )}
      </header>
      {runsOff && (
        <p role="status" className="border-b bg-secondary px-4 py-2 text-sm">
          Running programs is switched off at the moment. You can still read all lessons and change the code.
        </p>
      )}
      <main className="grid min-h-0 flex-1 lg:grid-rows-[minmax(0,1fr)] lg:grid-cols-[23rem_minmax(0,1fr)_minmax(0,1fr)]">
        <section aria-label="Explanation" className="overflow-y-auto bg-card px-5 pb-8 lg:border-r">
          <Explanation text={explanation} />
        </section>
        <CodePanel language="java" code={java} run={javaRun.state} onRun={runsOff ? undefined : runJava} />
        <CodePanel language="go" code={go} run={goRun.state} onRun={runsOff ? undefined : runGo} />
      </main>
      <LessonNavigation lesson={lesson}>
        <DoneButton slug={lesson.slug} />
      </LessonNavigation>
    </div>
  );
}
