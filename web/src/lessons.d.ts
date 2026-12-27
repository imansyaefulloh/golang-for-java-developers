declare module "virtual:lessons" {
  import type { LessonContent, LessonInfo } from "@/features/lesson/lessonTypes";
  export const lessons: (LessonInfo & { load: () => Promise<LessonContent> })[];
}
