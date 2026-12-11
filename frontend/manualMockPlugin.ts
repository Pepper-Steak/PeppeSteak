import type { ServerResponse } from "node:http";
import type { Connect, Plugin, ViteDevServer } from "vite";
import type { Json, Overrides } from "../e2e/visual/openapi-mock.ts";

type SchemaSample = typeof import("../e2e/visual/openapi-mock.ts").sample;
type MockResponseFor = typeof import("../e2e/visual/openapi-mock-response.ts").mockResponseFor;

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

const respondToApi = (
  request: Connect.IncomingMessage,
  response: ServerResponse,
  sample: SchemaSample,
  mockResponseFor: MockResponseFor,
): void => {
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

const mockMiddleware =
  (sample: SchemaSample, mockResponseFor: MockResponseFor): Connect.NextHandleFunction =>
  (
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
    respondToApi(request, response, sample, mockResponseFor);
  };

export const createManualMockPlugin = (): Plugin => ({
  name: "peppesteak:manual-api-mock",
  configureServer: async (server: ViteDevServer): Promise<void> => {
    const [{ sample }, { mockResponseFor }] = await Promise.all([
      import("../e2e/visual/openapi-mock.ts"),
      import("../e2e/visual/openapi-mock-response.ts"),
    ]);
    server.middlewares.use(mockMiddleware(sample, mockResponseFor));
  },
});
