import { tmpdir } from "node:os";
import { join } from "node:path";
import { defineConfig, devices } from "@playwright/test";

/**
 * Uses Pigura, the finished app of "Build a web app", in a browser. It needs a
 * database and a test mailbox: the ones from projects/pigura/compose.yaml, or
 * others in DATABASE_URL, SMTP_SERVER, EMAIL_FROM and TEST_MAILPIT_URL.
 */
export default defineConfig({
  testDir: "e2e-pigura",
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? "github" : "list",
  use: { baseURL: "http://localhost:4000", trace: "retain-on-failure" },
  webServer: [
    {
      command: "go run .",
      cwd: "../projects/pigura",
      env: { PHOTOS_DIR: join(tmpdir(), `pigura-e2e-photos-${Date.now()}`), PRACTICE_PROVIDER: "http://localhost:4001" },
      url: "http://localhost:4000/health",
      timeout: 120_000,
    },
    { command: "go run ./cmd/provider", cwd: "../projects/pigura", port: 4001, timeout: 120_000 },
  ],
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"] } },
    { name: "phone", use: { ...devices["Pixel 7"], viewport: { width: 320, height: 640 } } },
  ],
});
