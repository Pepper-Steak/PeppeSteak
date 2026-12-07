import { render, screen } from "@testing-library/react";
import type { ReactElement } from "react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { describe, expect, it } from "vitest";
import { ErrorPagePresentational } from "./ErrorPagePresentational.tsx";

const lenderContact = "貸し手に相談";
const organizationAdminContact = "組織の管理者に相談";
const ownerSwitch = "「持ち主」を切り替える";

// ButtonLink が Router の中で描く必要があるため、プレゼンテーショナル部品を Router で包むだけにする。
const renderInRouter = (view: ReactElement): void => {
  render(<RouterProvider router={createMemoryRouter([{ element: view, path: "/" }])} />);
};

const mainText = (): string => screen.getByRole("main").textContent;

const home = { target: "home", to: "/" } as const;

describe("403 のエラー画面の表示", () => {
  it("kind: forbidden では見られないことを伝え、ホームへ戻す", () => {
    renderInRouter(<ErrorPagePresentational contact="lender" homeTo="/" kind="forbidden" />);
    expect(
      screen.getByRole("heading", { level: 1, name: "このページは見られません" }),
    ).toBeDefined();
    expect(screen.getByRole("link", { name: "ホームへ" }).getAttribute("href")).toBe("/");
    expect(screen.getByRole("link", { name: "ホームへ" }).getAttribute("data-variant")).toBe(
      "text",
    );
  });

  it("kind: forbidden の相談先は、貸し手のときは貸し手を案内する", () => {
    renderInRouter(<ErrorPagePresentational contact="lender" homeTo="/" kind="forbidden" />);
    expect(mainText()).toContain(lenderContact);
    expect(mainText()).not.toContain(organizationAdminContact);
  });

  it("kind: forbidden の相談先は、組織の管理者のときは組織の管理者を案内する", () => {
    renderInRouter(<ErrorPagePresentational contact="orgAdmin" homeTo="/" kind="forbidden" />);
    expect(mainText()).toContain(organizationAdminContact);
    expect(mainText()).not.toContain(lenderContact);
  });

  it("kind: forbidden の相談先が none のときは、相談先を案内しない", () => {
    renderInRouter(<ErrorPagePresentational contact="none" homeTo="/lender" kind="forbidden" />);
    expect(mainText()).not.toContain(lenderContact);
    expect(mainText()).not.toContain(organizationAdminContact);
    expect(screen.getByRole("link", { name: "ホームへ" }).getAttribute("href")).toBe("/lender");
  });
});

describe("404 のエラー画面の表示", () => {
  it("kind: notfound では見つからないことを伝え、ホームへ戻す", () => {
    renderInRouter(<ErrorPagePresentational back={home} kind="notfound" ownerSwitch="available" />);
    expect(screen.getByRole("heading", { level: 1, name: "ページが見つかりません" })).toBeDefined();
    expect(screen.getByRole("link", { name: "ホームへ" }).getAttribute("href")).toBe("/");
    expect(screen.getByRole("link", { name: "ホームへ" }).getAttribute("data-variant")).toBe(
      "text",
    );
  });

  it("kind: notfound で持ち主を切り替えられるときだけ、持ち主の切り替えを案内する", () => {
    renderInRouter(<ErrorPagePresentational back={home} kind="notfound" ownerSwitch="available" />);
    expect(mainText()).toContain(ownerSwitch);
  });

  it("kind: notfound で持ち主を切り替えられないときは、持ち主の切り替えを案内しない", () => {
    renderInRouter(<ErrorPagePresentational back={home} kind="notfound" ownerSwitch="none" />);
    expect(mainText()).toContain("URL が間違っている可能性があります");
    expect(mainText()).not.toContain(ownerSwitch);
  });
  it("kind: notfound で戻り先が VM の一覧のときは、VM の一覧へ戻す", () => {
    renderInRouter(
      <ErrorPagePresentational
        back={{ target: "vmList", to: "/vms" }}
        kind="notfound"
        ownerSwitch="available"
      />,
    );
    expect(screen.getByRole("link", { name: "VM の一覧へ" }).getAttribute("href")).toBe("/vms");
    expect(screen.queryByRole("link", { name: "ホームへ" })).toBeNull();
  });

  it("kind: notfound で戻り先が借り手の一覧のときは、借り手の一覧へ戻す", () => {
    renderInRouter(
      <ErrorPagePresentational
        back={{ target: "borrowers", to: "/lender/borrowers" }}
        kind="notfound"
        ownerSwitch="none"
      />,
    );
    expect(screen.getByRole("link", { name: "借り手の一覧へ" }).getAttribute("href")).toBe(
      "/lender/borrowers",
    );
  });
});
