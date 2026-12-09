import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { HistoryList } from "./historyView.ts";
import { OperationHistoryPresentational } from "./OperationHistoryPresentational.tsx";

const now = new Date("2026-11-30T00:10:00Z");
const filters = { kind: "", lendingId: "", status: "" };
const options = [{ label: "すべて", value: "" }];
const failure = "処理履歴を読み込めませんでした。";
const retryText = "もう一度読み込む";

const renderView = (list: HistoryList): void => {
  const noop = vi.fn();
  render(
    <OperationHistoryPresentational
      filters={filters}
      kindOptions={options}
      lendingOptions={options}
      list={list}
      now={now}
      onFilter={noop}
      onKind={noop}
      onLending={noop}
      onStatus={noop}
      statusOptions={options}
    />,
  );
};

describe("貸し手の処理履歴", () => {
  it("読み込み中を表示する", () => {
    renderView({ status: "loading" });
    expect(screen.getByLabelText("処理履歴を取得中")).toBeDefined();
  });

  it("空の一覧を表示する", () => {
    renderView({ isFiltered: true, status: "empty" });
    expect(screen.getByText("該当する処理はありません。")).toBeDefined();
  });

  it("絞り込み前の空の一覧には案内を出し分ける", () => {
    renderView({ isFiltered: false, status: "empty" });
    expect(screen.getByText("まだ処理はありません")).toBeDefined();
  });

  it("失敗時は表示の再読み込みを依頼する", () => {
    const onReload = vi.fn();
    renderView({ message: failure, onReload, status: "error" });
    expect(screen.getByText(failure)).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: retryText }));
    expect(onReload).toHaveBeenCalledTimes(1);
  });

  it("一覧には状態・相対時間・対象を出す", () => {
    renderView({
      rows: [
        {
          id: "op-1",
          lending: "借り手の名前",
          onDetail: vi.fn(),
          requester: "Worker",
          retryBusy: false,
          statusLabel: "完了",
          statusTone: "ok",
          target: "演習サーバー",
          title: "VM を起動",
          updatedAt: new Date("2026-11-30T00:00:00Z"),
        },
      ],
      status: "ready",
    });
    expect(screen.getByRole("table", { name: "処理履歴" })).toBeDefined();
    expect(screen.getByText("演習サーバー")).toBeDefined();
    expect(screen.getByText("完了")).toBeDefined();
    expect(screen.getByText("10 分前", { exact: false })).toBeDefined();
  });
});
