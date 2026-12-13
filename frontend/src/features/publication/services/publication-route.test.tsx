// biome-ignore-all lint/security/noSecrets: fixed mock responses and Japanese labels are not credentials.
import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "../../../testing/mockApi.ts";
import { pendingOperation } from "../../../testing/operationFixture.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const accepted = 202;
const unprocessable = 422;
const borrowerPath = "/borrowers/{borrowerId}";
const ownerApi = `${mockApiOrigin}/api/v1/borrowers/alice`;
const endpointApi = `${mockApiOrigin}/api/v1/endpoints`;
const pagePath = "/console/borrower/publications";
const maxTestWaitMs = 6000;
const lifecycleTimeoutMs = 15_000;
const allowance = {
  cpuCores: 1,
  instanceCount: 1,
  memoryMiB: 512,
  publicNameCount: 1,
  storageGiB: 8,
};
const date = "2026-12-25T00:00:00Z";
const borrower = { id: "alice", kind: "user" } as const;
const endpoint: components["schemas"]["Endpoint"] = {
  dns: "ready",
  id: "endpoint-test",
  instanceId: "vm-test",
  observedAt: date,
  port: 8080,
  publicName: "demo",
  route: "ready",
  tls: "ready",
};
const instance: components["schemas"]["Instance"] = {
  borrower,
  createdAt: date,
  desiredState: "running",
  id: endpoint.instanceId,
  keyLookupEnabled: true,
  lendingId: "lending-test",
  lifecycle: "ready",
  name: "VM sample",
  observedAt: date,
  observedState: "running",
  sizeId: "small",
  templateId: "template-sample",
};
const expectedInput: components["schemas"]["CreateEndpointRequest"] = {
  instanceId: endpoint.instanceId,
  port: endpoint.port,
  publicName: endpoint.publicName,
};
const baseReads = (status: "active" | "paused" = "active"): readonly HttpHandler[] => [
  mockMe(),
  mockApiJson("get", `${borrowerPath}/lending`, ok, {
    body: {
      borrower,
      expiresAt: date,
      id: "lending-test",
      limits: allowance,
      status,
      usage: allowance,
    },
  }),
  mockApiJson("get", `${borrowerPath}/instances`, ok, { body: { items: [instance] } }),
];

const operation = (
  kind: "create_endpoint" | "delete_endpoint",
  status: "pending" | "succeeded",
): components["schemas"]["Operation"] => ({
  ...pendingOperation,
  borrower,
  kind,
  status,
  steps: [{ name: "create_dns_record", status: "succeeded" }],
  target: { id: endpoint.id, type: "endpoint" },
});

interface LifecycleState {
  readonly submitted: unknown[];
  readonly keys: string[];
  state: "empty" | "registered" | "held";
}

const endpoints = (state: LifecycleState): readonly components["schemas"]["Endpoint"][] => {
  if (state.state === "registered") {
    return [endpoint];
  }
  return [];
};

const publicNames = (state: LifecycleState): readonly components["schemas"]["PublicName"][] => {
  if (state.state === "held") {
    return [{ name: endpoint.publicName, status: "held" }];
  }
  return [];
};
const lifecycle = (state: LifecycleState): readonly HttpHandler[] => [
  ...baseReads(),
  http.get(`${ownerApi}/endpoints`, () => HttpResponse.json({ items: endpoints(state) })),
  http.get(`${ownerApi}/public-names`, () => HttpResponse.json({ items: publicNames(state) })),
  http.post(`${ownerApi}/endpoints`, async ({ request }) => {
    state.submitted.push(await request.json());
    state.keys.push(request.headers.get("Idempotency-Key") ?? "");
    state.state = "registered";
    return HttpResponse.json(operation("create_endpoint", "pending"), { status: accepted });
  }),
  http.delete(`${endpointApi}/${endpoint.id}`, ({ request }) => {
    state.keys.push(request.headers.get("Idempotency-Key") ?? "");
    state.state = "held";
    return HttpResponse.json(operation("delete_endpoint", "succeeded"), { status: accepted });
  }),
  mockApiJson("get", "/operations/{operationId}", ok, {
    body: operation("create_endpoint", "succeeded"),
  }),
  mockApiJson("get", "/endpoints/{endpointId}", ok, { body: endpoint }),
];

const register = async (): Promise<void> => {
  await screen.findByText("公開サービスはありません。", {}, { timeout: maxTestWaitMs });
  fireEvent.change(screen.getByLabelText("公開名"), { target: { value: endpoint.publicName } });
  fireEvent.change(screen.getByLabelText("対象 VM"), { target: { value: instance.id } });
  fireEvent.change(screen.getByLabelText("ポート"), { target: { value: String(endpoint.port) } });
  fireEvent.click(screen.getByRole("button", { name: "公開を登録" }));
};

const verifyLifecycle = async (): Promise<void> => {
  renderConsole(pagePath);
  await register();
  await screen.findByText("公開サービスが利用可能になりました。", {}, { timeout: maxTestWaitMs });
  fireEvent.click(await screen.findByRole("button", { name: "demo を解除" }));
  await screen.findByText("公開を解除しました。");
  fireEvent.click(await screen.findByRole("button", { name: "元に戻す" }));
  await screen.findByText("公開サービスが利用可能になりました。", {}, { timeout: maxTestWaitMs });
};

