import { render, screen } from "@testing-library/react";
import type { ReactElement } from "react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { describe, expect, it } from "vitest";
import { ErrorPagePresentational } from "./ErrorPagePresentational.tsx";

// ButtonLink が Router の中で描く必要があるため、プレゼンテーショナル部品を Router で包むだけにする。
const renderInRouter = (view: ReactElement): void => {
  render(<RouterProvider router={createMemoryRouter([{ element: view, path: "/" }])} />);
};

describe("401・403・404 のエラー画面の表示", () => {
  it("kind: session ではログインし直すよう伝え、ログイン画面へ戻す", () => {
    renderInRouter(<ErrorPagePresentational kind="session" loginTo="/login" />);
    expect(
      screen.getByRole("heading", { level: 1, name: "もう一度ログインしてください" }),
    ).toBeDefined();
    expect(screen.getByRole("main").textContent).toContain("開いていた画面に戻ります");
    expect(screen.getByRole("link", { name: "ログイン画面へ" }).getAttribute("href")).toBe(
      "/login",
    );
  });

  it("kind: forbidden では見られないことを伝え、ホームへ戻す", () => {
    renderInRouter(<ErrorPagePresentational homeTo="/lender" kind="forbidden" />);
    expect(
      screen.getByRole("heading", { level: 1, name: "このページは見られません" }),
    ).toBeDefined();
    expect(screen.getByRole("link", { name: "ホームへ" }).getAttribute("href")).toBe("/lender");
  });

  it("kind: notfound では見つからないことと持ち主の切り替えを伝え、ホームへ戻す", () => {
    renderInRouter(<ErrorPagePresentational homeTo="/" kind="notfound" />);
    expect(screen.getByRole("heading", { level: 1, name: "ページが見つかりません" })).toBeDefined();
    expect(screen.getByRole("main").textContent).toContain("「持ち主」を切り替える");
    expect(screen.getByRole("link", { name: "ホームへ" }).getAttribute("href")).toBe("/");
  });
});
