import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactElement } from "react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { ActionListPresentational } from "./ActionListPresentational.tsx";

const now = new Date("2026-12-04T12:00:00Z");

const renderInRouter = (element: ReactElement): void => {
  render(<RouterProvider router={createMemoryRouter([{ element, path: "/" }])} />);
};

describe("要対応の表示", () => {
  it("読み込み中の状態を出す", () => {
    renderInRouter(<ActionListPresentational now={now} state={{ status: "loading" }} />);
    expect(screen.getByRole("status", { name: "要対応を確認中" })).toBeDefined();
  });

  it("要対応がなければ空の案内を出す", () => {
    renderInRouter(<ActionListPresentational now={now} state={{ status: "empty" }} />);
    expect(screen.getByText("要対応はありません")).toBeDefined();
  });

  it("取得失敗から読み込みを再試行できる", async () => {
    const onRetry = vi.fn();
    renderInRouter(<ActionListPresentational now={now} state={{ onRetry, status: "error" }} />);
    await userEvent.click(screen.getByRole("button", { name: "もう一度読み込む" }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it("取得した問題の対象と対応先を出す", () => {
    const entries = [
      {
        destination: { label: "提供ホストへ", to: "/lender/hosts" },
        detectedAt: now,
        id: "host-alert",
        isAbnormal: true,
        summary: "ホストに接続できません",
        target: "test-host",
      },
    ];
    renderInRouter(
      <ActionListPresentational now={now} state={{ count: 1, entries, status: "ready" }} />,
    );
    expect(screen.getByText("異常")).toBeDefined();
    expect(screen.getByText("test-host")).toBeDefined();
    expect(screen.getByRole("link", { name: "提供ホストへ" }).getAttribute("href")).toBe(
      "/lender/hosts",
    );
  });
});
