import type { components } from "../infrastructure/api/schema.gen.ts";

export const pendingOperation: components["schemas"]["Operation"] = {
  borrower: { id: "user-1", kind: "user" },
  createdAt: "2026-11-30T00:00:00Z",
  // biome-ignore lint/nursery/noNull: OpenAPI では未失敗の応答の failure は null。
  failure: null,
  id: "operation-1",
  kind: "start_instance",
  lendingId: "lending-1",
  requestedBy: "user-1",
  status: "pending",
  steps: [{ name: "power_on", status: "pending" }],
  target: { id: "vm-1", type: "instance" },
  updatedAt: "2026-11-30T00:00:00Z",
};
