import type { CopyTextPort } from "./copyText.ts";

export const browserCopyText: CopyTextPort = {
  copy: async (text: string): Promise<void> => {
    await navigator.clipboard.writeText(text);
  },
};
