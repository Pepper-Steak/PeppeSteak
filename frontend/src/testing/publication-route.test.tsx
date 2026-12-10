// biome-ignore-all lint/security/noSecrets: fixed mock responses and Japanese labels are not credentials.
import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../infrastructure/api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "./consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "./mockApi.ts";
import { pendingOperation } from "./operationFixture.ts";
import { renderConsole } from "./renderApiContainer.tsx";

const accepted = 202;
const unprocessable = 422;
const borrowerPath = "/borrowers/{borrowerId}";
const ownerApi = `${mockApiOrigin}/api/v1/borrowers/alice`;
const endpointApi = `${mockApiOrigin}/api/v1/endpoints`;
const pagePath = "/console/borrower/publications";
const maxTestWaitMs = 2800;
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
  await screen.findByText("公開サービスはありません。");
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

describe("publication route", () => {
  it("registers, polls, removes, and restores a confirmed held name", async () => {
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
  });

  it("shows the API field error on the name field", async () => {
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

  it("does not allow registration or removal while paused", async () => {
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
