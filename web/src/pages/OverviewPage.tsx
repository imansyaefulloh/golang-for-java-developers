import { ArrowRight } from "lucide-react";
import { Link } from "react-router";
import { PageHeading } from "@/components/PageHeading";
import { Button } from "@/components/ui/button";
import { CourseProgress } from "@/features/home/CourseProgress";
import { courses, type CourseInfo } from "@/features/home/courses";
import { CourseSections } from "@/features/home/CourseSections";
import { LessonSections } from "@/features/home/LessonSections";
import { PageRows } from "@/features/home/PageRows";
import { SiteFooter } from "@/features/home/SiteFooter";
import { SiteHeader } from "@/features/home/SiteHeader";
import { useNext } from "@/features/home/useNext";
import { testing, webApp, type CoursePage } from "@/features/lesson/course";

/** All lessons, steps or chapters of one course. */
export function OverviewPage({ course }: { course: CourseInfo }) {
  const { page, target, label } = useNext(course.pages);
  const next = courses[courses.findIndex(({ path }) => path === course.path) + 1];
  return (
    <div className="mx-auto max-w-6xl px-4 sm:px-8">
      <SiteHeader />
      <main>
        <div className="grid items-end gap-x-12 gap-y-6 pt-8 pb-10 sm:pt-14 sm:pb-12 lg:grid-cols-[1fr_18rem]">
          <div>
            <PageHeading title={course.name} className="text-4xl font-extrabold tracking-tight text-balance sm:text-5xl">
              {course.name}
            </PageHeading>
            <p className="mt-4 max-w-[58ch] text-lg text-pretty text-muted-foreground">{course.intro}</p>
          </div>
          <div>
            <CourseProgress course={course} />
            {target && (
              <Button asChild className="mt-4 h-11 px-5 text-base has-[>svg]:px-5">
                <Link to={target.path}>
                  {label}
                  <ArrowRight aria-hidden />
                </Link>
              </Button>
            )}
          </div>
        </div>
        <CourseContents path={course.path} pages={course.pages} openPage={page} />
        <div className="flex flex-wrap items-center justify-between gap-4 pt-12">
          <Button asChild variant="ghost" className="-ml-3">
            <Link to="/">All courses</Link>
          </Button>
          {next && (
            <Button asChild variant="outline" className="h-auto min-h-9 whitespace-normal">
              <Link to={next.path}>
                Next course: {next.name}
                <ArrowRight aria-hidden />
              </Link>
            </Button>
          )}
        </div>
      </main>
      <SiteFooter />
    </div>
  );
}

function CourseContents({ path, pages, openPage }: { path: string; pages: readonly CoursePage[]; openPage: CoursePage | undefined }) {
  switch (path) {
    case "/lessons":
      return <LessonSections />;
    case "/web-app":
      return <CourseSections sections={webApp.sections} openPage={openPage} />;
    case "/testing":
      return <CourseSections sections={testing.sections} openPage={openPage} />;
    default:
      return <PageRows pages={pages} className="border-y" />;
  }
}
