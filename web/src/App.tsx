import { lazy, Suspense, type ReactNode } from "react";
import { Route, Routes } from "react-router";
import { ErrorBoundary } from "@/components/ErrorBoundary";
import { courses } from "@/features/home/courses";
import { HomePage } from "@/pages/HomePage";
import { NotFoundPage } from "@/pages/NotFoundPage";
import { OverviewPage } from "@/pages/OverviewPage";

// The editor is large, so only lessons and steps load it.
const LessonPage = lazy(() => import("@/pages/LessonPage"));
const ProjectPage = lazy(() => import("@/pages/ProjectPage"));

export function App() {
  return (
    <Routes>
      <Route path="/" element={<HomePage />} />
      {courses.map((course) => (
        <Route key={course.path} path={course.path} element={<OverviewPage course={course} />} />
      ))}
      <Route
        path="/lessons/:slug"
        element={
          <Loading>
            <LessonPage />
          </Loading>
        }
      />
      <Route
        path="/project/:slug"
        element={
          <Loading>
            <ProjectPage project="project" />
          </Loading>
        }
      />
      <Route
        path="/web-app/:slug"
        element={
          <Loading>
            <ProjectPage project="web-app" />
          </Loading>
        }
      />
      <Route
        path="/testing/:slug"
        element={
          <Loading>
            <ProjectPage project="testing" />
          </Loading>
        }
      />
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  );
}

function Loading({ children }: { children: ReactNode }) {
  return (
    <ErrorBoundary>
      <Suspense fallback={<p className="p-6 text-muted-foreground">Loading…</p>}>{children}</Suspense>
    </ErrorBoundary>
  );
}
