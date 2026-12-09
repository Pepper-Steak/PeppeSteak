import { fireEvent, render, screen } from "@testing-library/react";
import type { ComponentProps } from "react";
import { describe, expect, it, vi } from "vitest";
import { LoginPresentational } from "./LoginPresentational.tsx";

const notices: readonly {
  readonly state: ComponentProps<typeof LoginPresentational>["state"];
  readonly title: string;
}[] = [
  { state: "normal", title: "貸し手に登録されたアカウントで入ります" },
  { state: "session", title: "ログインが切れました。ログインすると、開いていた画面に戻ります。" },
  {
    state: "unregistered",
    title: "このアカウントは登録されていません。",
  },
  {
    state: "excluded",
    title: "このアカウントは組織から除外されています。組織の管理者に確認してください。",
  },
];

describe("ログインの表示", () => {
  it.each(notices)("$state の理由と案内を表示する", ({ state, title }) => {
    render(<LoginPresentational busy={false} onRecheck={vi.fn()} state={state} />);
    expect(screen.getByText(title)).toBeDefined();
    expect(
      screen.getByRole<HTMLButtonElement>("button", { name: "Google でログイン" }).disabled,
    ).toBe(true);
    expect(
      screen.getByRole<HTMLButtonElement>("button", { name: "GitHub でログイン" }).disabled,
    ).toBe(true);
  });

  it("初回ログインの案内を表示し、通常時は通知の帯を出さない", () => {
    const { container } = render(
      <LoginPresentational busy={false} onRecheck={vi.fn()} state="normal" />,
    );
    expect(
      screen.getByText(
        "はじめての方は、招待リンクから入ってください。メールアドレスは保存しません。",
      ),
    ).toBeDefined();
    expect(screen.getByText("Google・GitHub でのログインは準備中です。")).toBeDefined();
    expect(container.querySelector(".ps-notice")).toBeNull();
  });

  it("未登録の利用者に招待リンクからの進み方を伝える", () => {
    render(<LoginPresentational busy={false} onRecheck={vi.fn()} state="unregistered" />);
    expect(screen.getByRole("alert").textContent).toContain(
      "PeppeSteak は招待制です。貸し手から届いた招待リンクを開いて、アカウントを紐付けてください。",
    );
  });

  it("操作を props の関数に渡す", () => {
    const check = vi.fn();
    const google = vi.fn();
    const github = vi.fn();
    render(
      <LoginPresentational
        busy={false}
        onGitHub={github}
        onGoogle={google}
        onRecheck={check}
        state="normal"
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Google でログイン" }));
    fireEvent.click(screen.getByRole("button", { name: "GitHub でログイン" }));
    fireEvent.click(screen.getByRole("button", { name: "ログイン状態を確認" }));
    expect(google).toHaveBeenCalledTimes(1);
    expect(github).toHaveBeenCalledTimes(1);
    expect(check).toHaveBeenCalledTimes(1);
  });
});
