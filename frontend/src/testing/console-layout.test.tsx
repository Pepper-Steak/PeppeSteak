// biome-ignore-all lint/security/noSecrets: 合成の応答と日本語のテスト名を使う。
import { fireEvent, screen } from "@testing-library/react";
import { HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import {
  listenConsole,
  mockMe,
  mockSshKeys,
  ok,
  organization,
  personal,
} from "./consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "./mockApi.ts";
import { renderConsole } from "./renderApiContainer.tsx";

const vmListHeading = "VM（仮想マシン）";
const noContent = 204;
const unauthorizedStatus = 401;

describe("管理画面の役割別メニュー", () => {
  it("借り手は個人だけの場合も画面を移動できる", async () => {
    const personalLending = {
      borrower: { id: personal.id, kind: personal.kind },
      expiresAt: "2027-12-01T00:00:00Z",
      id: "lending-personal",
      limits: {
        cpuCores: 2,
        instanceCount: 2,
        memoryMiB: 2048,
        publicNameCount: 1,
        storageGiB: 20,
      },
      status: "active",
      usage: {
        cpuCores: 0,
        instanceCount: 0,
        memoryMiB: 0,
        publicNameCount: 0,
        storageGiB: 0,
      },
    } as const;
    const server = listenConsole(
      mockMe(),
      mockSshKeys(),
      mockApiJson("get", "/borrowers/{borrowerId}/instances", ok, { body: { items: [] } }),
      mockApiJson("get", "/borrowers/{borrowerId}/lending", ok, { body: personalLending }),
    );
    try {
      renderConsole("/console/borrower/keys");
      expect((await screen.findByRole("heading", { level: 1 })).textContent).toContain("接続の鍵");
      expect(screen.getByRole("navigation", { name: "借り手のメニュー" })).toBeDefined();
      expect(screen.getByText("持ち主: 個人（Alice）")).toBeDefined();
      expect(screen.queryByRole("combobox")).toBeNull();
      fireEvent.click(screen.getByRole("link", { name: "VM" }));
      expect(await screen.findByRole("heading", { level: 1, name: vmListHeading })).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("貸し手は専用のホームと件数を表示する", async () => {
    const server = listenConsole(
      mockMe("owner", [personal, organization]),
      mockApiJson("get", "/admin/action-required", ok, {
        body: {
          items: [
            {
              detectedAt: "2026-12-01T00:00:00Z",
              id: "action-one",
              reason: "worker_stopped",
              summary: "Worker が停止",
              target: { type: "worker" },
            },
          ],
        },
      }),
    );
    try {
      renderConsole();
      expect(await screen.findByRole("heading", { name: "貸し手のホーム" })).toBeDefined();
      expect(await screen.findByText("（要対応 1 件）")).toBeDefined();
      expect(screen.queryByRole("combobox")).toBeNull();
      fireEvent.click(screen.getByRole("link", { name: "提供ホスト" }));
      expect(await screen.findByRole("heading", { name: "提供ホスト" })).toBeDefined();
    } finally {
      server.close();
    }
  });
});

describe("ログアウト", () => {
  it("ログアウト後に利用者を取得し直す", async () => {
    let isSignedOut = false;
    const unauthorized = mockApiJson("get", "/me", unauthorizedStatus, {
      body: {
        code: "auth.unauthenticated",
        status: unauthorizedStatus,
        title: "Unauthorized",
        type: "about:blank",
      },
    });
    const server = listenConsole(
      mockMe(),
      mockSshKeys(),
      http.post(`${mockApiOrigin}/api/v1/auth/logout`, () => {
        isSignedOut = true;
        server.use(unauthorized);
        return new HttpResponse(undefined, { status: noContent });
      }),
    );
    try {
      renderConsole("/console/borrower/keys");
      fireEvent.click(await screen.findByRole("button", { name: "ログアウト" }));
      expect(await screen.findByRole("heading", { name: "ログイン" })).toBeDefined();
      expect(isSignedOut).toBe(true);
      expect(screen.queryByRole("navigation")).toBeNull();
    } finally {
      server.close();
    }
  });
});
