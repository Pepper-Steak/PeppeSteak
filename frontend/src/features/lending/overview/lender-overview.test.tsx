import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const serverErrorStatus = 500;
const unavailable: components["schemas"]["Problem"] = {
  code: "test.unavailable",
  status: serverErrorStatus,
  title: "Unavailable",
  type: "about:blank",
};

const detectedAt = "2026-12-03T04:00:00Z";
const items: components["schemas"]["ActionRequiredItem"][] = [
  {
    detectedAt,
    id: "a",
    reason: "organization_without_admin",
    summary: "組織に管理者がいません",
    target: { name: "team", type: "organization" },
  },
  {
    detectedAt,
    id: "b",
    reason: "worker_stopped",
    summary: "Worker が停止",
    target: { type: "worker" },
  },
  {
    detectedAt,
    id: "c",
    reason: "compute_host_unreachable",
    summary: "提供ホストに接続できません",
    target: { name: "test-host", type: "compute_host" },
  },
  {
    detectedAt,
    id: "d",
    reason: "operation_retry_limit_reached",
    summary: "再試行の上限です",
    target: { id: "op", type: "operation" },
  },
];

const capacity = { cpuCores: 8, memoryMiB: 8192, storageGiB: 120 };
const allocated = { cpuCores: 1, memoryMiB: 2048, storageGiB: 20 };
const quota: components["schemas"]["Quota"] = { ...capacity, instanceCount: 4, publicNameCount: 2 };
const usage: components["schemas"]["ResourceUsage"] = {
  ...allocated,
  instanceCount: 1,
  publicNameCount: 0,
};

const sharedBorrowerId = "same-id-for-two-kinds";
const mockLenderDeadlines = (): HttpHandler =>
  mockApiJson("get", "/admin/lendings", ok, {
    body: {
      items: [
        {
          borrower: { id: sharedBorrowerId, kind: "user" },
          expiresAt: detectedAt,
          id: "user-loan",
          limits: quota,
          status: "active",
          usage,
        },
        {
          borrower: { id: sharedBorrowerId, kind: "organization" },
          expiresAt: detectedAt,
          id: "organization-loan",
          limits: quota,
          status: "active",
          usage,
        },
        {
          borrower: { id: "unknown-user", kind: "user" },
          expiresAt: detectedAt,
          id: "unknown-user-loan",
          limits: quota,
          status: "active",
          usage,
        },
      ],
    },
  });

const mockLenderUsers = (): HttpHandler =>
  mockApiJson("get", "/admin/users", ok, {
    body: {
      items: [
        {
          displayName: "Borrower Alice",
          externalIdentities: [],
          id: sharedBorrowerId,
          role: "borrower",
        },
      ],
    },
  });

const mockLenderOrganizations = (): HttpHandler =>
  mockApiJson("get", "/admin/organizations", ok, {
    body: {
      items: [
        {
          createdAt: detectedAt,
          id: sharedBorrowerId,
          kind: "invitation",
          memberCount: 0,
          name: "Borrower Team",
          status: "approved",
        },
      ],
    },
  });

const makeHost = (
  id: string,
  status: components["schemas"]["ComputeHostStatus"] = "online",
): components["schemas"]["ComputeHost"] => ({
  allocated,
  capacity,
  id,
  name: id,
  observedAt: detectedAt,
  status,
});

