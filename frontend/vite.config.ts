import react from "@vitejs/plugin-react";
import type { Plugin } from "vite";
import { defineConfig } from "vitest/config";
import { createManualMockPlugin } from "./manualMockPlugin.ts";

const backendOrigin = "http://127.0.0.1:8080";

const fontsourceCss = /\/@fontsource\/[^/]+\/[^/]+\.css$/u;
const woffFallback = /,\s*url\([^)]+\.woff\)\s*format\('woff'\)/gu;

/**
 * Fontsource の @font-face から woff の予備を外し、woff2 だけを出力する。
 * 対応ブラウザはすべて woff2 を読めるため、woff は使われないまま Backend のバイナリを約 8 MB 大きくする。
 */
const woff2Only = (): Plugin => ({
  name: "peppesteak:woff2-only",
  enforce: "pre",
  transform: (code: string, id: string): { code: string } | undefined => {
    if (!fontsourceCss.test(id)) {
      return undefined;
    }
    return { code: code.replaceAll(woffFallback, "") };
  },
});

// biome-ignore lint/style/noDefaultExport: Vite は設定ファイルの default export を読む。
export default defineConfig(({ mode }) => {
  const mockPlugins: Plugin[] = [];
  if (mode === "mock") {
    mockPlugins.push(createManualMockPlugin());
  }
  return {
    base: "/console/",
    // publicDir のファイルはハッシュなしで dist/ にコピーされ、assets/ の長期キャッシュ（immutable）に載ってしまう。
    // 静的ファイルはコードから import し、ハッシュ付きの名前で assets/ に出力させる。
    publicDir: false,
    plugins: [woff2Only(), ...mockPlugins, react()],
    server: {
      // Backend の /dev/ は IP ホストの直接ループバックだけを受けるため、localhost ではなく IP で待ち受ける。
      host: "127.0.0.1",
      proxy: {
        "/api": { target: backendOrigin, changeOrigin: false },
        // ^ で始まるキーは正規表現として扱われ、/dev/ 以下だけを転送する。
        "^/dev/": { target: backendOrigin, changeOrigin: false },
      },
    },
    build: {
      // Backend が go:embed で取り込むディレクトリ（outDir は frontend/ からの相対）。
      outDir: "../backend/internal/presentation/console/web/dist",
      // 消さない。outDir が frontend/ の外にあると、Vite は明示しない限り出力先を空にしない。
      // 古いビルドのファイルが残ると、そのまま Backend に埋め込まれて配信される。
      emptyOutDir: true,
    },
    test: {
      environment: "happy-dom",
      // biome-ignore lint/style/useNamingConvention: Vitest の happy-dom オプション名。
      environmentOptions: { happyDOM: { url: "http://localhost:3000" } },
      // Testing Library は、全体の afterEach があるときに各テストの後の cleanup を自分で登録する。
      // テストのファイルは vitest から明示的に import し、全体の関数には頼らない（noTestGlobals）。
      globals: true,
      include: ["src/**/*.test.ts", "src/**/*.test.tsx"],
      setupFiles: ["src/testing/setup.ts"],
      // findBy* と waitFor の待ち時間（src/testing/setup.ts の 5 秒）を何度か続けても、
      // Testing Library の失敗の出力が出る前にテストの制限時間で打ち切られないようにする。
      testTimeout: 15_000,
    },
  };
});
