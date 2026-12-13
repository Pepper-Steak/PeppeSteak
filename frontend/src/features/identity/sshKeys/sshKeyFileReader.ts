import type { SshKeyFileReaderPort, SshPublicKeyFile } from "../sshKeys.ts";

interface TextFile extends SshPublicKeyFile {
  readonly text: () => Promise<string>;
}

const isTextReadable = (file: SshPublicKeyFile): file is TextFile =>
  typeof Reflect.get(file, "text") === "function";

/** Browser File の読み込みを application の port から分離する。 */
export const browserSshKeyFileReader: SshKeyFileReaderPort = {
  read: async (file: SshPublicKeyFile): Promise<string> => {
    if (!isTextReadable(file)) {
      throw new Error("選択したファイルを読み込めませんでした。");
    }
    return (await file.text()).trim();
  },
};
