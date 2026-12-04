import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

const backendOrigin = "http://127.0.0.1:8080";

// biome-ignore lint/style/noDefaultExport: Vite は設定ファイルの default export を読む。
export default defineConfig({
  base: "/console/",
  // publicDir のファイルはハッシュなしで dist/ にコピーされ、assets/ の長期キャッシュ（immutable）に載ってしまう。
  // 静的ファイルはコードから import し、ハッシュ付きの名前で assets/ に出力させる。
  publicDir: false,
  plugins: [react()],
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
    // Testing Library は、全体の afterEach があるときに各テストの後の cleanup を自分で登録する。
    // テストのファイルは vitest から明示的に import し、全体の関数には頼らない（noTestGlobals）。
    globals: true,
    include: ["src/**/*.test.ts", "src/**/*.test.tsx"],
  },
});
