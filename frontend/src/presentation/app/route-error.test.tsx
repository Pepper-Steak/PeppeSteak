import { cleanup, render, screen } from "@testing-library/react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { RouteError } from "./RouteError.tsx";

afterEach(cleanup);

const broken = (): never => {
  throw new Error("壊れた画面");
};

describe("RouteError", () => {
  it("画面の読み込みで例外が起きても、再読み込みとホームへの戻り先を出す", async () => {
    const silence = vi.spyOn(console, "error").mockImplementation(vi.fn());
    render(
      <RouterProvider
        router={createMemoryRouter(
          [
            {
              children: [{ loader: broken, path: "vms" }],
              errorElement: <RouteError />,
              path: "/",
            },
          ],
          { initialEntries: ["/vms"] },
        )}
      />,
    );
    expect(
      await screen.findByRole("heading", { level: 1, name: "画面を表示できませんでした" }),
    ).toBeDefined();
    expect(screen.getByRole("alert").textContent).toContain("予期しない問題が起きました");
    expect(screen.getByRole("button", { name: "再読み込み" })).toBeDefined();
    expect(screen.getByRole("link", { name: "ホームへ戻る" }).getAttribute("href")).toBe("/");
    silence.mockRestore();
  });
});
