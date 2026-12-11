import type { ServerResponse } from "node:http";
import react from "@vitejs/plugin-react";
import type { Connect, Plugin, ViteDevServer } from "vite";
import { defineConfig } from "vitest/config";
import { type Json, type Overrides, sample } from "../e2e/visual/openapi-mock.ts";
import { mockResponseFor } from "../e2e/visual/openapi-mock-response.ts";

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

const badRequestStatus = 400;
const noContentStatus = 204;

const mockMe = (role: "borrower" | "owner"): Json => {
  const borrowers: Json[] = [];
  if (role === "borrower") {
    borrowers.push({
      displayName: "田中 太郎",
      id: "user-1",
      kind: "user",
      organizationAdmin: false,
    });
  }
  return {
    borrowers,
    canCreateOrganization: true,
    displayName: "田中 太郎",
    id: "user-1",
    role,
  };
};

const didHandleRoleSelection = (
  url: URL,
  request: Connect.IncomingMessage,
  response: ServerResponse,
): boolean => {
  if (url.pathname !== "/__mock/role" || request.method !== "POST") {
    return false;
  }
  const role = url.searchParams.get("role");
  if (role !== "borrower" && role !== "owner") {
    response.writeHead(badRequestStatus);
    response.end();
    return true;
  }
  response.writeHead(noContentStatus, {
    "set-cookie": `peppesteak_mock_role=${role}; Path=/; SameSite=Lax`,
  });
  response.end();
  return true;
};

const roleFromCookie = (cookie: string | undefined): "borrower" | "owner" => {
  if (cookie?.split(";").some((item) => item.trim() === "peppesteak_mock_role=owner")) {
    return "owner";
  }
  return "borrower";
};

const respondToApi = (request: Connect.IncomingMessage, response: ServerResponse): void => {
  const url = new URL(request.url ?? "/", "http://127.0.0.1");
  const role = roleFromCookie(request.headers.cookie);
  const operation = {
    ...sample("Operation"),
    borrower: { kind: "user", id: "user-1" },
    // biome-ignore lint/nursery/noNull: OpenAPI の nullable failure は成功 Operation で null にする。
    failure: null,
    lendingId: "lending-1",
    requestedBy: "user-1",
    status: "succeeded",
    target: { type: "instance", id: "instance-1" },
    steps: [{ name: "clone_template", status: "succeeded" }],
  };
  const path = url.pathname.slice("/api/v1".length);
  const operationId = decodeURIComponent(path.split("/").at(-1) ?? "sample");
  const overrides: Overrides = {
    adminListOperations: { body: { items: [operation] } },
    getMe: { body: mockMe(role) },
    getOperation: { body: { ...operation, id: operationId } },
    listOperations: { body: { items: [operation] } },
  };
  const result = mockResponseFor(request.method ?? "GET", path, overrides);
  response.writeHead(result.status, {
    "content-type": result.contentType,
    ...result.headers,
  });
  response.end(result.body);
};

const mockMiddleware = (
  request: Connect.IncomingMessage,
  response: ServerResponse,
  next: Connect.NextFunction,
): void => {
  const url = new URL(request.url ?? "/", "http://127.0.0.1");
  if (didHandleRoleSelection(url, request, response)) {
    return;
  }
  if (!url.pathname.startsWith("/api/v1/")) {
    next();
    return;
  }
  respondToApi(request, response);
};

const manualMock = (): Plugin => ({
  name: "peppesteak:manual-api-mock",
  configureServer: (server: ViteDevServer): void => {
    server.middlewares.use(mockMiddleware);
  },
});

// biome-ignore lint/style/noDefaultExport: Vite は設定ファイルの default export を読む。
export default defineConfig(({ mode }) => {
  const mockPlugins: Plugin[] = [];
  if (mode === "mock") {
    mockPlugins.push(manualMock());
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
      // Testing Library は、全体の afterEach があるときに各テストの後の cleanup を自分で登録する。
      // テストのファイルは vitest から明示的に import し、全体の関数には頼らない（noTestGlobals）。
      globals: true,
      include: ["src/**/*.test.ts", "src/**/*.test.tsx"],
    },
  };
});
