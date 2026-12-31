import { steps as projectSteps } from "virtual:project";
import { steps as webAppSteps } from "virtual:web-app";
import type { StepContent, StepInfo } from "./projectFiles";

/** The guided projects. The names are the start of their addresses. */
export const projects = { project: projectSteps, "web-app": webAppSteps } satisfies Record<string, readonly StepInfo[]>;

export type ProjectName = keyof typeof projects;

const loading = new Map<string, Promise<StepContent>>();

/** Loads a step's text and code, once. A failure lasts until the page is reloaded. */
export function loadStep(project: ProjectName, slug: string): Promise<StepContent> {
  const key = `${project}/${slug}`;
  const known = loading.get(key);
  if (known) return known;
  const step = projects[project].find((s) => s.slug === slug);
  const content = step ? step.load() : Promise.reject(new Error(`There is no step "${key}"`));
  loading.set(key, content);
  return content;
}
