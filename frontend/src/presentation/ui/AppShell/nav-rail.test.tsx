import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { House, Server } from "lucide-react";
import type { ReactElement } from "react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { a11yViolations } from "../testing/a11y.ts";
import { AppShell } from "./AppShell.tsx";
import { NavRail, type NavRailProps } from "./NavRail.tsx";

const vmWithCount = /^VM\s*（要対応 2 件）$/u;

const items = [
  { end: true, icon: House, label: "ホーム", to: "/" },
  { count: { label: "要対応", value: 2 }, icon: Server, label: "VM", to: "/vms" },
] as const;

const inRouter = (element: ReactElement, path = "/vms"): HTMLElement =>
  render(
    <RouterProvider router={createMemoryRouter([{ element, path }], { initialEntries: [path] })} />,
  ).container;

const nav = (props: Partial<NavRailProps> = {}): ReactElement => (
  <NavRail brand="PeppeSteak" items={items} label="メニュー" {...props} />
);

describe("メニュー", () => {
  it("今いる画面を示し、件数は何の件数かを読み上げる", async () => {
    const container = inRouter(<AppShell nav={nav()}>{undefined}</AppShell>);
    const vm = screen.getByRole("link", { name: vmWithCount });
    expect(vm.getAttribute("aria-current")).toBe("page");
    expect(screen.getByRole("link", { name: "ホーム" }).getAttribute("aria-current")).toBeNull();
    expect(await a11yViolations(container)).toStrictEqual([]);
  });

  it("件数が 0 のときは出さない", () => {
    inRouter(
      nav({
        items: [{ count: { label: "要対応", value: 0 }, icon: Server, label: "VM", to: "/vms" }],
      }),
    );
    expect(screen.getByRole("link", { name: "VM" })).toBeDefined();
  });

  it("フッターに渡したログアウト操作を使える", async () => {
    const logout = vi.fn();
    const label = "ログアウト";
    inRouter(
      nav({
        footer: (
          <button onClick={logout} type="button">
            {label}
          </button>
        ),
        footerInfo: "利用者",
      }),
    );
    await userEvent.click(screen.getByRole("button", { name: label }));
    expect(logout).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({ type: "click" }));
  });

  it("持ち主は2つ以上のときだけ切り替えを出す", async () => {
    const onChange = vi.fn();
    const option = (value: string): { readonly label: string; readonly value: string } => ({
      label: value,
      value,
    });
    const owner = { label: "表示する持ち主", onChange, value: "me" };
    const { unmount } = render(
      <RouterProvider
        router={createMemoryRouter([
          { element: nav({ owner: { ...owner, options: [option("me")] } }), path: "/" },
        ])}
      />,
    );
    expect(screen.queryByLabelText("表示する持ち主")).toBeNull();
    unmount();
    inRouter(nav({ owner: { ...owner, options: [option("me"), option("team-a")] } }), "/");
    await userEvent.selectOptions(screen.getByLabelText("表示する持ち主"), "team-a");
    expect(onChange).toHaveBeenCalledWith("team-a");
  });
});
