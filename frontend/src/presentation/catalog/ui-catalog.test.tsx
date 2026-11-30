import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createMemoryRouter, RouterProvider } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { a11yViolations } from "../ui/testing/a11y.ts";
import { UiCatalog } from "./UiCatalog.tsx";

afterEach(cleanup);

const renderCatalog = (): HTMLElement =>
  render(
    <RouterProvider
      router={createMemoryRouter([{ element: <UiCatalog />, path: "/_ui" }], {
        initialEntries: ["/_ui"],
      })}
    />,
  ).container;

describe("UiCatalog", () => {
  it("停止を取り消したら完了通知から元に戻すボタンが消える", async () => {
    renderCatalog();
    await userEvent.click(screen.getByRole("button", { name: "元に戻す" }));
    expect(screen.getByText("停止をやめました")).toBeDefined();
    expect(screen.queryByRole("button", { name: "元に戻す" })).toBeNull();
  });

  it("すべての部品を並べた状態で、ARIA の誤りがない", async () => {
    const container = renderCatalog();
    expect(await a11yViolations(container)).toStrictEqual([]);
  });

  it("確認パネルを開いた状態でも、ARIA の誤りがない", async () => {
    const container = renderCatalog();
    await userEvent.click(screen.getByRole("button", { name: "貸出を終了する" }));
    expect(screen.getByRole("region", { name: "「team-a」への貸出を終了しますか" })).toBeDefined();
    expect(await a11yViolations(container)).toStrictEqual([]);
  });
});
