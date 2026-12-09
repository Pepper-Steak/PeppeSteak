import type { CopyTextPort } from "../../application/clipboard/copyText.ts";

export const browserCopyText: CopyTextPort = {
  copy: async (text: string): Promise<void> => {
    await navigator.clipboard.writeText(text);
  },
};
