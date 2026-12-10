// biome-ignore-all lint/security/noSecrets: URL と入力はテスト用の合成データ。
import { fireEvent, render, screen } from "@testing-library/react";
import type { ComponentProps } from "react";
import { describe, expect, it, vi } from "vitest";
import { BorrowerRegistrationPresentational } from "./BorrowerRegistrationPresentational.tsx";

type Props = ComponentProps<typeof BorrowerRegistrationPresentational>;

const fieldChange = vi.fn<(value: string) => void>();
const field: Props["form"]["fields"]["displayName"] = { setValue: fieldChange, value: "" };
const form: Props["form"] = {
  fields: {
    cpuCores: field,
    displayName: field,
    expiresAt: field,
    instanceCount: field,
    memoryMiB: field,
    publicNameCount: field,
    storageGiB: field,
  },
  onPresetChange: fieldChange,
  preset: "custom",
  presets: [
    { body: "small 2 台 · 30 日", title: "授業の課題用", value: "class" },
    { body: "上限を自分で入力します。", title: "自分で決める", value: "custom" },
  ],
};

const link = {
  expiresAt: "2026-12-12 09:00",
  invitationUrl: "https://example.invalid/demo",
  onCopy: vi.fn(),
};
const retryLabel = "貸出だけやり直す";

describe("借り手の登録の表示", () => {
  it("移動前に入力を続けるか下書きを捨てるか選べる", () => {
    const onContinue = vi.fn();
    const onDiscardAndLeave = vi.fn();
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "leaving", onContinue, onDiscardAndLeave }}
        form={form}
        state={{ kind: "editing", onRegister: vi.fn() }}
      />,
    );
    expect(screen.getByText("画面を離れますか？")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "入力を続ける" }));
    fireEvent.click(screen.getByRole("button", { name: "下書きを捨てて移動" }));
    expect(onContinue).toHaveBeenCalledTimes(1);
    expect(onDiscardAndLeave).toHaveBeenCalledTimes(1);
  });

  it("保存日時を相対時間と一緒に表示し、下書きを消せる", () => {
    const onClear = vi.fn();
    const savedAt = new Date("2026-12-10T09:00:00");
    const now = new Date("2026-12-10T09:10:00");
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "restored", now, onClear, savedAt }}
        form={form}
        state={{ kind: "editing", onRegister: vi.fn() }}
      />,
    );
    expect(screen.getByText("保存日時:")).toBeDefined();
    expect(screen.getByText("2026-12-10 09:00（10 分前）").getAttribute("datetime")).toBe(
      savedAt.toISOString(),
    );
    fireEvent.click(screen.getByRole("button", { name: "下書きを消す" }));
    expect(onClear).toHaveBeenCalledTimes(1);
  });
});

describe("借り手の登録のひな型", () => {
  it("説明つきのひな型を選べて、既定値の上限は閉じた状態で表示する", () => {
    const onPresetChange = vi.fn();
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "none" }}
        form={{ ...form, onPresetChange, preset: "class" }}
        state={{ kind: "editing", onRegister: vi.fn() }}
      />,
    );
    expect(screen.getByText("small 2 台 · 30 日")).toBeDefined();
    expect(screen.getByLabelText("CPU コア数").closest("details")?.hasAttribute("open")).toBe(
      false,
    );
    fireEvent.click(screen.getByRole("radio", { name: "自分で決める" }));
    expect(onPresetChange).toHaveBeenCalledWith("custom");
  });
});

describe("貸出条件の入力", () => {
  const renderEditing = (fields: Props["form"]["fields"]): void => {
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "none" }}
        form={{ ...form, fields }}
        state={{ kind: "editing", onRegister: vi.fn() }}
      />,
    );
  };

  it("期限は日付で入力する", () => {
    const setValue = vi.fn();
    renderEditing({ ...form.fields, expiresAt: { setValue, value: "2026-12-12" } });
    const deadline = screen.getByLabelText("貸出の期限");
    expect(deadline.getAttribute("type")).toBe("date");
    fireEvent.change(deadline, { target: { value: "2026-12-14" } });
    expect(setValue).toHaveBeenCalledWith("2026-12-14");
  });

  it("メモリは GiB で表示し、入力は MiB に戻す", () => {
    const setValue = vi.fn();
    renderEditing({ ...form.fields, memoryMiB: { setValue, value: "4096" } });
    const memory = screen.getByRole("spinbutton", { name: "メモリ（GiB）" });
    expect(memory.closest("details")).toBeNull();
    expect(screen.getByDisplayValue("4")).toBe(memory);
    fireEvent.change(memory, { target: { value: "1.5" } });
    expect(setValue).toHaveBeenCalledWith("1536");
    fireEvent.change(memory, { target: { value: "" } });
    expect(setValue).toHaveBeenCalledWith("");
  });
});

describe("借り手の登録の完了と入力の再試行", () => {
  it("成功時のリンクと失効日時を表示し、コピーを委譲する", () => {
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "none" }}
        form={form}
        state={{ kind: "complete", link }}
      />,
    );
    expect(screen.getByText(link.invitationUrl)).toBeDefined();
    expect(screen.getByText(`失効日時: ${link.expiresAt}`)).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "リンクをコピー" }));
    expect(link.onCopy).toHaveBeenCalledTimes(1);
  });

  it("確定した入力エラーでは貸出だけを再試行できる", () => {
    const onRetry = vi.fn();
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "none" }}
        form={form}
        state={{ kind: "lending-rejected", link, onRetry }}
      />,
    );
    expect(screen.getByText(link.invitationUrl)).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: retryLabel }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it("欄に結び付かない失敗の理由を出す", () => {
    const reason = "上限が貸し手の残りの容量を超えています。";
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "none" }}
        form={form}
        state={{ kind: "lending-rejected", link, onRetry: vi.fn(), reason }}
      />,
    );
    expect(screen.getByText(reason)).toBeDefined();
  });
});

describe("通信結果が不明な場合", () => {
  it("登録の応答不明時は利用者一覧を案内し、再送の操作を出さない", () => {
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "none" }}
        form={form}
        state={{ kind: "verify-user", onFindUser: vi.fn() }}
      />,
    );
    expect(screen.getByRole("button", { name: "利用者の一覧を確認する" })).toBeDefined();
    expect(screen.queryByRole("button", { name: "借り手を登録" })).toBeNull();
  });

  it("貸出の応答不明時は貸出一覧を案内し、再試行の操作を出さない", () => {
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={{ kind: "none" }}
        form={form}
        state={{ kind: "verify-lending", link, onFindLending: vi.fn() }}
      />,
    );
    expect(screen.getByRole("button", { name: "貸出の一覧を確認する" })).toBeDefined();
    expect(screen.queryByRole("button", { name: retryLabel })).toBeNull();
  });
});
