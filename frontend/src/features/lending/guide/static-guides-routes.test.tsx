// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と画面表示の文字列を検証する。
import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

describe("紹介と利用案内のルート", () => {
  it("紹介を未ログインでも開け、リンクは /console/login を指す", async () => {
    renderConsole("/console/intro");
    expect(await screen.findByRole("heading", { name: "PeppeSteak の紹介" })).toBeDefined();
    expect(screen.getByRole("link", { name: "ログイン" }).getAttribute("href")).toBe(
      "/console/login",
    );
  });

  it("借り手の利用案内を既存の画面枠で開く", async () => {
    const server = listenConsole(mockMe());
    try {
      renderConsole("/console/borrower/guide");
      expect(await screen.findByRole("heading", { name: "利用案内" })).toBeDefined();
      expect(screen.getByRole("navigation", { name: "借り手のメニュー" })).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("貸し手の利用案内を既存の画面枠で開く", async () => {
    const server = listenConsole(
      mockMe("owner"),
      mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } }),
    );
    try {
      renderConsole("/console/lender/guide");
      expect(await screen.findByRole("heading", { name: "利用案内（貸し手）" })).toBeDefined();
      expect(screen.getByRole("navigation", { name: "貸し手のメニュー" })).toBeDefined();
    } finally {
      server.close();
    }
  });
});
