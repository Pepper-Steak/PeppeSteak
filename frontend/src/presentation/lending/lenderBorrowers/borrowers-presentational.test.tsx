import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { LenderBorrowersPresentational } from "./LenderBorrowersPresentational.tsx";

describe("借り手一覧の4状態", () => {
  it("読み込み中と空を区別する", () => {
    const { rerender } = render(<LenderBorrowersPresentational list={{ kind: "loading" }} />);
    expect(screen.getByRole("status", { name: "借り手を読み込み中" })).toBeDefined();
    rerender(<LenderBorrowersPresentational list={{ kind: "empty" }} />);
    expect(screen.getByText("貸出はありません。")).toBeDefined();
  });

  it("失敗時に再取得できる", () => {
    const retry = vi.fn();
    render(
      <LenderBorrowersPresentational
        list={{ kind: "error", message: "取得できませんでした", onRetry: retry }}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "もう一度読み込む" }));
    expect(retry).toHaveBeenCalledTimes(1);
  });

  it("表示行から開く対象の貸出を通知する", () => {
    const open = vi.fn();
    render(
      <LenderBorrowersPresentational
        list={{
          kind: "ready",
          onOpen: open,
          rows: [
            {
              deadline: "2030-01-02T00:00:00Z",
              id: "lending-1",
              name: "Sample",
              status: "利用中",
              usage: "VM 1/2 台",
            },
          ],
        }}
      />,
    );
    expect(screen.getByText("VM 1/2 台")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "Sample の設定" }));
    expect(open).toHaveBeenCalledExactlyOnceWith("lending-1");
  });
});
