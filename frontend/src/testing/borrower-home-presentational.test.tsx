// biome-ignore-all lint/security/noSecrets: 合成の画面データを使う。
import { screen } from "@testing-library/react";
import type { ComponentProps, ReactElement } from "react";
import { describe, expect, it } from "vitest";
import { BorrowerHomePresentational } from "../presentation/lending/home/BorrowerHomePresentational.tsx";
import { activeLending, now, renderScreen } from "./borrower-workflow-presentational-fixtures.tsx";

describe("借り手ホーム", () => {
  const readyHome = (
    overrides: Partial<
      Extract<ComponentProps<typeof BorrowerHomePresentational>, { readonly state: "ready" }>
    > = {},
  ): ReactElement => (
    <BorrowerHomePresentational
      done="none"
      expiry="normal"
      instances={[]}
      lending={activeLending}
      next="create"
      now={now}
      operations={[]}
      ownerLabel="個人（Alice）"
      state="ready"
      {...overrides}
    />
  );

  it("期限・貸出状態・次の案内を表示する", () => {
    renderScreen(readyHome({ expiry: "soon", lending: { ...activeLending, status: "paused" } }));
    expect(screen.getByText("貸出の期限が近づいています")).toBeDefined();
    expect(screen.getByText("貸出は一時停止中です。VM の起動・停止はできません。")).toBeDefined();
    expect(screen.getByText("VM を作成して始めましょう。")).toBeDefined();
  });

  it("期限切れの貸出を「まもなく」と表示しない", () => {
    renderScreen(readyHome({ expiry: "expired" }));
    expect(screen.getByText("貸出の期限が切れています", { exact: false })).toBeDefined();
    expect(screen.queryByText("貸出の期限がまもなく到来します", { exact: false })).toBeNull();
  });

  it.each([
    ["created", "VM の作成を受け付けました。"],
    ["published", "Web 公開の操作が完了しました。"],
    ["failed", "操作が完了しませんでした。操作履歴を確認してください。"],
  ] as const)("完了状態 %s の通知を表示する", (done, message) => {
    renderScreen(readyHome({ done }));
    expect(screen.getByText(message)).toBeDefined();
  });

  it("期限警告に関係なく貸出終了中は期限の案内を出さない", () => {
    renderScreen(
      readyHome({ expiry: undefined, lending: { ...activeLending, status: "terminated" } }),
    );
    expect(screen.queryByText("貸出の期限が近づいています")).toBeNull();
    expect(screen.queryByText("貸出の期限がまもなく到来します")).toBeNull();
    expect(screen.queryByText("貸出の期限が切れています")).toBeNull();
  });
});
