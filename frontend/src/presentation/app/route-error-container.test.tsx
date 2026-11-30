import { cleanup, render, screen } from "@testing-library/react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { RouteErrorContainer } from "./RouteErrorContainer.tsx";

afterEach(cleanup);

const broken = (): never => {
  throw new Error("壊れた画面");
};

describe("RouteErrorContainer", () => {
  it("画面の読み込みで例外が起きると、エラーの表示に切り替え、開発サーバーでは原因を渡す", async () => {
    const silence = vi.spyOn(console, "error").mockImplementation(vi.fn());
    render(
      <RouterProvider
        router={createMemoryRouter(
          [
            {
              children: [{ loader: broken, path: "vms" }],
              errorElement: <RouteErrorContainer />,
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
    expect(screen.getByText("壊れた画面")).toBeDefined();
    silence.mockRestore();
  });

  it("一致するルートがないときは HTTP 404 を表示する", async () => {
    render(
      <RouterProvider
        router={createMemoryRouter([{ errorElement: <RouteErrorContainer />, path: "/" }], {
          initialEntries: ["/missing"],
        })}
      />,
    );
    expect(await screen.findByText("画面の読み込みが失敗しました（HTTP 404）")).toBeDefined();
    expect(screen.getByText("Not Found")).toBeDefined();
  });
});
