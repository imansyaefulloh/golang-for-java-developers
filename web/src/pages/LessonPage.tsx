import { use } from "react";
import { Link, useParams } from "react-router";
import { Logo } from "@/components/Logo";
import { PageHeading } from "@/components/PageHeading";
import { Explanation } from "@/features/lesson/Explanation";
import { HighlightedCode } from "@/features/lesson/HighlightedCode";
import { LessonNavigation } from "@/features/lesson/LessonNavigation";
import { findLesson, loadLesson } from "@/features/lesson/lessons";
import { languageNames, languages, type LessonInfo } from "@/features/lesson/lessonTypes";
import { NotFoundPage } from "./NotFoundPage";

export default function LessonPage() {
  const lesson = findLesson(useParams().slug);
  return lesson ? <Lesson key={lesson.slug} lesson={lesson} /> : <NotFoundPage />;
}

function Lesson({ lesson }: { lesson: LessonInfo }) {
  const { explanation, code } = use(loadLesson(lesson.slug));
  return (
    <div className="flex flex-col lg:h-dvh lg:min-h-144">
      <header className="flex items-center gap-4 border-b bg-card px-4 py-2.5">
        <Link to="/" className="flex items-center gap-2 text-sm">
          <Logo />
          Lessons
        </Link>
        <PageHeading title={lesson.title} className="min-w-0 flex-1 text-lg font-semibold lg:truncate">
          {lesson.number}. {lesson.title}
        </PageHeading>
      </header>
      <main className="grid min-h-0 flex-1 lg:grid-cols-[23rem_minmax(0,1fr)_minmax(0,1fr)]">
        <section aria-label="Explanation" className="overflow-y-auto bg-card px-5 pb-8 lg:border-r">
          <Explanation text={explanation} />
        </section>
        {languages.map((language) => (
          <section key={language} aria-label={languageNames[language]} className="min-w-0 border-l p-4">
            {code[language].map(({ path, content }) => (
              <pre key={path} className="overflow-x-auto text-[13px]">
                <HighlightedCode language={language} code={content} />
              </pre>
            ))}
          </section>
        ))}
      </main>
      <LessonNavigation lesson={lesson} />
    </div>
  );
}
