import type { ReactNode } from "react";
import { Link } from "react-router";
import { Logo } from "@/components/Logo";
import { PageHeading } from "@/components/PageHeading";
import type { CoursePage } from "@/features/lesson/course";
import { LessonMenu } from "@/features/progress/LessonMenu";
import { SchemeMenu } from "@/features/theme/SchemeMenu";
import { ThemeButton } from "@/features/theme/ThemeButton";

/** The top of a lesson or step, with room for more buttons. */
export function CourseHeader({ page, children }: { page: CoursePage; children?: ReactNode }) {
  return (
    <header className="flex flex-wrap items-center gap-2 border-b bg-card px-4 py-2.5">
      <Link to="/" aria-label="Home" className="rounded-sm p-1">
        <Logo />
      </Link>
      <LessonMenu key={page.path} current={page.path} />
      <PageHeading title={page.title} className="min-w-0 flex-1 text-lg leading-tight font-semibold max-sm:order-last max-sm:basis-full max-sm:px-1 lg:truncate">
        {page.heading}
      </PageHeading>
      <SchemeMenu />
      <ThemeButton />
      {children}
    </header>
  );
}
