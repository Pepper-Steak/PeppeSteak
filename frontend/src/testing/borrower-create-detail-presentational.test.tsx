// biome-ignore-all lint/security/noSecrets: 合成の画面データを使う。
import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { InstanceCreatePresentational } from "../presentation/compute/create/InstanceCreatePresentational.tsx";
import { InstanceDetailPresentational } from "../presentation/compute/detail/InstanceDetailPresentational.tsx";
import { BorrowerStartPresentational } from "../presentation/lending/start/BorrowerStartPresentational.tsx";
import {
  activeLending,
  createProps,
  detailConnection,
  detailProps,
  renderScreen,
  sampleInstance,
} from "./borrower-workflow-presentational-fixtures.tsx";

describe("作成画面", () => {
  it("一時停止中の貸出では作成を無効にする", () => {
    renderScreen(
      <InstanceCreatePresentational {...createProps({ ...activeLending, status: "paused" })} />,
    );
    expect(screen.getByText("貸出は一時停止中のため、VM を作成できません。")).toBeDefined();
    expect(screen.getByRole("button", { name: "VM を作成" }).hasAttribute("disabled")).toBe(true);
  });

  it("画面: VM の上限に達したとき作成を無効にする", () => {
    renderScreen(
      <InstanceCreatePresentational
        {...createProps({
          ...activeLending,
          usage: { ...activeLending.usage, instanceCount: activeLending.limits.instanceCount },
        })}
      />,
    );
    expect(
      screen.getByText("VM の台数上限に達しています。貸し手に相談してください。"),
    ).toBeDefined();
    expect(screen.getByRole("button", { name: "VM を作成" }).hasAttribute("disabled")).toBe(true);
  });

  it("選択したサイズが貸出の残り CPU を超えたら作成前に知らせる", () => {
    renderScreen(
      <InstanceCreatePresentational
        {...createProps({
          ...activeLending,
          limits: { ...activeLending.limits, cpuCores: 2 },
          usage: { ...activeLending.usage, cpuCores: 1 },
        })}
      />,
    );
    expect(screen.getByText("選択したサイズは貸出の残り上限を超えています。")).toBeDefined();
    expect(screen.getByRole("button", { name: "VM を作成" }).hasAttribute("disabled")).toBe(true);
  });

  it.each(["terminating", "terminated"] as const)(
    "貸出が %s のとき作成できない理由を表示する",
    (status) => {
      renderScreen(<InstanceCreatePresentational {...createProps({ ...activeLending, status })} />);
      expect(
        screen.getByText("貸出が終了中または終了済みのため、VM を作成できません。"),
      ).toBeDefined();
      expect(screen.getByRole("button", { name: "VM を作成" }).hasAttribute("disabled")).toBe(true);
    },
  );

  it("空のカタログでは選択肢がない理由を示す", () => {
    const ready = createProps();
    renderScreen(<InstanceCreatePresentational {...ready} sizes={[]} templates={[]} />);
    expect(
      screen.getByText(
        "現在、選べるテンプレートまたはサイズがありません。貸し手に相談してください。",
      ),
    ).toBeDefined();
    expect(screen.getByRole("button", { name: "VM を作成" }).hasAttribute("disabled")).toBe(true);
  });
});

describe("詳細画面", () => {
  it.each([
    ["ready", "接続できます"],
    ["preparing", "接続準備中です。接続案内が整うまでお待ちください。"],
    ["host_key_unknown", "接続可否は未決のため、接続を開始しないでください。"],
  ] as const)("接続状態 %s の案内を表示する", (status, message) => {
    renderScreen(
      <InstanceDetailPresentational {...detailProps({ connection: detailConnection(status) })} />,
    );
    expect(screen.getByText(message, { exact: false })).toBeDefined();
  });

  it("最終取得時刻が不明の状態を表示する", () => {
    renderScreen(
      <InstanceDetailPresentational
        {...detailProps({
          // biome-ignore lint/nursery/noNull: API model uses null when no observation has ever been received.
          instance: { ...sampleInstance, observedAt: null, observedState: "unknown" },
        })}
      />,
    );
    expect(screen.getByText("最終取得時刻: 不明")).toBeDefined();
    expect(screen.getByText("不明")).toBeDefined();
  });

  it("貸出一時停止中は電源操作を無効にする", () => {
    renderScreen(
      <InstanceDetailPresentational
        {...detailProps({
          instance: sampleInstance,
          lending: { ...activeLending, status: "paused" },
        })}
      />,
    );
    expect(screen.getByText("貸出は一時停止中です。起動・停止はできません。")).toBeDefined();
    expect(screen.getByRole("button", { name: "VM を停止" }).hasAttribute("disabled")).toBe(true);
  });

  it("停止後の元に戻す操作を呼び出す", () => {
    const onUndoStop = vi.fn();
    renderScreen(<InstanceDetailPresentational {...detailProps({ stopped: true, onUndoStop })} />);
    fireEvent.click(screen.getByRole("button", { name: "元に戻す" }));
    expect(onUndoStop).toHaveBeenCalledTimes(1);
  });
});

describe("利用開始ガイド", () => {
  it("招待受け入れ後に3つの手順を示す", () => {
    renderScreen(
      <BorrowerStartPresentational
        from="invite"
        hasInstance={false}
        hasKeys={false}
        ownerLabel="個人（Alice）"
        state="ready"
      />,
    );
    expect(screen.getByText("招待を受け入れました。")).toBeDefined();
    expect(screen.getByText("利用開始までの3ステップ")).toBeDefined();
    expect(screen.getByRole("link", { name: "接続の鍵を登録" })).toBeDefined();
    expect(screen.getByRole("link", { name: "VM を作成" })).toBeDefined();
  });
});