describe("公開画面", () => {
  it(
    "登録・進捗照会・解除・保留確認・再登録を行う",
    async () => {
      const state: LifecycleState = { keys: [], state: "empty", submitted: [] };
      const server = listenConsole(...lifecycle(state));
      try {
        await verifyLifecycle();
        expect(state.submitted).toStrictEqual([expectedInput, expectedInput]);
        expect(state.keys).not.toContain("");
        expect(new Set(state.keys).size).toBe(state.keys.length);
      } finally {
        server.close();
      }
    },
    lifecycleTimeoutMs,
  );

  it("公開名の入力欄に API のエラーを表示する", async () => {
    const server = listenConsole(
      ...baseReads(),
      mockApiJson("get", `${borrowerPath}/endpoints`, ok, { body: { items: [] } }),
      mockApiJson("get", `${borrowerPath}/public-names`, ok, { body: { items: [] } }),
      mockApiJson("post", `${borrowerPath}/endpoints`, unprocessable, {
        body: {
          code: "publication.invalid_name",
          errors: [{ code: "publication.invalid_name", field: "publicName" }],
          status: unprocessable,
          title: "Invalid",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(pagePath);
      await register();
      await screen.findByText("公開名の形式を確認してください。");
      expect(screen.getByLabelText("公開名").getAttribute("aria-invalid")).toBe("true");
    } finally {
      server.close();
    }
  });

  it("一時停止中は登録と解除を無効にする", async () => {
    const server = listenConsole(
      ...baseReads("paused"),
      mockApiJson("get", `${borrowerPath}/endpoints`, ok, { body: { items: [endpoint] } }),
      mockApiJson("get", `${borrowerPath}/public-names`, ok, { body: { items: [] } }),
    );
    try {
      renderConsole(pagePath);
      const remove = await screen.findByRole("button", { name: "demo を解除" });
      expect(remove.hasAttribute("disabled")).toBe(true);
      expect(screen.getByRole("button", { name: "公開を登録" }).hasAttribute("disabled")).toBe(
        true,
      );
    } finally {
      server.close();
    }
  });
});

const staleStatus = 404;
const unauthorizedStatus = 401;
const forbiddenStatus = 403;
const existingEndpoint = (): HttpHandler =>
  mockApiJson("get", `${borrowerPath}/endpoints`, ok, { body: { items: [endpoint] } });
const noHeldNames = (): HttpHandler =>
  mockApiJson("get", `${borrowerPath}/public-names`, ok, { body: { items: [] } });
const clickRemove = async (): Promise<void> => {
  renderConsole(pagePath);
  fireEvent.click(await screen.findByRole("button", { name: "demo を解除" }));
};
const staleRemoval = (): readonly HttpHandler[] => {
  let hasDisappeared = false;
  return [
    http.get(`${ownerApi}/endpoints`, () => {
      if (hasDisappeared) {
        return HttpResponse.json({ items: [] });
      }
      return HttpResponse.json({ items: [endpoint] });
    }),
    http.delete(`${endpointApi}/${endpoint.id}`, () => {
      hasDisappeared = true;
      return HttpResponse.json(
        {
          code: "endpoint.not_found",
          status: staleStatus,
          title: "Not found",
          type: "about:blank",
        },
        { status: staleStatus },
      );
    }),
  ];
};

describe("公開操作のエラー", () => {
  it("解除 404 では移動せず一覧を再取得する", async () => {
    const server = listenConsole(...baseReads(), ...staleRemoval(), noHeldNames());
    try {
      await clickRemove();
      expect((await screen.findByRole("alert")).textContent).toContain("対象が見つかりません");
      expect(await screen.findByText("公開サービスはありません。")).toBeDefined();
      expect(screen.getByRole("heading", { level: 1, name: "Web で公開" })).toBeDefined();
      expect(screen.queryByRole("button", { name: "元に戻す" })).toBeNull();
    } finally {
      server.close();
    }
  });

  it("解除 403 では画面内に失敗を表示する", async () => {
    const server = listenConsole(
      ...baseReads(),
      existingEndpoint(),
      noHeldNames(),
      mockApiJson("delete", "/endpoints/{endpointId}", forbiddenStatus, {
        body: {
          code: "auth.owner_required",
          status: forbiddenStatus,
          title: "Forbidden",
          type: "about:blank",
        },
      }),
    );
    try {
      await clickRemove();
      expect((await screen.findByRole("alert")).textContent).toContain("権限がありません");
      expect(screen.getByRole("heading", { level: 1, name: "Web で公開" })).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("解除 401 では標準のログイン案内に移動する", async () => {
    const server = listenConsole(
      ...baseReads(),
      existingEndpoint(),
      noHeldNames(),
      mockApiJson("delete", "/endpoints/{endpointId}", unauthorizedStatus, {
        body: {
          code: "auth.unauthenticated",
          status: unauthorizedStatus,
          title: "Unauthorized",
          type: "about:blank",
        },
      }),
    );
    try {
      await clickRemove();
      expect(await screen.findByRole("heading", { name: "ログインが必要です" })).toBeDefined();
    } finally {
      server.close();
    }
  });
});
