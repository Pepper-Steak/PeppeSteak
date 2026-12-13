// biome-ignore-all lint/security/noSecrets: 日本語のテスト文言と合成データの検証。
import { fireEvent, screen } from "@testing-library/react";
import type { HttpHandler } from "msw/http";
import { describe, expect, it, vi } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson, mockApiNetworkError } from "../../../testing/mockApi.ts";
import { pendingOperation } from "../../../testing/operationFixture.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const accepted = 202;
const serviceUnavailable = 503;
const unauthorized = 401;
const notFound = 404;
const waitForPollingMs = 4000;
const route = "/console/lender/borrowers/lending-1/end";
const apiLending = "/admin/lendings/{lendingId}";
const apiEnd = "/admin/lendings/{lendingId}/terminate";
const apiInstances = "/admin/lendings/{lendingId}/instances";
const apiEndpoints = "/admin/lendings/{lendingId}/endpoints";
const name = "試験借り手";
const endAction = "貸出を終了する";
const alreadyEnded = /終了処理中か、すでに終了しています/u;
const quota = { cpuCores: 2, instanceCount: 2, memoryMiB: 512, publicNameCount: 2, storageGiB: 32 };
const lending: components["schemas"]["Lending"] = {
  borrower: { id: "user-1", kind: "user" },
  expiresAt: "2030-12-08T00:00:00Z",
  id: "lending-1",
  limits: quota,
  status: "active",
  usage: quota,
};
const pending: components["schemas"]["Operation"] = {
  ...pendingOperation,
  kind: "terminate_lending",
  steps: [
    { name: "remove_routes", status: "running" },
    { name: "power_off_instances", status: "pending" },
    { name: "start_cooldown", status: "pending" },
  ],
  target: { id: "lending-1", type: "lending" },
};

const impact = (): readonly HttpHandler[] => [
  mockMe("owner"),
  mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } }),
  mockApiJson("get", apiLending, ok, { body: lending }),
  mockApiJson("get", "/admin/users", ok, {
    body: {
      items: [{ displayName: name, externalIdentities: [], id: "user-1", role: "borrower" }],
    },
  }),
  mockApiJson("get", apiInstances, ok, { body: { items: [] } }),
  mockApiJson("get", apiEndpoints, ok, { body: { items: [] } }),
];

const enterName = async (): Promise<HTMLButtonElement> => {
  const action = await screen.findByRole<HTMLButtonElement>("button", { name: endAction });
  fireEvent.input(screen.getByRole("textbox", { name: "名前の確認" }), { target: { value: name } });
  return action;
};

describe("貸出の終了", () => {
  it("借り手名で確認して送信し、進捗を取得する", async () => {
    const sent = vi.fn();
    const server = listenConsole(
      ...impact(),
      mockApiJson("post", apiEnd, accepted, { body: pending, inspect: sent }),
      mockApiJson("get", "/operations/{operationId}", ok, {
        body: { ...pending, status: "succeeded" },
      }),
    );
    try {
      renderConsole(route);
      expect(
        (await screen.findByRole<HTMLButtonElement>("button", { name: endAction })).disabled,
      ).toBe(true);
      fireEvent.click(await enterName());
      expect(await screen.findByText("貸出の終了を受け付けました。")).toBeDefined();
      expect(
        await screen.findByText("貸出を終了しました。", {}, { timeout: waitForPollingMs }),
      ).toBeDefined();
      expect(sent).toHaveBeenCalledTimes(1);
    } finally {
      server.close();
    }
  });

  it("取得できない影響範囲を対象なしと見なさない", async () => {
    const sent = vi.fn();
    const server = listenConsole(
      ...impact(),
      mockApiJson("post", apiEnd, accepted, { body: pending, inspect: sent }),
    );
    server.use(mockApiNetworkError("get", apiEndpoints));
    try {
      renderConsole(route);
      expect(await screen.findByText("終了の影響範囲を取得できませんでした。")).toBeDefined();
      expect(screen.queryByRole("button", { name: endAction })).toBeNull();
      expect(sent).not.toHaveBeenCalled();
    } finally {
      server.close();
    }
  });
});

const lendingNotFoundDetail = "貸出が見つかりません。借り手の一覧から開き直してください。";

