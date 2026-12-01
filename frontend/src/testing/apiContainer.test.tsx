// biome-ignore-all lint/security/noSecrets: 合成の API 応答と日本語のテスト名を使う。
import { fireEvent, screen } from "@testing-library/react";
import { setupServer } from "msw/node";
import { describe, expect, it } from "vitest";
import { ExampleContainer, Login, RegisterContainer } from "./apiExamples.tsx";
import { mockApiJson } from "./mockApi.ts";
import { renderApiContainer } from "./renderApiContainer.tsx";

const ok = 200;
const unauthorized = 401;
const unprocessable = 422;

const ed25519Message = /^Ed25519/u;

describe("コンテナの API 呼び出し", () => {
  it("鍵の一覧", async () => {
    const server = setupServer(
      mockApiJson("get", "/ssh-keys", ok, {
        body: {
          items: [
            {
              createdAt: "2026-11-30T00:00:00Z",
              fingerprint: "SHA256:example",
              id: "key-1",
              name: "開発用",
            },
          ],
        },
      }),
    );
    server.listen({ onUnhandledFrame: "error" });
    try {
      renderApiContainer(<ExampleContainer />);
      expect(await screen.findByText("開発用")).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("入力エラー", async () => {
    const server = setupServer(
      mockApiJson("post", "/ssh-keys", unprocessable, {
        body: {
          code: "future.failure",
          errors: [{ code: "ssh_key.unsupported_type", field: "publicKey" }],
          status: unprocessable,
          title: "Server text",
          type: "about:blank",
        },
      }),
    );
    server.listen({ onUnhandledFrame: "error" });
    try {
      renderApiContainer(<RegisterContainer />);
      fireEvent.click(screen.getByRole("button", { name: "登録" }));
      expect(await screen.findByText("処理を完了できませんでした。")).toBeDefined();
      expect(screen.getByText(ed25519Message)).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("ログインへ戻る", async () => {
    const server = setupServer(
      mockApiJson("get", "/ssh-keys", unauthorized, {
        body: {
          code: "auth.unauthenticated",
          status: unauthorized,
          title: "Unauthorized",
          type: "about:blank",
        },
      }),
    );
    server.listen({ onUnhandledFrame: "error" });
    try {
      const returnTo = "/example?x=1#top";
      renderApiContainer(<ExampleContainer />, [{ element: <Login />, path: "/login" }], returnTo);
      expect(await screen.findByText(returnTo)).toBeDefined();
    } finally {
      server.close();
    }
  });
});
