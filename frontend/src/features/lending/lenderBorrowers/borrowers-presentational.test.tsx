import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { LenderBorrowersPresentational } from "./LenderBorrowersPresentational.tsx";

const now = new Date("2029-12-30T00:00:00Z");
const usage = { used: 1, limit: 2 };

describe("借り手一覧の4状態", () => {
  it("読み込み中と空を区別する", () => {
    const { rerender } = render(
      <LenderBorrowersPresentational list={{ kind: "loading" }} now={now} />,
    );
    expect(screen.getByRole("status", { name: "借り手を読み込み中" })).toBeDefined();
    rerender(<LenderBorrowersPresentational list={{ kind: "empty" }} now={now} />);
    expect(screen.getByText("借り手はまだいません")).toBeDefined();
  });

  it("失敗時に再取得できる", () => {
    const retry = vi.fn();
    render(
      <LenderBorrowersPresentational
        list={{ kind: "error", message: "取得できませんでした", onRetry: retry }}
        now={now}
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
              deadline: new Date("2030-01-02T00:00:00Z"),
              id: "lending-1",
              name: "Sample",
              status: { label: "貸出中", tone: "ok" },
              usage: { cpu: usage, disk: usage, memory: usage, names: usage, vms: usage },
            },
          ],
        }}
        now={now}
      />,
    );
    expect(
      // biome-ignore lint/security/noSecrets: 表の列見出し。
      screen.getByRole("meter", { name: "メモリ（GiB）" }).getAttribute("aria-valuetext"),
    ).toBe("1 / 2 GiB");
    fireEvent.click(screen.getByRole("button", { name: "Sample の設定" }));
    expect(open).toHaveBeenCalledExactlyOnceWith("lending-1");
  });
});
