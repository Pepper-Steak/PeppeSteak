import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { UsageGuidePresentational } from "./UsageGuidePresentational.tsx";

const ninetyDays = /90 日間保存/u;
const oneYear = /1 年間保存/u;
const nightlyRestart = /夜間に再起動/u;

describe("利用案内の表示", () => {
  it("借り手には持ち主、保存期間、夜間保守と料金を表示する", () => {
    render(<UsageGuidePresentational audience="borrower" ownerLabel="持ち主: 個人（Alice）" />);
    expect(screen.getByRole("heading", { level: 1, name: "利用案内" })).toBeDefined();
    expect(screen.getByText("持ち主: 個人（Alice）")).toBeDefined();
    expect(screen.getByText(ninetyDays)).toBeDefined();
    expect(screen.getByText(oneYear)).toBeDefined();
    expect(screen.getByText(nightlyRestart)).toBeDefined();
    expect(screen.getByText("利用料金：メンバーに昼飯1回おごり")).toBeDefined();
    expect(
      screen.getByText("この文言は F-14 のユーモア表示で、実際の料金を示すものではありません。"),
    ).toBeDefined();
  });

  it("貸し手には貸出終了と確認の案内を表示し、借り手向けの料金は表示しない", () => {
    render(<UsageGuidePresentational audience="lender" />);
    expect(screen.getByRole("heading", { level: 1, name: "利用案内（貸し手）" })).toBeDefined();
    expect(screen.getByRole("heading", { name: "期限と貸出の終了" })).toBeDefined();
    expect(screen.getByRole("heading", { name: "元に戻す操作と確認" })).toBeDefined();
    expect(screen.queryByText("利用料金：メンバーに昼飯1回おごり")).toBeNull();
    expect(
      screen.queryByText("この文言は F-14 のユーモア表示で、実際の料金を示すものではありません。"),
    ).toBeNull();
  });
});
