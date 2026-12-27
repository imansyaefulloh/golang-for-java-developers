import js from "@eslint/js";
import { defineConfig, globalIgnores } from "eslint/config";
import reactHooks from "eslint-plugin-react-hooks";
import tseslint from "typescript-eslint";

export default defineConfig(
  globalIgnores(["dist", "playwright-report", "test-results"]),
  js.configs.recommended,
  tseslint.configs.strict, // "any" is an error here.
  reactHooks.configs.flat.recommended,
  {
    // A plain script that the browser runs before the app.
    files: ["public/*.js"],
    languageOptions: { globals: { document: "readonly", localStorage: "readonly", matchMedia: "readonly" } },
  },
);
