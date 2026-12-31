import { render, screen, within } from "@testing-library/react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { describe, expect, it } from "vitest";
import { IntroductionPresentational } from "./IntroductionPresentational.tsx";

describe("紹介画面", () => {
  it("製品の紹介とログインへの入口と利用手順・料金を表示する", () => {
    const router = createMemoryRouter(
      [{ element: <IntroductionPresentational loginTo="/login" />, path: "/intro" }],
      { initialEntries: ["/intro"] },
    );
    render(<RouterProvider router={router} />);
    expect(screen.getByRole("heading", { level: 1, name: "PeppeSteak の紹介" })).toBeDefined();
    expect(screen.getByRole("link", { name: "ログイン" }).getAttribute("href")).toBe("/login");
    const features = within(screen.getByRole("region", { name: "できること" }));
    for (const feature of ["容易に貸す", "容易に使う", "セキュアに貸す", "確実に終える"]) {
      expect(features.getByText(feature)).toBeDefined();
    }
    const instructions = within(screen.getByRole("region", { name: "使い方" }));
    expect(
      instructions.getAllByRole("listitem").map(({ textContent }) => textContent),
    ).toStrictEqual([
      "貸し手がアカウントを登録します。",
      "SSH 公開鍵を登録します。",
      "VM を作ります。",
      "SSH で接続します。",
      "必要なら Web サービスを公開します。",
      "期限が来ると、VM への接続や Web 公開が利用できなくなります。",
    ]);
    const pricing = within(screen.getByRole("region", { name: "利用料金" }));
    expect(pricing.getByText("利用料金：メンバーに昼飯1回おごり")).toBeDefined();
    expect(
      pricing.getByText(
        "この文言は F-14 のユーモア表示で、実際の料金を示すものではありません。",
      ),
    ).toBeDefined();
  });
});
