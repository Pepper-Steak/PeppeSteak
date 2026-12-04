import process from "node:process";
import { defineConfig } from "@playwright/test";

// biome-ignore lint/style/noProcessEnv: the runner supplies an isolated loopback URL for this test run.
const baseUrl: string | undefined = process.env.E2E_BASE_URL;

if (baseUrl === undefined) {
  throw new Error("E2E_BASE_URL must point to the temporary PeppeSteak process");
}

// biome-ignore lint/style/useNamingConvention: Playwright names this option `baseURL`.
const config = defineConfig({ testDir: "./tests", use: { baseURL: baseUrl }, workers: 1 });

// biome-ignore lint/style/noDefaultExport: Playwright discovers its configuration by default export.
export default config;
