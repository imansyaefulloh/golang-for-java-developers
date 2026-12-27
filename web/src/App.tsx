import { lazy, Suspense } from "react";
import { Route, Routes } from "react-router";
import { ErrorBoundary } from "@/components/ErrorBoundary";
import { HomePage } from "@/pages/HomePage";
import { NotFoundPage } from "@/pages/NotFoundPage";

// The editor is large, so only lessons load it.
const LessonPage = lazy(() => import("@/pages/LessonPage"));

export function App() {
  return (
    <Routes>
      <Route path="/" element={<HomePage />} />
      <Route
        path="/lessons/:slug"
        element={
          <ErrorBoundary>
            <Suspense fallback={<p className="p-6 text-muted-foreground">Loading…</p>}>
              <LessonPage />
            </Suspense>
          </ErrorBoundary>
        }
      />
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  );
}
