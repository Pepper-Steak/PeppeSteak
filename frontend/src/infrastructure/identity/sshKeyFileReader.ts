import type { SshKeyFileReaderPort, SshPublicKeyFile } from "../../application/identity/sshKeys.ts";

interface TextFile extends SshPublicKeyFile {
  readonly text: () => Promise<string>;
}

const isTextReadable = (file: SshPublicKeyFile): file is TextFile =>
  typeof Reflect.get(file, "text") === "function";

/** Browser File の読み込みを application の port から分離する。 */
export const browserSshKeyFileReader: SshKeyFileReaderPort = {
  read: async (file: SshPublicKeyFile): Promise<string> => {
    if (!isTextReadable(file)) {
      // biome-ignore lint/security/noSecrets: 公開鍵ファイルの読み込み失敗を伝える画面文言。
      throw new Error("選択したファイルを読み込めませんでした。");
    }
    return (await file.text()).trim();
  },
};
