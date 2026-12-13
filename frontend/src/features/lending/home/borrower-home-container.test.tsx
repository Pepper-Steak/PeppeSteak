// biome-ignore-all lint/security/noSecrets: 日本語の画面表示と合成データを検証する。
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import {
  listenConsole,
  mockMe,
  mockSshKeys,
  ok,
  personal,
} from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const lendingPath = "/borrowers/{borrowerId}/lending";
const serverError = 503;
const dayMs = 86_400_000;
const normalDays = 30;
const nearDays = 3;
const urgentDays = 0.5;
const pausedNotice = "貸出は一時停止中です。VM の起動・停止はできません。";
const soonNotice = "貸出の期限が近づいています";
const urgentNotice = "貸出の期限がまもなく到来します";
const failureNotice = "ホームの情報を取得できませんでした。";
const quota = {
  cpuCores: 4,
  instanceCount: 2,
  memoryMiB: 4096,
  publicNameCount: 1,
  storageGiB: 32,
};
const usage = { cpuCores: 0, instanceCount: 0, memoryMiB: 0, publicNameCount: 0, storageGiB: 0 };

const mockLending = (days: number, status: components["schemas"]["LendingStatus"]): HttpHandler =>
  mockApiJson("get", lendingPath, ok, {
    body: {
      borrower: { id: personal.id, kind: personal.kind },
      expiresAt: new Date(Date.now() + days * dayMs).toISOString(),
      id: "fixture-lending",
      limits: quota,
      status,
      usage,
    },
  });

const listenHome = (lending: HttpHandler): ReturnType<typeof listenConsole> =>
  listenConsole(
    mockMe(),
    mockSshKeys(),
    mockApiJson("get", "/borrowers/{borrowerId}/instances", ok, { body: { items: [] } }),
    mockApiJson("get", "/borrowers/{borrowerId}/operations", ok, { body: { items: [] } }),
    lending,
  );

describe("借り手ホームのAPI連携", () => {
  it("通常の貸出では期限と次の操作を表示し、期限・一時停止の警告を出さない", async () => {
    const server = listenHome(mockLending(normalDays, "active"));
    try {
      renderConsole();
      await screen.findByRole("heading", { name: "貸出の期限" });
      expect(screen.getByText("接続の鍵を登録して、利用を始めましょう。")).toBeDefined();
      expect(screen.queryByText(soonNotice)).toBeNull();
      expect(screen.queryByText(urgentNotice)).toBeNull();
      expect(screen.queryByText(pausedNotice)).toBeNull();
    } finally {
      server.close();
    }
  });

  it.each([
    { days: nearDays, notice: soonNotice, other: urgentNotice },
    { days: urgentDays, notice: urgentNotice, other: soonNotice },
  ])("一時停止中の貸出で「$notice」と一時停止の案内を表示する", async ({ days, notice, other }) => {
    const server = listenHome(mockLending(days, "paused"));
    try {
      renderConsole();
      await screen.findByText(notice);
      expect(screen.queryByText(other)).toBeNull();
      expect(screen.getByText(pausedNotice)).toBeDefined();
    } finally {
      server.close();
    }
  });
});

describe("借り手ホームの取得失敗", () => {
  it("貸出の取得に失敗した後、再試行が成功するとホームの内容に戻る", async () => {
    const user = userEvent.setup();
    const server = listenHome(
      mockApiJson("get", lendingPath, serverError, {
        body: {
          code: "test.unavailable",
          status: serverError,
          title: "Unavailable",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole();
      expect((await screen.findByRole("alert")).textContent).toContain(failureNotice);
      server.use(mockLending(normalDays, "active"));
      await user.click(screen.getByRole("button", { name: "再試行" }));
      await screen.findByRole("heading", { name: "貸出の期限" });
      expect(screen.queryByText(failureNotice)).toBeNull();
    } finally {
      server.close();
    }
  });
});
