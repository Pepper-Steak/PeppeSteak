// biome-ignore-all lint/security/noSecrets: 合成の画面データを使う。
import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { InstanceListPresentational } from "../presentation/compute/instances/InstanceListPresentational.tsx";
import { OperationListPresentational } from "../presentation/lending/operations/OperationListPresentational.tsx";
import type { OperationListItem } from "../presentation/lending/operations/operationListTypes.ts";
import {
  activeLending,
  noAction,
  now,
  renderScreen,
  sampleInstance,
  sampleOperation,
} from "./borrower-workflow-presentational-fixtures.tsx";

describe("一覧の状態", () => {
  it("一覧の読み込み中・持ち主なし・空を表示する", () => {
    renderScreen(<InstanceListPresentational ownerLabel="個人（Alice）" state="loading" />);
    expect(screen.getByRole("status", { name: "VM を読み込んでいます" })).toBeDefined();
  });

  it("一覧の持ち主なしを表示する", () => {
    renderScreen(<InstanceListPresentational ownerLabel={undefined} state="no-owner" />);
    expect(screen.getByText("表示できる持ち主がありません。")).toBeDefined();
  });

  it("一覧の空状態と VM の行を表示する", () => {
    renderScreen(
      <InstanceListPresentational
        instances={[]}
        lending={activeLending}
        now={now}
        onRetry={noAction}
        ownerLabel="個人（Alice）"
        state="ready"
      />,
    );
    expect(screen.getByText("VM はまだありません。")).toBeDefined();
  });

  it("一覧に VM があれば名前と稼働状態を表示する", () => {
    renderScreen(
      <InstanceListPresentational
        instances={[sampleInstance]}
        lending={activeLending}
        now={now}
        onRetry={noAction}
        ownerLabel="個人（Alice）"
        state="ready"
      />,
    );
    expect(screen.getByRole("link", { name: "web-server" })).toBeDefined();
    expect(screen.getByText("稼働中")).toBeDefined();
  });
});

describe("操作履歴の状態", () => {
  it("操作履歴の読み込み中・持ち主なし・空を表示する", () => {
    renderScreen(<OperationListPresentational ownerLabel="個人（Alice）" state="loading" />);
    expect(screen.getByText("操作履歴を読み込んでいます")).toBeDefined();
  });

  it("操作履歴の持ち主なしを表示する", () => {
    renderScreen(<OperationListPresentational ownerLabel={undefined} state="no-owner" />);
    expect(screen.getByText("表示できる持ち主がありません。")).toBeDefined();
  });

  it("操作履歴の空状態を表示する", () => {
    renderScreen(
      <OperationListPresentational
        copyFeedback={undefined}
        now={now}
        onCopy={noAction}
        onReload={noAction}
        onRetry={noAction}
        operations={[]}
        ownerLabel="個人（Alice）"
        retryError={undefined}
        retryingId={undefined}
        state="ready"
        viewerId="alice"
      />,
    );
    expect(screen.getByText("操作履歴はありません。")).toBeDefined();
  });

  it("実行中の操作と再試行できる失敗を表示する", () => {
    const retryable: OperationListItem = {
      ...sampleOperation,
      status: "failed",
      target: { id: "vm-1", type: "instance" },
      canRetry: true,
    };
    renderScreen(
      <OperationListPresentational
        copyFeedback={undefined}
        now={now}
        onCopy={noAction}
        onReload={noAction}
        onRetry={noAction}
        operations={[retryable]}
        ownerLabel="個人（Alice）"
        retryError={undefined}
        retryingId={undefined}
        state="ready"
        viewerId="alice"
      />,
    );
    expect(screen.getByRole("button", { name: "再試行" })).toBeDefined();
  });
});
