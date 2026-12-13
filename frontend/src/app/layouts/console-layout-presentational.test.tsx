import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import type { NavOwnerSwitch } from "../../components/ui/AppShell/NavRail.tsx";
import { ConsoleLayoutPresentational } from "./ConsoleLayoutPresentational.tsx";
import { consoleNav } from "./consoleMenu.ts";

const personal = { label: "個人", value: "user:alice" };
const organization = { label: "組織", value: "organization:lab" };
const lender = "貸し手のメニュー";
const borrower = "借り手のメニュー";
const userName = "Alice";

describe("渡された情報で作る管理画面の枠", () => {
  it.each([
    { label: borrower, options: [personal], role: "borrower", showChoices: false },
    { label: borrower, options: [personal, organization], role: "borrower", showChoices: true },
    { label: lender, options: [personal], role: "owner", showChoices: false },
    { label: lender, options: [personal, organization], role: "owner", showChoices: false },
  ] as const)(
    "役割 $role と候補に応じてメニューを表示する",
    ({ label, options, role, showChoices }) => {
      const logout = vi.fn();
      let owner: NavOwnerSwitch | undefined;
      if (role === "borrower") {
        owner = { label: "表示する持ち主", onChange: vi.fn(), options, value: personal.value };
      }
      render(
        <ConsoleLayoutPresentational
          items={consoleNav(role, undefined)}
          menuLabel={label}
          onLogout={logout}
          owner={owner}
          userName={userName}
        >
          {undefined}
        </ConsoleLayoutPresentational>,
        { wrapper: MemoryRouter },
      );
      expect(screen.getByRole("navigation", { name: label })).toBeDefined();
      expect(screen.queryByRole("combobox") !== null).toBe(showChoices);
      fireEvent.click(screen.getByRole("button", { name: "ログアウト" }));
      expect(logout).toHaveBeenCalledExactlyOnceWith();
    },
  );
});
