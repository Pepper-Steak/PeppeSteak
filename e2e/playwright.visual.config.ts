import process from "node:process";
import { defineConfig } from "@playwright/test";

// biome-ignore lint/style/noProcessEnv: 実行入口が空きポートの静的配信を渡す。
const baseUrl: string | undefined = process.env.VISUAL_BASE_URL;

if (baseUrl === undefined) {
  throw new Error("VISUAL_BASE_URL must point to the built console preview");
}

// biome-ignore lint/style/useNamingConvention: Playwright names this option `baseURL`.
const use = { baseURL: baseUrl, trace: "retain-on-failure" } as const;

// 画面の見た目を撮るだけの設定。API はテストの中で契約から作った応答に差し替える。
const config = defineConfig({
  outputDir: "./visual-results/trace",
  testDir: "./visual",
  testMatch: "*.visual.ts",
  use,
  workers: 1,
});

// biome-ignore lint/style/noDefaultExport: Playwright discovers its configuration by default export.
export default config;
