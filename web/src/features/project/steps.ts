import { steps } from "virtual:project";
import type { StepContent, StepInfo } from "./projectFiles";

export const allSteps: readonly StepInfo[] = steps;

export const findStep = (slug: string | undefined): StepInfo | undefined => steps.find((step) => step.slug === slug);

const loading = new Map<string, Promise<StepContent>>();

/** Loads a step's text and code, once. A failure lasts until the page is reloaded. */
export function loadStep(slug: string): Promise<StepContent> {
  const known = loading.get(slug);
  if (known) return known;
  const step = steps.find((s) => s.slug === slug);
  const content = step ? step.load() : Promise.reject(new Error(`There is no step "${slug}"`));
  loading.set(slug, content);
  return content;
}
