import { use, useEffect } from "react";
import { useParams } from "react-router";
import { coursePages, type CoursePage } from "@/features/lesson/course";
import { Explanation } from "@/features/lesson/Explanation";
import { LessonNavigation } from "@/features/lesson/LessonNavigation";
import { DoneButton } from "@/features/progress/DoneButton";
import { setLastOpened } from "@/features/progress/useProgress";
import { loadStep } from "@/features/project/steps";
import { CourseHeader } from "./CourseHeader";
import { NotFoundPage } from "./NotFoundPage";
import { RunnablePage } from "./RunnablePage";

export default function ProjectPage() {
  const { slug = "" } = useParams();
  const page = coursePages.find(({ path }) => path === `/project/${slug}`);
  return page ? <Step key={slug} slug={slug} page={page} /> : <NotFoundPage />;
}

function Step({ slug, page }: { slug: string; page: CoursePage }) {
  const { text, program } = use(loadStep(slug));
  return program ? <RunnablePage page={page} explanation={text} code={program.code} mode={program.mode} /> : <TextPage page={page} text={text} />;
}

/** A step that the reader follows on their own computer. */
function TextPage({ page, text }: { page: CoursePage; text: string }) {
  useEffect(() => setLastOpened(page.id), [page.id]);
  return (
    <div className="flex min-h-dvh flex-col">
      <CourseHeader page={page} />
      <main className="flex-1 px-4 pb-12 sm:px-6">
        <div className="project-text mx-auto max-w-3xl">
          <Explanation text={text} />
        </div>
      </main>
      <div className="sticky bottom-0">
        <LessonNavigation path={page.path}>
          <DoneButton id={page.id} />
        </LessonNavigation>
      </div>
    </div>
  );
}
