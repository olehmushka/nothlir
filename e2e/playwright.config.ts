import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "tests",
  // A test.only that someone forgot would hide all other tests.
  forbidOnly: process.env.CI !== undefined,
  reporter: "list",
  use: {
    ...devices["Desktop Chrome"],
    // The address that compose.yaml publishes.
    baseURL: "http://127.0.0.1:8080",
    locale: "en-US",
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
  },
});
