import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { schemes } from "@/features/theme/useScheme";

type Palette = Record<string, string>;

/** The colors of each block in palettes.css, by its first selector. */
const blocks = new Map(
  [...readFileSync("src/palettes.css", "utf8").replace(/\/\*[^]*?\*\//g, "").matchAll(/([^{}]+)\{([^}]*)\}/g)].map(([, selectors = "", body = ""]): [string, Palette] => [
    selectors.split(",")[0]?.trim() ?? "",
    Object.fromEntries([...body.matchAll(/--([\w-]+): ([^;]+);/g)].map(([, name = "", value = ""]) => [name, value])),
  ]),
);

function palette(scheme: string, theme: "light" | "dark"): Palette {
  const selector = scheme === "default" ? { light: ":root", dark: '[data-theme="dark"]' }[theme] : `${theme === "dark" ? '[data-theme="dark"]' : ""}[data-scheme="${scheme}"]`;
  return blocks.get(selector) ?? {};
}

/** The contrast of two colors, as WCAG defines it. */
function contrast(a: string, b: string): number {
  const light = (color: string) => {
    const [r = 0, g = 0, b = 0] = [1, 3, 5].map((i) => {
      const part = parseInt(color.slice(i, i + 2), 16) / 255;
      return part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  };
  const [dark = 0, bright = 0] = [light(a), light(b)].sort((x, y) => x - y);
  return (bright + 0.05) / (dark + 0.05);
}

/** Marked lines of code have a background with a little of the color of the language. */
function tinted(background: string, color: string): string {
  const part = (i: number) => Math.round(parseInt(background.slice(i, i + 2), 16) * 0.9 + parseInt(color.slice(i, i + 2), 16) * 0.1);
  return `#${[1, 3, 5].map((i) => part(i).toString(16).padStart(2, "0")).join("")}`;
}

const code = ["keyword", "string", "number", "comment", "type", "function"].map((name) => `code-${name}`);
const readable: [text: string[], backgrounds: string[]][] = [
  [["foreground", "muted-foreground"], ["background", "card", "popover", "muted", "accent", "editor"]],
  [["java", "go", "primary", "destructive"], ["background", "card"]],
  [["foreground", ...code], ["editor", "editor-active", "background"]],
  [["primary-foreground"], ["primary", "java", "go"]],
];

describe.each(Object.keys(schemes))("the scheme %s", (scheme) => {
  it.each(["light", "dark"] as const)("has all colors, and readable ones, in %s", (theme) => {
    const colors = palette(scheme, theme);
    const names = Object.keys(palette("default", "light")).filter((name) => name !== "radius");
    expect(Object.keys(colors).filter((name) => name !== "radius").sort()).toEqual(names.sort());
    const color = (name: string) => (colors[name] === "var(--foreground)" ? colors.foreground : colors[name]) ?? "";
    for (const [texts, backgrounds] of readable) {
      for (const text of texts) {
        for (const background of backgrounds) {
          expect(contrast(color(text), color(background)), `${text} on ${background}`).toBeGreaterThanOrEqual(4.5);
        }
      }
    }
    for (const text of code) {
      for (const background of ["editor", "background"]) {
        for (const language of ["java", "go"]) {
          expect(contrast(color(text), tinted(color(background), color(language))), `${text} on ${background} with ${language}`).toBeGreaterThanOrEqual(4.5);
        }
      }
    }
  });
});
