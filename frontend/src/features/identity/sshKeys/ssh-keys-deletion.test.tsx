// biome-ignore-all lint/security/noSecrets: 合成の API 応答とテスト用の公開鍵文字列を使う。
import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe } from "../../../testing/consoleFixtures.ts";
import { mockApiOrigin } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const created = 201;
const unavailable = 503;
const noContent = 204;
const sshKeysUrl = `${mockApiOrigin}/api/v1/ssh-keys`;
const emptyListMessage = "登録済みの鍵はありません";
const nextVmPattern = /次は VM を作成してください/u;
const key: components["schemas"]["SSHKey"] = {
  createdAt: "2026-12-01T00:00:00Z",
  fingerprint: "SHA256:example-fingerprint",
  id: "ssh-key-1",
  name: "desktop",
};

interface Scenario {
  storedKey: typeof key | undefined;
  deleteAttempts: number;
}

const itemsFor = (storedKey: Scenario["storedKey"]): readonly (typeof key)[] => {
  if (storedKey === undefined) {
    return [];
  }
  return [storedKey];
};

const handlersFor = (scenario: Scenario): readonly HttpHandler[] => [
  http.get(sshKeysUrl, () => HttpResponse.json({ items: itemsFor(scenario.storedKey) })),
  http.post(sshKeysUrl, () => {
    scenario.storedKey = key;
    return HttpResponse.json(key, { status: created });
  }),
  http.delete(`${sshKeysUrl}/${key.id}`, () => {
    scenario.deleteAttempts += 1;
    if (scenario.deleteAttempts === 1) {
      return HttpResponse.json(
        { code: "internal", status: unavailable, title: "Unavailable", type: "about:blank" },
        { status: unavailable },
      );
    }
    scenario.storedKey = undefined;
    return new HttpResponse(undefined, { status: noContent });
  }),
];

const withScenario = async (scenario: Scenario, action: () => Promise<void>): Promise<void> => {
  const server = listenConsole(mockMe(), ...handlersFor(scenario));
  try {
    await action();
  } finally {
    server.close();
  }
};

const openDeleteConfirmation = (): void => {
  fireEvent.click(screen.getByRole("button", { name: "desktop を削除" }));
};

const confirmDelete = (): void => {
  fireEvent.click(screen.getByRole("button", { name: "削除する" }));
};

const registerKey = async (): Promise<void> => {
  fireEvent.change(screen.getByLabelText("名前"), { target: { value: "desktop" } });
  fireEvent.change(screen.getByLabelText("公開鍵"), {
    target: { value: "ssh-ed25519 AAAA test-key" },
  });
  fireEvent.click(screen.getByRole("button", { name: "鍵を登録" }));
  await screen.findByText("SHA256:example-fingerprint");
};

const registerAndFailDelete = async (): Promise<void> => {
  renderConsole("/console/borrower/keys");
  await screen.findByRole("heading", { level: 1 });
  await registerKey();
  openDeleteConfirmation();
  confirmDelete();
  await screen.findByText("鍵を削除できませんでした");
};

describe("接続の鍵の削除確認", () => {
  it("確認を開き、やめると削除 API を呼ばない", async () => {
    const scenario: Scenario = { deleteAttempts: 0, storedKey: key };
    await withScenario(scenario, async () => {
      renderConsole("/console/borrower/keys");
      await screen.findByText("SHA256:example-fingerprint");
      openDeleteConfirmation();
      expect(screen.getByRole("region", { name: "「desktop」を削除しますか" })).toBeDefined();
      expect(screen.getByText("個人（Alice）")).toBeDefined();
      fireEvent.click(screen.getByRole("button", { name: "やめる" }));
      expect(screen.queryByRole("region", { name: "「desktop」を削除しますか" })).toBeNull();
      expect(scenario.deleteAttempts).toBe(0);
    });
  });

  it("一覧から登録直後の鍵を削除後、再試行で登録案内も閉じる", async () => {
    const scenario: Scenario = { deleteAttempts: 0, storedKey: undefined };
    await withScenario(scenario, async () => {
      await registerAndFailDelete();
      expect(screen.getByText(nextVmPattern)).toBeDefined();
      fireEvent.click(screen.getByRole("button", { name: "もう一度削除" }));
      await screen.findByText(emptyListMessage);
      expect(screen.queryByText(nextVmPattern)).toBeNull();
      expect(scenario.deleteAttempts).toBe(2);
    });
  });
});
