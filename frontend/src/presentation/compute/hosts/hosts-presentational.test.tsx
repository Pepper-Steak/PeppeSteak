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

const resources = { cpuCores: 8, memoryMiB: 16_384, storageGiB: 200 };
const used = { cpuCores: 2, memoryMiB: 4096, storageGiB: 50 };
const hostRow = (
  id: string,
  status: "online" | "maintenance" | "unreachable",
  observedAt: string | null,
): Parameters<typeof HostsPresentational>[0]["hosts"] & { status: "ready" } => ({
  items: [{ allocated: used, capacity: resources, id, name: id, observedAt, status }],
  status: "ready",
});

describe("提供ホストの表示", () => {
  it("ホストの状態と使用量を出し、保守中なら解除を出す", () => {
    render(
      <HostsPresentational
        busy={false}
        hosts={hostRow("host-a", "maintenance", "2026-11-30T23:50:00Z")}
        now={now}
        onUpdate={onUpdate}
        templates={{ status: "empty" }}
      />,
    );
    expect(screen.getByText("保守中")).toBeDefined();
    expect(screen.getByRole("meter", { name: "CPU" }).getAttribute("aria-valuetext")).toBe(
      "2 / 8 コア",
    );
    expect(screen.getByRole("meter", { name: "メモリ" }).getAttribute("aria-valuetext")).toBe(
      "4 / 16 GiB",
    );
    fireEvent.click(screen.getByRole("button", { name: "host-a：保守を解除" }));
    expect(onUpdate).toHaveBeenLastCalledWith({ id: "host-a", kind: "maintenance", value: false });
  });

  it("接続できないホストには最終取得日時を添える", () => {
    render(
      <HostsPresentational
        busy={false}
        hosts={hostRow("host-b", "unreachable", "2026-11-30T23:50:00Z")}
        now={now}
        onUpdate={onUpdate}
        templates={{ status: "empty" }}
      />,
    );
    expect(screen.getByText("接続できません")).toBeDefined();
    expect(screen.getByText("最終取得日時:", { exact: false })).toBeDefined();
  });

  it("無効なテンプレートには「無効」と「有効にする」を出す", () => {
    render(
      <HostsPresentational
        busy={false}
        hosts={{ status: "empty" }}
        now={now}
        onUpdate={onUpdate}
        templates={{
          items: [{ enabled: false, id: "tmpl-off", name: "Template off", sources: [] }],
          status: "ready",
        }}
      />,
    );
    expect(screen.getByText("無効")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "Template off：有効にする" }));
    expect(onUpdate).toHaveBeenLastCalledWith({ id: "tmpl-off", kind: "enablement", value: true });
  });
});
