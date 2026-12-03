import { defineConfig, devices } from "@playwright/test";

// Drives the playground in Chromium. Locally and in CI it serves the built site
// (make site); with BASE_URL set it tests the deployed site instead, which is how
// the release smoke test checks the live playground. PW_CHROMIUM_PATH points at a
// preinstalled browser when there is one.
const live = process.env.BASE_URL;
const executablePath = process.env.PW_CHROMIUM_PATH || undefined;

export default defineConfig({
  testDir: "e2e",
  timeout: 60_000,
  retries: live ? 2 : 0,
  use: { baseURL: live ?? "http://127.0.0.1:8099" },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"], launchOptions: { executablePath } } },
    { name: "phone", use: { ...devices["Pixel 7"], launchOptions: { executablePath } } },
  ],
  webServer: live
    ? undefined
    : { command: "node e2e/serve.ts", url: "http://127.0.0.1:8099/playground", reuseExistingServer: false },
});
