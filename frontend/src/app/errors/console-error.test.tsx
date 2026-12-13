// biome-ignore-all lint/security/noSecrets: 合成の応答と日本語のテスト名を使う。
import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { listenConsole, mockMe, mockSshKeys } from "../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../testing/mockApi.ts";
import { renderConsole } from "../../testing/renderApiContainer.tsx";
import { resumeConsole, safeConsoleReturn } from "../consoleReturn.ts";

const status = { forbidden: 403, notFound: 404, unauthorized: 401 } as const;
const loginHeading = /^ログイン$/u;
const returnTo = "/borrower/keys?tab=1#keys";

describe("エラー画面への切り替え", () => {
  it.each([
    [status.unauthorized, "ログインが必要です"],
    [status.forbidden, "このページは見られません"],
    [status.notFound, "ページが見つかりません"],
  ] as const)("応答 %i に応じた理由を表示する", async (code, name) => {
    const server = listenConsole(
      mockApiJson("get", "/me", code, {
        body: { code: "auth.failed", status: code, title: "Request failed", type: "about:blank" },
      }),
    );
    try {
      renderConsole("/console/borrower/keys");
      expect(await screen.findByRole("heading", { name })).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("未知の URL と役割の違いを区別する", async () => {
    const server = listenConsole(mockMe());
    try {
      const first = renderConsole("/console/unknown");
      expect(await screen.findByRole("heading", { name: "ページが見つかりません" })).toBeDefined();
      first.unmount();
      renderConsole("/console/lender/hosts");
      expect(
        await screen.findByRole("heading", { name: "このページは見られません" }),
      ).toBeDefined();
    } finally {
      server.close();
    }
  });
});

describe("未ログインの入口", () => {
  it("入口からログイン画面を開き、紹介ページへ戻れる", async () => {
    const server = listenConsole(
      mockApiJson("get", "/me", status.unauthorized, {
        body: {
          code: "auth.unauthenticated",
          status: status.unauthorized,
          title: "Unauthorized",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole();
      expect(await screen.findByRole("heading", { name: loginHeading })).toBeDefined();
      expect(screen.getByText("貸し手に登録されたアカウントで入ります")).toBeDefined();
      expect(screen.queryByRole("button", { name: "ログインし直す" })).toBeNull();
      fireEvent.click(screen.getByRole("link", { name: "紹介ページへ戻る" }));
      expect(await screen.findByRole("heading", { name: "PeppeSteak の紹介" })).toBeDefined();
    } finally {
      server.close();
    }
  });
});

const showExpiredLogin = async (): Promise<void> => {
  fireEvent.click(await screen.findByRole("button", { name: "ログインし直す" }));
  await screen.findByText("ログインが切れました。ログインすると、開いていた画面に戻ります。");
  await screen.findByRole("link", { name: "紹介ページを見る" });
};

describe("ログイン後の復帰", () => {
  it("同じタブで元の画面へ戻る", async () => {
    const server = listenConsole(
      mockApiJson("get", "/me", status.unauthorized, {
        body: {
          code: "auth.unauthenticated",
          status: status.unauthorized,
          title: "Unauthorized",
          type: "about:blank",
        },
      }),
    );
    try {
      const first = renderConsole(`/console${returnTo}`);
      await showExpiredLogin();
      first.unmount();
      server.use(mockMe(), mockSshKeys());
      renderConsole();
      expect((await screen.findByRole("heading", { level: 1 })).textContent).toContain("接続の鍵");
    } finally {
      sessionStorage.clear();
      server.close();
    }
  });

  it("外部や別の役割への戻り先を使わない", () => {
    expect(safeConsoleReturn("//example.com/borrower/keys")).toBeUndefined();
    expect(resumeConsole("borrower", "/lender/hosts")).toBe("/borrower");
    expect(resumeConsole("borrower", returnTo)).toBe(returnTo);
  });
});
