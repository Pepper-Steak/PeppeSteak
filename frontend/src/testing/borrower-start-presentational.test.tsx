// biome-ignore-all lint/security/noSecrets: 合成データと日本語のテスト名を使う。
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { BorrowerStartPresentational } from "../presentation/lending/start/BorrowerStartPresentational.tsx";

describe("はじめにの進行中の手順", () => {
  it.each([
    { hasKeys: false, hasInstance: false, current: "接続の鍵を登録" },
    { hasKeys: true, hasInstance: false, current: "VM を作成" },
    { hasKeys: true, hasInstance: true, current: "Web で公開" },
  ])("$current を主な操作として示す", ({ hasKeys, hasInstance, current }) => {
    render(
      <BorrowerStartPresentational
        from="login"
        hasInstance={hasInstance}
        hasKeys={hasKeys}
        ownerLabel="個人（Alice）"
        state="ready"
      />,
    );
    const primaryLink = screen.getByRole("link", { name: current });

    expect(primaryLink.getAttribute("data-variant")).toBe("primary");
  });
});