describe("貸し手の概要", () => {
  it("ホームに重要な3件と期限・容量を出す", async () => {
    const server = listenConsole(
      mockMe("owner"),
      mockApiJson("get", "/admin/action-required", ok, { body: { items } }),
      mockLenderDeadlines(),
      mockLenderUsers(),
      mockLenderOrganizations(),
      mockApiJson("get", "/admin/compute-hosts", ok, {
        body: {
          items: [
            makeHost("test-host-capacity"),
            makeHost("test-host-second"),
            makeHost("test-host-third"),
            makeHost("test-host-fourth", "unreachable"),
          ],
        },
      }),
    );
    try {
      renderConsole("/console/lender");
      const actionList = within(await screen.findByRole("region", { name: "要対応" }));
      expect(await actionList.findByText("Worker が停止")).toBeDefined();
      expect(actionList.getByText("再試行の上限です")).toBeDefined();
      expect(actionList.queryByText("組織に管理者がいません")).toBeNull();
      expect(
        [
          await screen.findByText("Borrower Alice"),
          screen.getByText("Borrower Team"),
          screen.getByText("利用者（表示名不明、ID: unknown-user）"),
          screen.queryByText(sharedBorrowerId),
        ].map(Boolean),
      ).toStrictEqual([true, true, true, false]);
      expect(
        [
          await screen.findByText("test-host-capacity"),
          screen.getByText("test-host-fourth"),
          screen.getByText("接続できません", { exact: true }),
        ].map(Boolean),
      ).toStrictEqual([true, true, true]);
    } finally {
      server.close();
    }
  });
});

describe("貸し手ホームの取得失敗", () => {
  it("提供ホストだけ取得に失敗しても要対応と期限を表示する", async () => {
    const server = listenConsole(
      mockMe("owner"),
      mockApiJson("get", "/admin/action-required", ok, { body: { items } }),
      mockLenderDeadlines(),
      mockLenderUsers(),
      mockLenderOrganizations(),
      mockApiJson("get", "/admin/compute-hosts", serverErrorStatus, { body: unavailable }),
    );
    try {
      renderConsole("/console/lender");
      const hostSection = within(await screen.findByRole("region", { name: "提供ホストの容量" }));
      expect(await hostSection.findByRole("button", { name: "もう一度読み込む" })).toBeDefined();
      expect(await screen.findByText("Worker が停止")).toBeDefined();
      expect(await screen.findByText("Borrower Alice")).toBeDefined();
    } finally {
      server.close();
    }
  });
});

const historyHref = async (summary: string): Promise<string | null> => {
  const row = (await screen.findByText(summary)).closest<HTMLElement>(".ps-card__row");
  if (row === null) {
    throw new Error(`要対応の行が見つかりません: ${summary}`);
  }
  return within(row).getByRole("link", { name: "処理履歴へ" }).getAttribute("href");
};

describe("貸し手の要対応", () => {
  it("要対応の全件と適切なリンクを出す", async () => {
    const server = listenConsole(
      mockMe("owner"),
      mockApiJson("get", "/admin/action-required", ok, { body: { items } }),
    );
    try {
      renderConsole("/console/lender/actions");
      expect(await screen.findByRole("heading", { name: "要対応" })).toBeDefined();
      expect(await screen.findByText("組織に管理者がいません")).toBeDefined();
      expect(
        await Promise.all([historyHref("Worker が停止"), historyHref("再試行の上限です")]),
      ).toStrictEqual(["/console/lender/operations", "/console/lender/operations"]);
      expect(screen.getByRole("link", { name: "組織へ" }).getAttribute("href")).toBe(
        "/console/lender/organizations",
      );
      expect(screen.getByRole("link", { name: "提供ホストへ" }).getAttribute("href")).toBe(
        "/console/lender/hosts",
      );
    } finally {
      server.close();
    }
  });

  it("要対応の取得に失敗したら、再読み込みで空の一覧に戻る", async () => {
    const server = listenConsole(
      mockMe("owner"),
      mockApiJson("get", "/admin/action-required", serverErrorStatus, { body: unavailable }),
    );
    try {
      renderConsole("/console/lender/actions");
      const retry = await screen.findByRole("button", { name: "もう一度読み込む" });
      server.use(mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } }));
      await userEvent.click(retry);
      expect(await screen.findByText("要対応はありません")).toBeDefined();
      expect(screen.queryByRole("button", { name: "もう一度読み込む" })).toBeNull();
    } finally {
      server.close();
    }
  });
});
