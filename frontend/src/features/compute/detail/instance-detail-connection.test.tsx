import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it, vi } from "vitest";
import { connectionOptions } from "../../../api/compute.ts";
import type { components } from "../../../api/schema.gen.ts";
import { activeRefetchIntervalMs } from "../../../lib/refetchWhile.ts";
import {
  listenConsole,
  mockMe,
  ok,
  personal,
  personalLending,
} from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

type Connection = components["schemas"]["Connection"];
type TestServer = ReturnType<typeof listenConsole>;
const instance: components["schemas"]["Instance"] = {
  borrower: { id: personal.id, kind: personal.kind },
  createdAt: "2026-12-01T00:00:00Z",
  desiredState: "running",
  id: "fixture-vm",
  keyLookupEnabled: true,
  lendingId: personalLending.id,
  lifecycle: "ready",
  name: "演習用 VM",
  observedAt: "2026-12-01T00:00:00Z",
  observedState: "running",
  sizeId: "small",
  templateId: "linux",
};
const vmPath = `/console/borrower/vms/${instance.id}`;
const connectionRoute = "/instances/{instanceId}/connection";
const ready: Connection = {
  bastionHost: "bastion.example.test",
  bastionHostKeyFingerprint: "SHA256:fixture-bastion",
  bastionPort: 2222,
  bastionUser: "borrower",
  instanceAddress: "192.0.2.1",
  instanceHostKeyFingerprint: "SHA256:fixture-vm",
  instanceUser: "vm-user",
  status: "ready",
};
const unknown: Connection = {
  ...ready,
  // biome-ignore lint/nursery/noNull: OpenAPI の未受信状態は null を要求する。
  instanceHostKeyFingerprint: null,
  status: "host_key_unknown",
};
const preparing: Connection = { ...unknown, status: "preparing" };
const warning = "VM のホスト鍵を確認できません。接続可否は未決のため、接続を開始しないでください。";
const loading = "接続準備中です。接続案内が整うまでお待ちください。";
const unavailable = 503;

const mockConnection = (body: Connection): HttpHandler =>
  mockApiJson("get", connectionRoute, ok, { body });

const mountDetailApi = (connection: HttpHandler): TestServer =>
  listenConsole(
    mockMe(),
    mockApiJson("get", "/instances/{instanceId}", ok, { body: instance }),
    mockApiJson("get", "/borrowers/{borrowerId}/lending", ok, { body: personalLending }),
    mockApiJson("get", "/borrowers/{borrowerId}/endpoints", ok, { body: { items: [] } }),
    connection,
  );

const openPreparing = async (): Promise<HTMLElement | undefined> => {
  const { queryClient } = renderConsole(vmPath);
  const { queryKey } = connectionOptions(personal, instance.id);
  await waitFor(() =>
    expect(queryClient.getQueryData(queryKey)).toMatchObject({ status: "preparing" }),
  );
  return (await screen.findAllByText(loading))[0];
};

const refreshConnection = async (server: TestServer): Promise<HTMLElement | undefined> => {
  server.use(mockConnection(unknown));
  await act(async () => {
    await vi.advanceTimersByTimeAsync(activeRefetchIntervalMs);
  });
  return (await screen.findAllByText(warning))[0];
};

const retryConnection = async (server: TestServer): Promise<HTMLElement | undefined> => {
  server.use(mockConnection(ready));
  await userEvent.setup().click(screen.getByRole("button", { name: "再試行" }));
  return screen.findByText("接続できます");
};

describe("借り手のVM詳細画面と接続案内API", () => {
  it("準備中は接続を案内せず、自動再取得でホスト鍵不明の警告に切り替える", async () => {
    vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
    const server = mountDetailApi(mockConnection(preparing));
    try {
      expect(await openPreparing()).toBeDefined();
      expect(screen.queryByRole("heading", { name: "SSH 設定例" })).toBeNull();
      expect(await refreshConnection(server)).toBeDefined();
      expect(screen.queryByRole("heading", { name: "SSH 設定例" })).toBeNull();
    } finally {
      server.close();
      vi.useRealTimers();
    }
  });

  it("接続案内の取得失敗から再試行し、取得できたら案内を表示する", async () => {
    const server = mountDetailApi(
      mockApiJson("get", connectionRoute, unavailable, {
        body: {
          code: "test.unavailable",
          status: unavailable,
          title: "Unavailable",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(vmPath);
      expect(await screen.findByText("接続案内を取得できませんでした。")).toBeDefined();
      expect(await retryConnection(server)).toBeDefined();
      expect(screen.getByText("VM の fingerprint: SHA256:fixture-vm")).toBeDefined();
      expect(screen.getByRole("heading", { name: "SSH 設定例" })).toBeDefined();
    } finally {
      server.close();
    }
  });
});
