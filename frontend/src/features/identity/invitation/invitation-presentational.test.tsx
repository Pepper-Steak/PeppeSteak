import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { InvitationPresentational } from "./InvitationPresentational.tsx";

describe("招待の表示", () => {
  it.each(["personal", "organization"] as const)("%s の案内とログイン操作", (state) => {
    const google = vi.fn();
    const github = vi.fn();
    render(<InvitationPresentational onGitHub={github} onGoogle={google} state={state} />);
    const messages = {
      personal: "個人宛ての招待です。ログインしてアカウントを紐付けます。",
      organization: "組織への招待です。ログインして組織に参加します。",
    } as const;
    expect(screen.getByText(messages[state])).toBeDefined();
    expect(
      screen.getByText("招待リンクは一度だけ使えます。発行から 72 時間で失効します。"),
    ).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "Google でログイン" }));
    fireEvent.click(screen.getByRole("button", { name: "GitHub でログイン" }));
    expect(google).toHaveBeenCalledTimes(1);
    expect(github).toHaveBeenCalledTimes(1);
  });

  it("期限切れには再発行を案内する", () => {
    render(<InvitationPresentational state="expired" />);
    expect(
      screen.getByText(
        "招待リンクの有効期限が切れています。招待した人に再発行を依頼してください。",
      ),
    ).toBeDefined();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("使用済みではログイン画面へ案内する", () => {
    render(
      <MemoryRouter>
        <InvitationPresentational loginTo="/login" state="used" />
      </MemoryRouter>,
    );
    expect(screen.getByText("この招待リンクはすでに使われています。")).toBeDefined();
    expect(
      screen.getByText("すでに受け入れている場合は、ログイン画面から入れます。"),
    ).toBeDefined();
    expect(screen.getByRole("link", { name: "ログインへ" }).getAttribute("href")).toBe("/login");
  });
});