describe("貸出が見つからない場合", () => {
  it("404 の案内で借り手の一覧へ戻れる", async () => {
    const server = listenConsole(...impact());
    server.use(
      mockApiJson("get", apiLending, notFound, {
        body: {
          code: "lending.not_found",
          status: notFound,
          title: "Not found",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(route);
      const back = await screen.findByRole<HTMLAnchorElement>("link", { name: "借り手の一覧へ" });
      expect(screen.getByText(lendingNotFoundDetail)).toBeDefined();
      expect(back.getAttribute("href")).toBe("/console/lender/borrowers");
      expect(screen.queryByRole("link", { name: "ホームへ" })).toBeNull();
      expect(screen.queryByRole("button", { name: endAction })).toBeNull();
    } finally {
      server.close();
    }
  });
  it("関連取得の別の404は通常どおりホームへ案内する", async () => {
    const server = listenConsole(...impact());
    server.use(
      mockApiJson("get", apiInstances, notFound, {
        body: {
          code: "instance.not_found",
          status: notFound,
          title: "Not found",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(route);
      expect(await screen.findByRole("link", { name: "ホームへ" })).toBeDefined();
      expect(screen.queryByRole("link", { name: "借り手の一覧へ" })).toBeNull();
      expect(screen.queryByText(lendingNotFoundDetail)).toBeNull();
    } finally {
      server.close();
    }
  });
});

const retrySetup = (): {
  readonly sent: ReturnType<typeof vi.fn<(request: Request) => string | null>>;
  readonly server: ReturnType<typeof listenConsole>;
  readonly succeed: HttpHandler;
} => {
  const sent = vi.fn((request: Request): string | null => request.headers.get("Idempotency-Key"));
  const succeed = mockApiJson("post", apiEnd, accepted, { body: pending, inspect: sent });
  const server = listenConsole(
    ...impact(),
    mockApiJson("post", apiEnd, serviceUnavailable, {
      body: {
        code: "internal",
        status: serviceUnavailable,
        title: "Unavailable",
        type: "about:blank",
      },
      inspect: sent,
    }),
    mockApiJson("get", "/operations/{operationId}", ok, {
      body: { ...pending, failure: { code: "internal", step: "remove_routes" }, status: "failed" },
    }),
  );
  return { sent, server, succeed };
};

describe("貸出終了の再送", () => {
  it("送信に失敗したら再送で同じキーを使い、処理の失敗箇所を出す", async () => {
    const { sent, server, succeed } = retrySetup();
    try {
      renderConsole(route);
      fireEvent.click(await enterName());
      await screen.findByText("サーバーで問題が起きました。");
      server.use(succeed);
      fireEvent.click(screen.getByRole("button", { name: endAction }));
      expect(
        await screen.findByText(
          "公開の停止で止まりました: サーバーで問題が起きました。",
          {},
          { timeout: waitForPollingMs },
        ),
      ).toBeDefined();
      expect(sent.mock.results.map(({ value }) => value)).toStrictEqual([
        expect.any(String),
        sent.mock.results[0]?.value,
      ]);
    } finally {
      server.close();
    }
  });
});

describe("貸出終了の進捗照会", () => {
  it("受付後の照会で 401 が返ったときログインを案内する", async () => {
    const server = listenConsole(
      ...impact(),
      mockApiJson("post", apiEnd, accepted, { body: pending }),
      mockApiJson("get", "/operations/{operationId}", unauthorized, {
        body: {
          code: "auth.unauthenticated",
          status: unauthorized,
          title: "Unauthorized",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(route);
      fireEvent.click(await enterName());
      expect(
        await screen.findByRole(
          "heading",
          { name: "ログインが必要です" },
          { timeout: waitForPollingMs },
        ),
      ).toBeDefined();
    } finally {
      server.close();
    }
  });
});

describe("終了できない貸出", () => {
  it.each(["terminating", "terminated"] as const)(
    "%s の貸出では終了の操作を出さず、送信しない",
    async (status) => {
      const sent = vi.fn();
      const server = listenConsole(
        mockApiJson("get", apiLending, ok, { body: { ...lending, status } }),
        ...impact(),
        mockApiJson("post", apiEnd, accepted, { body: pending, inspect: sent }),
      );
      try {
        renderConsole(route);
        expect(await screen.findByText(alreadyEnded)).toBeDefined();
        expect(screen.queryByRole("button", { name: endAction })).toBeNull();
        expect(sent).not.toHaveBeenCalled();
      } finally {
        server.close();
      }
    },
  );
});
