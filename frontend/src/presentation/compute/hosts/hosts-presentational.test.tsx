import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, test as it, vi } from "vitest";
import { HostsPresentational } from "./HostsPresentational.tsx";

const onUpdate = vi.fn();
const now = new Date("2026-12-01T00:00:00Z");
const onRetry = vi.fn();

describe("提供ホストの一覧", () => {
  it("読み込み中と空の一覧を表示する", () => {
    const { rerender } = render(
      <HostsPresentational
        busy={false}
        hosts={{ status: "loading" }}
        now={now}
        onUpdate={onUpdate}
        templates={{ status: "empty" }}
      />,
    );
    expect(screen.getByRole("status", { name: "提供ホストを読み込み中" })).toBeDefined();
    expect(screen.getByText("テンプレートはありません")).toBeDefined();
    rerender(
      <HostsPresentational
        busy={false}
        hosts={{ status: "empty" }}
        now={now}
        onUpdate={onUpdate}
        templates={{ status: "loading" }}
      />,
    );
    expect(screen.getByText("提供ホストはありません")).toBeDefined();
    expect(screen.getByRole("status", { name: "テンプレートを読み込み中" })).toBeDefined();
  });

  it("読み込み失敗を表示する", () => {
    render(
      <HostsPresentational
        busy={false}
        hosts={{ message: "取得失敗", onRetry, status: "error" }}
        now={now}
        onUpdate={onUpdate}
        templates={{ status: "empty" }}
      />,
    );
    expect(screen.getByText("取得失敗")).toBeDefined();
    expect(screen.getByRole("button", { name: "もう一度読み込む" })).toBeDefined();
  });
});

describe("テンプレートの確認", () => {
  it("無効化の前に影響と残るものを確認する", () => {
    const onCancel = vi.fn();
    const onConfirm = vi.fn();
    render(
      <HostsPresentational
        busy={false}
        disableConfirmation={{ id: "test-template", onCancel, onConfirm }}
        hosts={{ status: "empty" }}
        now={now}
        onUpdate={onUpdate}
        templates={{
          items: [{ enabled: true, id: "test-template", name: "Test template", sources: [] }],
          status: "ready",
        }}
      />,
    );
    expect(
      screen.getByText("このテンプレートを新しい VM の作成に使えなくなります。"),
    ).toBeDefined();
    expect(screen.getByText("このテンプレートから作成済みの VM には影響しません。")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "無効にする" }));
    expect(onConfirm).toHaveBeenCalledExactlyOnceWith();
  });
});
