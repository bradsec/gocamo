import { defineConfig } from "@playwright/test";

export default defineConfig({
  workers: 2,
  fullyParallel: true, // lets CI split the tests evenly
  timeout: 120000,
  expect: { timeout: 20000 }, // the slowest pattern takes over 5 seconds on CI machines
  reporter: "dot",
  use: { screenshot: "only-on-failure" },
  projects: [
    ...["chromium", "firefox", "webkit"].map(browserName => ({ name: browserName, use: { browserName } })),
    { name: "phone", use: { browserName: "chromium", viewport: { width: 320, height: 640 }, isMobile: true, hasTouch: true } },
  ],
});
