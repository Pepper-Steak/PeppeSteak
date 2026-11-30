import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactElement } from "react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { RouteErrorPresentational } from "./RouteErrorPresentational.tsx";

afterEach(cleanup);

// ButtonLink が Router の中で描く必要があるため、プレゼンテーショナル部品を Router で包むだけにする。
const renderInRouter = (view: ReactElement): void => {
  render(<RouterProvider router={createMemoryRouter([{ element: view, path: "/" }])} />);
};

describe("RouteErrorPresentational", () => {
  it("再読み込みとホームへの戻り先を出し、再読み込みを押すと onReload を呼ぶ", async () => {
    const onReload = vi.fn();
    renderInRouter(<RouteErrorPresentational onReload={onReload} />);
    expect(
      screen.getByRole("heading", { level: 1, name: "画面を表示できませんでした" }),
    ).toBeDefined();
    expect(screen.getByRole("alert").textContent).toContain("予期しない問題が起きました");
    expect(screen.getByRole("link", { name: "ホームへ戻る" }).getAttribute("href")).toBe("/");
    await userEvent.click(screen.getByRole("button", { name: "再読み込み" }));
    expect(onReload).toHaveBeenCalledOnce();
  });

  it("原因は渡したときだけ出す", () => {
    renderInRouter(<RouteErrorPresentational detail="Error: 壊れた画面" onReload={vi.fn()} />);
    expect(screen.getByText("Error: 壊れた画面")).toBeDefined();
    cleanup();
    renderInRouter(<RouteErrorPresentational onReload={vi.fn()} />);
    expect(screen.queryByText("Error: 壊れた画面")).toBeNull();
  });
});
