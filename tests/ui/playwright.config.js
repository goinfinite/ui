import { defineConfig } from "@playwright/test";

const demoUrl = process.env.DEMO_URL || "http://localhost:8377";

// Lightpanda stacks the DOM without full layout, so the demo sits at large
// document coordinates. Playwright refuses to click an element outside the
// viewport. A tall, wide viewport keeps demo columns and wide tables reachable,
// while staying narrow enough for Lightpanda's wrapped flex rows to lay out.
const lightpandaClickableViewport = { width: 1520, height: 10_000_000 };

const realEngineDiagnostics = {
  screenshot: "only-on-failure",
  trace: "retain-on-failure",
};

export default defineConfig({
  testDir: "./specs",
  fullyParallel: true,
  workers: 3,
  reporter: [["list"]],
  use: {
    baseURL: demoUrl,
  },
  projects: [
    {
      name: "lightpanda",
      grepInvert: /@browser/,
      use: {
        viewport: lightpandaClickableViewport,
        screenshot: "off",
        trace: "off",
      },
    },
    {
      name: "chromium",
      use: { browserName: "chromium", ...realEngineDiagnostics },
    },
    {
      name: "firefox",
      use: { browserName: "firefox", ...realEngineDiagnostics },
    },
    {
      name: "webkit",
      use: { browserName: "webkit", ...realEngineDiagnostics },
    },
  ],
});
