// biome-ignore-all lint/security/noSecrets: 合成の API 応答とテスト用の公開鍵文字列を使う。
import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const conflict = 409;
const invalidFileName = "id_ed25519";
const fileNameError = ".pub ファイルを選んでください。";
const duplicateKeyError = "この公開鍵はすでに登録されています。";

const enterKeyAndInvalidFile = async (): Promise<void> => {
  fireEvent.change(screen.getByLabelText("名前"), { target: { value: "desktop" } });
  fireEvent.change(screen.getByLabelText("公開鍵"), {
    target: { value: "ssh-ed25519 AAAA registered-key" },
  });
  const file = new File(["not a public key"], invalidFileName, { type: "text/plain" });
  fireEvent.change(screen.getByLabelText("公開鍵ファイル"), { target: { files: [file] } });
  await screen.findByText(fileNameError);
};

const renderFileErrorForm = async (): Promise<void> => {
  renderConsole("/console/borrower/keys");
  await screen.findByRole("heading", { level: 1 });
};

describe("接続の鍵のファイル選択エラー", () => {
  it("ファイル選択エラーが残っていてもサーバーの重複理由を表示する", async () => {
    let registerRequests = 0;
    const server = listenConsole(
      mockMe(),
      mockApiJson("get", "/ssh-keys", ok, { body: { items: [] } }),
      mockApiJson("post", "/ssh-keys", conflict, {
        body: {
          code: "ssh_key.already_registered",
          status: conflict,
          title: "Request failed",
          type: "about:blank",
        },
        inspect: (): void => {
          registerRequests += 1;
        },
      }),
    );
    try {
      await renderFileErrorForm();
      await enterKeyAndInvalidFile();
      fireEvent.click(screen.getByRole("button", { name: "鍵を登録" }));
      expect(await screen.findByText(duplicateKeyError)).toBeDefined();
      expect(screen.queryByText(fileNameError)).toBeNull();
      expect(registerRequests).toBe(1);
    } finally {
      server.close();
    }
  });
});
