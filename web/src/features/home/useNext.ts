import type { CoursePage } from "@/features/lesson/course";
import { useProgress } from "@/features/progress/useProgress";

/**
 * Where to go on: the page opened last. If it is done, the first page after it that isn't, and then any other.
 * Without a page, everything is done, and the target is the start.
 */
export function useNext(pages: readonly CoursePage[]) {
  const { done, last } = useProgress();
  const isOpen = ({ id }: CoursePage) => !done.includes(id);
  const lastIndex = pages.findIndex(({ id }) => id === last);
  const page = pages.slice(Math.max(lastIndex, 0)).find(isOpen) ?? pages.find(isOpen);
  const isStarted = lastIndex >= 0 || !pages.every(isOpen);
  const target = page ?? pages[0];
  const verb = !page ? "Start again" : isStarted ? "Continue" : "Start";
  return { page, target, isStarted, label: target && `${verb} with ${target.label}` };
}
