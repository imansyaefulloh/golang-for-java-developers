import { configure } from "@testing-library/dom";
import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach, beforeEach } from "vitest";

beforeEach(() => localStorage.clear());
afterEach(cleanup);

// Missing in jsdom, and used by the code editor.
Range.prototype.getClientRects = () => [] as unknown as DOMRectList;
Range.prototype.getBoundingClientRect = () => new DOMRect();

// The first test of a file also loads the editor, which can take over a second on a busy computer.
configure({ asyncUtilTimeout: 5000 });
