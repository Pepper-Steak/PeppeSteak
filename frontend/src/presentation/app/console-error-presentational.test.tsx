import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { ConsoleErrorPresentational } from "./ConsoleErrorPresentational.tsx";

describe("エラー画面に渡す理由と戻り先", () => {
  it("セッション切れでログイン操作を渡せる", () => {
    const login = vi.fn();
    render(<ConsoleErrorPresentational kind="session" onLogin={login} />);
    expect(screen.getByRole("heading", { name: "ログインが必要です" })).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "ログインし直す" }));
    expect(login).toHaveBeenCalledExactlyOnceWith();
  });

  it.each([
    ["forbidden", "このページは見られません"],
    ["notfound", "ページが見つかりません"],
  ] as const)("理由が %s のとき一覧へ戻れる", (kind, name) => {
    render(
      <ConsoleErrorPresentational backLabel="VM の一覧へ" backTo="/borrower/vms" kind={kind} />,
      { wrapper: MemoryRouter },
    );
    expect(screen.getByRole("heading", { name })).toBeDefined();
    expect(screen.getByRole("link", { name: "VM の一覧へ" }).getAttribute("href")).toBe(
      "/borrower/vms",
    );
  });
});
