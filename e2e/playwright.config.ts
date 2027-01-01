import { defineConfig, devices } from "@playwright/test";

// This test restarts the server, so no other test may run at the same time.
const mainPath = "**/main-path.spec.ts";

export default defineConfig({
  testDir: "tests",
  // A test.only that someone forgot would hide all other tests.
  forbidOnly: process.env.CI !== undefined,
  reporter: "list",
  projects: [
    { name: "details", testIgnore: mainPath },
    // It starts when all other tests have passed.
    { name: "main-path", testMatch: mainPath, dependencies: ["details"] },
  ],
  use: {
    ...devices["Desktop Chrome"],
    // The address that compose.yaml publishes.
    baseURL: "http://127.0.0.1:8080",
    locale: "en-US",
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
  },
});
