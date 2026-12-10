import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { LendingEndPresentational } from "./LendingEndPresentational.tsx";

describe("貸出終了の表示", () => {
  it("確認では失われるものと残るものを区別する", () => {
    render(
      <LendingEndPresentational
        onBack={vi.fn()}
        view={{
          busy: false,
          error: undefined,
          facts: [
            { detail: "sample-service", lost: true, term: "停止する公開サービス" },
            { detail: "sample-disk", term: "残るディスク" },
          ],
          kind: "confirm",
          name: "Test",
          onConfirm: vi.fn(),
        }}
      />,
    );
    expect(screen.getByText("停止する公開サービス").getAttribute("data-lost")).toBe("true");
    expect(screen.getByText("残るディスク").getAttribute("data-lost")).toBe("false");
  });

  it("進捗の段階と戻り先を出す", () => {
    render(
      <LendingEndPresentational
        onBack={vi.fn()}
        view={{
          detail: undefined,
          kind: "running",
          message: "終了処理中",
          onContinue: undefined,
          steps: [{ label: "VM の停止", state: "now" }],
          tone: "note",
        }}
      />,
    );
    expect(screen.getByRole("listitem").getAttribute("aria-current")).toBe("step");
    expect(screen.getByRole("button", { name: "借り手の一覧へ" })).toBeDefined();
  });
});
