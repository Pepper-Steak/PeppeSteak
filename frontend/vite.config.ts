import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

const backendOrigin = "http://127.0.0.1:8080";

// biome-ignore lint/style/noDefaultExport: Vite は設定ファイルの default export を読む。
export default defineConfig({
  base: "/console/",
  plugins: [react()],
  server: {
    proxy: {
      "/api": { target: backendOrigin, changeOrigin: false },
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
  test: {
    environment: "happy-dom",
    // Testing Library は、全体の afterEach があるときに各テストの後の cleanup を自分で登録する。
    // テストのファイルは vitest から明示的に import し、全体の関数には頼らない（noTestGlobals）。
    globals: true,
    include: ["src/**/*.test.ts", "src/**/*.test.tsx"],
  },
});
