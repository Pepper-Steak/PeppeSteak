// biome-ignore-all lint/security/noSecrets: URL と入力はテスト用の合成データ。
import { fireEvent, render, screen } from "@testing-library/react";
import type { ComponentProps } from "react";
import { describe, expect, it, vi } from "vitest";
import { BorrowerRegistrationPresentational } from "./BorrowerRegistrationPresentational.tsx";

type Props = ComponentProps<typeof BorrowerRegistrationPresentational>;

const setValue = vi.fn<(value: string) => void>();
const field: Props["form"]["fields"]["displayName"] = { setValue, value: "" };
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
  onPresetChange: setValue,
  preset: "custom",
};

const link = {
  expiresAt: "2026-12-12 09:00",
  invitationUrl: "https://example.invalid/demo",
  onCopy: vi.fn(),
};
const retryLabel = "貸出だけやり直す";

describe("借り手の登録の表示", () => {
  it.each([
    ["leaving", "入力の下書きを残して画面を離れます。"],
    ["restored", "入力の下書きを復元しました。"],
  ] as const)("下書きの %s を案内する", (draft, message) => {
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft={draft}
        form={form}
        state={{ kind: "editing", onRegister: vi.fn() }}
      />,
    );
    expect(screen.getByText(message)).toBeDefined();
    expect(screen.getByLabelText("誰に渡すかのメモ")).toBeDefined();
  });

  it("成功時のリンクと失効日時を表示し、コピーを委譲する", () => {
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft="none"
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
        draft="none"
        form={form}
        state={{ kind: "lending-rejected", link, onRetry }}
      />,
    );
    expect(screen.getByText(link.invitationUrl)).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: retryLabel }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });
});

describe("通信結果が不明な場合", () => {
  it("登録の応答不明時は利用者一覧を案内し、再送の操作を出さない", () => {
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft="none"
        form={form}
        state={{ kind: "verify-user", onFindUser: vi.fn() }}
      />,
    );
    expect(screen.getByRole("button", { name: "利用者の一覧を確認する" })).toBeDefined();
    expect(screen.queryByRole("button", { name: "借り手を登録して貸し出す" })).toBeNull();
  });

  it("貸出の応答不明時は貸出一覧を案内し、再試行の操作を出さない", () => {
    render(
      <BorrowerRegistrationPresentational
        busy={false}
        draft="none"
        form={form}
        state={{ kind: "verify-lending", link, onFindLending: vi.fn() }}
      />,
    );
    expect(screen.getByRole("button", { name: "貸出の一覧を確認する" })).toBeDefined();
    expect(screen.queryByRole("button", { name: retryLabel })).toBeNull();
  });
});
