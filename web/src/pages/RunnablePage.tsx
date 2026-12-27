import { useEffect } from "react";
import { CodePanel } from "@/features/editor/CodePanel";
import { useSavedCode } from "@/features/editor/useSavedCode";
import { Explanation } from "@/features/lesson/Explanation";
import { LessonLayout } from "@/features/lesson/LessonLayout";
import { LessonNavigation } from "@/features/lesson/LessonNavigation";
import type { CoursePage } from "@/features/lesson/course";
import type { Language, LessonContent } from "@/features/lesson/lessonTypes";
import { DoneButton } from "@/features/progress/DoneButton";
import { setLastOpened } from "@/features/progress/useProgress";
import { RunBothButton } from "@/features/runner/RunBothButton";
import { isActive, useRun, useRunsOff } from "@/features/runner/useRun";
import { CourseHeader } from "./CourseHeader";

type Props = { page: CoursePage; explanation: string } & Pick<LessonContent, "code" | "mode">;

/** A text next to a Java and a Go program that can be changed and run. */
export function RunnablePage({ page, explanation, code, mode }: Props) {
  const [runsOff, setRunsOff] = useRunsOff();
  const programs = {
    java: { code: useSavedCode(page.id, "java", code.java), run: useRun("java", mode, setRunsOff) },
    go: { code: useSavedCode(page.id, "go", code.go), run: useRun("go", mode, setRunsOff) },
  };
  const start = (language: Language) => void programs[language].run.run(programs[language].code.files);

  useEffect(() => setLastOpened(page.id), [page.id]);

  return (
    <div className="flex flex-col lg:h-dvh lg:min-h-144">
      <CourseHeader page={page}>
        {!runsOff && (
          <RunBothButton
            active={isActive(programs.java.run.state) || isActive(programs.go.run.state)}
            onRun={() => {
              start("go"); // First, because it is usually faster.
              start("java");
            }}
          />
        )}
      </CourseHeader>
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
      <LessonNavigation path={page.path}>
        <DoneButton id={page.id} />
      </LessonNavigation>
    </div>
  );
}
