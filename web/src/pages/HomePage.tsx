import { ArrowRight } from "lucide-react";
import { Link } from "react-router";
import { PageHeading } from "@/components/PageHeading";
import { Button } from "@/components/ui/button";
import { Comparison } from "@/features/home/Comparison";
import { CourseCards } from "@/features/home/CourseCards";
import { SiteFooter } from "@/features/home/SiteFooter";
import { SiteHeader } from "@/features/home/SiteHeader";
import { courses } from "@/features/home/courses";
import { useNext } from "@/features/home/useNext";
import { coursePages } from "@/features/lesson/course";

export function HomePage() {
  return (
    <div className="mx-auto max-w-6xl px-4 sm:px-8">
      <SiteHeader />
      <main>
        <div className="grid items-center gap-x-14 gap-y-10 pt-8 sm:pt-12 lg:grid-cols-[5fr_7fr]">
          <Welcome />
          <div className="min-w-0">
            <Comparison />
          </div>
        </div>
        <CourseCards />
      </main>
      <SiteFooter />
    </div>
  );
}

function Welcome() {
  const { target, isStarted, label } = useNext(coursePages);
  const course = courses.find(({ pages }) => pages.some((page) => page === target));
  return (
    <div>
      <PageHeading className="text-[2.75rem] leading-[1.05] font-extrabold tracking-[-0.035em] text-balance sm:text-6xl">
        Learn <span className="text-go">Go</span> from the <span className="text-java">Java</span> you know
      </PageHeading>
      <p className="mt-6 max-w-[42ch] text-lg leading-relaxed text-pretty text-muted-foreground">Every lesson solves one small task in both languages. Change either program, run it, and compare.</p>
      {target && (
        <>
          <Button asChild className="mt-8 h-12 px-6 text-base has-[>svg]:px-6">
            <Link to={target.path}>
              {label}
              <ArrowRight aria-hidden />
            </Link>
          </Button>
          <p className="mt-3 text-sm text-muted-foreground">{isStarted ? `${course?.name}: ${target.title}` : "Free, and no account needed."}</p>
        </>
      )}
    </div>
  );
}
