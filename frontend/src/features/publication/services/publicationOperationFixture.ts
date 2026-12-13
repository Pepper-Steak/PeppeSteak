import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import type { components } from "../../../api/schema.gen.ts";
import { mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "../../../testing/mockApi.ts";
import { pendingOperation } from "../../../testing/operationFixture.ts";

const accepted = 202;
const borrowerPath = "/borrowers/{borrowerId}";
const ownerApi = `${mockApiOrigin}/api/v1/borrowers/alice`;
const endpointApi = `${mockApiOrigin}/api/v1/endpoints`;
const pagePath = "/console/borrower/publications";
const maxTestWaitMs = 6000;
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

export type { LifecycleState };
export {
  baseReads,
  borrowerPath,
  endpoint,
  endpointApi,
  expectedInput,
  lifecycle,
  maxTestWaitMs,
  ownerApi,
  pagePath,
  register,
};
