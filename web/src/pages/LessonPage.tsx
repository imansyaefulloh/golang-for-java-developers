import { use } from "react";
import { useParams } from "react-router";
import { coursePages, type CoursePage } from "@/features/lesson/course";
import { loadLesson } from "@/features/lesson/lessons";
import { NotFoundPage } from "./NotFoundPage";
import { RunnablePage } from "./RunnablePage";

export default function LessonPage() {
  const { slug = "" } = useParams();
  const page = coursePages.find(({ path }) => path === `/lessons/${slug}`);
  return page ? <Lesson key={slug} slug={slug} page={page} /> : <NotFoundPage />;
}

function Lesson({ slug, page }: { slug: string; page: CoursePage }) {
  const { explanation, code, mode } = use(loadLesson(slug));
  return <RunnablePage page={page} explanation={explanation} code={code} mode={mode} />;
}
