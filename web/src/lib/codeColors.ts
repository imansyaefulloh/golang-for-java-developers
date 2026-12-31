import { classHighlighter, tagHighlighter, tags } from "@lezer/highlight";

/** The classes for code, whose colors are in index.css. The usual ones don't tell functions from variables. */
export const codeColors = [classHighlighter, tagHighlighter([{ tag: tags.function(tags.variableName), class: "tok-function" }])];
