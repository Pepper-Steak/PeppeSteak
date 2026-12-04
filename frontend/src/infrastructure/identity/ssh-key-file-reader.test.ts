// biome-ignore-all lint/security/noSecrets: テスト用の公開鍵文字列を使う。
import { describe, expect, it, vi } from "vitest";
import type { SshPublicKeyFile } from "../../application/identity/sshKeys.ts";
import { browserSshKeyFileReader } from "./sshKeyFileReader.ts";

describe("公開鍵ファイルの読み込み", () => {
  it("ファイルの内容から余分な改行を取り除く", async () => {
    const file = {
      name: "id_ed25519.pub",
      text: vi.fn().mockResolvedValue("ssh-ed25519 AAAA test\n"),
    } satisfies SshPublicKeyFile & { readonly text: () => Promise<string> };

    await expect(browserSshKeyFileReader.read(file)).resolves.toBe("ssh-ed25519 AAAA test");
    expect(file.text).toHaveBeenCalledExactlyOnceWith();
  });

  it("読み込みに対応しない値は失敗させる", async () => {
    await expect(browserSshKeyFileReader.read({ name: "id_ed25519.pub" })).rejects.toThrow(
      "選択したファイルを読み込めませんでした。",
    );
  });
});
