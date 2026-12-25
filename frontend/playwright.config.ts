import { defineConfig, devices } from "@playwright/test";

const SITE = "http://localhost:3000";
const API = "http://localhost:8080";

/** The real site against the real server. Only the phone account is missing. */
export default defineConfig({
  testDir: "e2e",
  timeout: 150_000,
  forbidOnly: Boolean(process.env.CI),
  use: {
    baseURL: SITE,
    ...devices["Desktop Chrome"],
    launchOptions: { executablePath: process.env.CHROMIUM_PATH || undefined, args: ["--enable-unsafe-swiftshader"] },
  },
  webServer: [
    {
      command: "go run ./cmd/server",
      cwd: "../backend",
      url: `${API}/healthz`,
      env: { WEBSITE_URL: SITE, PORT: "8080" },
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
    },
    { command: "node scripts/serve.mjs", url: SITE, reuseExistingServer: !process.env.CI },
  ],
});
