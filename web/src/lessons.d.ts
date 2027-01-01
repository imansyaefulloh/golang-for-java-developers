declare module "virtual:lessons" {
  import type { LessonContent, LessonInfo } from "@/features/lesson/lessonTypes";
  export const lessons: (LessonInfo & { load: () => Promise<LessonContent> })[];
}

declare module "virtual:project" {
  import type { StepContent, StepInfo } from "@/features/project/projectFiles";
  export const steps: (StepInfo & { load: () => Promise<StepContent> })[];
}

declare module "virtual:web-app" {
  export { steps } from "virtual:project";
}

declare module "virtual:testing" {
  export { steps } from "virtual:project";
}
