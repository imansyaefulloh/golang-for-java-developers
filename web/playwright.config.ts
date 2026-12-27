import { defineConfig, devices } from "@playwright/test";

/**
 * Needs a running site. The default is the development setup, and
 * E2E_BASE_URL is the address of another one.
 */
export default defineConfig({
  testDir: "e2e",
  // All tests come from one address, and a visitor may have only two programs in line.
  workers: 1,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? [["github"], ["html", { open: "never" }]] : "list",
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://127.0.0.1:3300",
    trace: "retain-on-failure",
  },
  expect: { timeout: 30_000 }, // A run may wait in line first.
  timeout: 90_000,
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"], viewport: { width: 1440, height: 900 } } },
    { name: "phone", use: { ...devices["Pixel 7"], viewport: { width: 375, height: 812 } }, testIgnore: /keyboard|accessibility/ },
  ],
});
