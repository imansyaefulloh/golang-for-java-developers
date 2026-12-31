import { use, useEffect, type ReactNode } from "react";
import { useParams } from "react-router";
import { coursePages, type CoursePage } from "@/features/lesson/course";
import { Explanation } from "@/features/lesson/Explanation";
import { LessonNavigation } from "@/features/lesson/LessonNavigation";
import { DoneButton } from "@/features/progress/DoneButton";
import { setLastOpened } from "@/features/progress/useProgress";
import { loadStep, type ProjectName } from "@/features/project/steps";
import { CourseHeader } from "./CourseHeader";
import { NotFoundPage } from "./NotFoundPage";
import { RunnablePage } from "./RunnablePage";

/** A step or chapter of a guided project. */
export default function ProjectPage({ project }: { project: ProjectName }) {
  const { slug = "" } = useParams();
  const page = coursePages.find(({ path }) => path === `/${project}/${slug}`);
  return page ? <Step key={page.id} project={project} slug={slug} page={page} /> : <NotFoundPage />;
}

function Step({ project, slug, page }: { project: ProjectName; slug: string; page: CoursePage }) {
  const { text, files, program } = use(loadStep(project, slug));
  const explanation = <Explanation text={text} files={files} />;
  return program ? <RunnablePage page={page} explanation={explanation} code={program.code} mode={program.mode} /> : <TextPage page={page}>{explanation}</TextPage>;
}

/** A step that the reader follows on their own computer. */
function TextPage({ page, children }: { page: CoursePage; children: ReactNode }) {
  useEffect(() => setLastOpened(page.id), [page.id]);
  return (
    <div className="flex min-h-dvh flex-col">
      <CourseHeader page={page} />
      <main className="flex-1 px-4 pb-12 sm:px-6">
        <div className="project-text mx-auto max-w-3xl">{children}</div>
      </main>
      <div className="sticky bottom-0">
        <LessonNavigation path={page.path}>
          <DoneButton id={page.id} />
        </LessonNavigation>
      </div>
    </div>
  );
}
