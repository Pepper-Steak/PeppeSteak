import { render, screen } from "@testing-library/react";
import { describe, expect, test as it, vi } from "vitest";
import { HostsPresentational } from "./HostsPresentational.tsx";

const onUpdate = vi.fn();
const onRetry = vi.fn();

describe("提供ホストの一覧", () => {
  it("読み込み中と空の一覧を表示する", () => {
    const { rerender } = render(
      <HostsPresentational
        busy={false}
        hosts={{ status: "loading" }}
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
        onUpdate={onUpdate}
        templates={{ status: "empty" }}
      />,
    );
    expect(screen.getByText("取得失敗")).toBeDefined();
    expect(screen.getByRole("button", { name: "もう一度読み込む" })).toBeDefined();
  });
});
