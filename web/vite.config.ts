import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";
import { lessonsPlugin } from "./lessonsPlugin.ts";
import { projectPlugin } from "./projectPlugin.ts";
import { testingSections } from "./src/features/testing/sections.ts";
import { webAppSections } from "./src/features/webApp/sections.ts";

const path = (relative: string) => fileURLToPath(new URL(relative, import.meta.url));

export default defineConfig({
  plugins: [
    lessonsPlugin(path("../content/lessons")),
    projectPlugin("project", path("../content/project"), path("../projects"), { app: "url-shortener", java: "url-shortener-spring" }),
    projectPlugin("web-app", path("../content/web-app"), path("../projects"), { java: "pigura-spring", sections: webAppSections.map(({ id }) => id) }),
    projectPlugin("testing", path("../content/testing"), path("../projects"), { java: "resi-java", sections: testingSections.map(({ id }) => id), hunts: "resi-workshop" }),
    react(),
    tailwindcss(),
  ],
  resolve: {
    alias: { "@": path("./src") },
  },
  server: {
    proxy: { "/api": process.env.API_URL ?? "http://127.0.0.1:3301" },
  },
  test: {
    environment: "jsdom",
    setupFiles: "./src/test/setup.ts",
    include: ["src/**/*.test.{ts,tsx}"],
    // Longer than a query may wait (see setup.ts), so that the query explains what is missing.
    testTimeout: 15_000,
  },
});
