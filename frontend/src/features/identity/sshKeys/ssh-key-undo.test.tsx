// biome-ignore-all lint/security/noSecrets: 合成の API 応答とテスト用の公開鍵文字列を使う。
import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe } from "../../../testing/consoleFixtures.ts";
import { mockApiOrigin } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const created = 201;
const noContent = 204;
const sshKeysUrl = `${mockApiOrigin}/api/v1/ssh-keys`;
const nextStepBody = "次は VM を作成してください。登録した鍵で、作った VM に接続できます。";
const key: components["schemas"]["SSHKey"] = {
  createdAt: "2026-12-01T00:00:00Z",
  fingerprint: "SHA256:example-fingerprint",
  id: "ssh-key-1",
  name: "desktop",
};

interface ApiState {
  storedKey: typeof key | undefined;
  deletedKeyId: string | undefined;
}

const itemsFor = (storedKey: ApiState["storedKey"]): readonly (typeof key)[] => {
  if (storedKey === undefined) {
    return [];
  }
  return [storedKey];
};

const handlersFor = (state: ApiState): readonly HttpHandler[] => [
  http.get(sshKeysUrl, () => HttpResponse.json({ items: itemsFor(state.storedKey) })),
  http.post(sshKeysUrl, () => {
    state.storedKey = key;
    return HttpResponse.json(key, { status: created });
  }),
  http.delete<{ sshKeyId: string }>(`${sshKeysUrl}/:sshKeyId`, ({ params }) => {
    state.deletedKeyId = params.sshKeyId;
    state.storedKey = undefined;
    return new HttpResponse(undefined, { status: noContent });
  }),
];

const withServer = async (action: (state: ApiState) => Promise<void>): Promise<void> => {
  const state: ApiState = { deletedKeyId: undefined, storedKey: undefined };
  const server = listenConsole(mockMe(), ...handlersFor(state));
  try {
    await action(state);
  } finally {
    server.close();
  }
};

const registerKey = async (): Promise<void> => {
  renderConsole("/console/borrower/keys");
  await screen.findByRole("heading", { level: 1 });
  fireEvent.change(screen.getByLabelText("名前"), { target: { value: "desktop" } });
  fireEvent.change(screen.getByLabelText("公開鍵"), {
    target: { value: "ssh-ed25519 AAAA test-key" },
  });
  fireEvent.click(screen.getByRole("button", { name: "鍵を登録" }));
  await screen.findByText("SHA256:example-fingerprint");
};

const undoRegistration = async (): Promise<void> => {
  fireEvent.click(screen.getByRole("button", { name: "元に戻す" }));
  await screen.findByText("登録を取り消しました");
};

describe("接続の鍵の登録取り消し", () => {
  it("元に戻すと削除 API を呼び、取り消し完了を表示する", async () => {
    await withServer(async (state) => {
      await registerKey();
      await undoRegistration();
      expect(screen.queryByText(nextStepBody)).toBeNull();
      expect(state.deletedKeyId).toBe(key.id);
    });
  });
});
